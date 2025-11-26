package node

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/log"
	tdtypes "github.com/tendermint/tendermint/rpc/jsonrpc/types"

	"github.com/roothash-pay/oracle-node/config"
	"github.com/roothash-pay/oracle-node/manager/types"
	"github.com/roothash-pay/oracle-node/sign"
	"github.com/roothash-pay/oracle-node/store"
	wsclient "github.com/roothash-pay/oracle-node/ws/client"
)

type KYCNode struct {
	wg         sync.WaitGroup
	done       chan struct{}
	log        log.Logger
	db         *store.Storage
	privateKey *ecdsa.PrivateKey
	from       common.Address

	ctx    context.Context
	cancel context.CancelCauseFunc

	wsClient *wsclient.WSClients
	keyPairs *sign.KeyPair

	signTimeout      time.Duration
	waitScanInterval time.Duration
	signRequestChan  chan tdtypes.RPCRequest

	stopChan chan struct{}
	stopped  atomic.Bool
}

func NewKYCNode(ctx context.Context, db *store.Storage, privKey *ecdsa.PrivateKey, keyPairs *sign.KeyPair, shouldRegister bool, cfg *config.Config, logger log.Logger, shutdown context.CancelCauseFunc) (*KYCNode, error) {
	from := crypto.PubkeyToAddress(privKey.PublicKey)

	pubkey := crypto.CompressPubkey(&privKey.PublicKey)
	pubkeyHex := hex.EncodeToString(pubkey)
	logger.Info("oracle node register information", "publicKey", pubkeyHex, "address", from)
	if shouldRegister {
		logger.Info("register to operator ...")
		tx, err := registerOperator(ctx, cfg, privKey, pubkeyHex, keyPairs)
		if err != nil {
			logger.Error("failed to register operator", "err", err)
			return nil, err
		}
		logger.Info("success to register operator", "tx_hash", tx.Hash())
	}

	log.Info("web socket url", "WsAddr", cfg.Node.WsAddr)
	wsClient, err := wsclient.NewWSClient(cfg.Node.WsAddr, "/ws", privKey, pubkeyHex)
	if err != nil {
		log.Error("New Wss Client Fail", "err", err)
		return nil, err
	}

	stopChan := make(chan struct{})

	return &KYCNode{
		wg:               sync.WaitGroup{},
		done:             make(chan struct{}),
		log:              logger,
		db:               db,
		privateKey:       privKey,
		from:             from,
		ctx:              ctx,
		cancel:           shutdown,
		wsClient:         wsClient,
		keyPairs:         keyPairs,
		signRequestChan:  make(chan tdtypes.RPCRequest, 100),
		signTimeout:      cfg.Node.SignTimeout,
		waitScanInterval: cfg.Node.WaitScanInterval,

		stopChan: stopChan,
	}, nil
}

func (n *KYCNode) Start(ctx context.Context) error {
	n.wg.Add(2)
	go n.ProcessMessage()
	go n.sign()
	return nil
}

func (n *KYCNode) Stop(ctx context.Context) error {
	n.cancel(nil)
	close(n.done)
	close(n.stopChan)
	n.wg.Wait()
	n.stopped.Store(true)
	return nil
}

func (n *KYCNode) Stopped() bool {
	return n.stopped.Load()
}

func (n *KYCNode) sign() {

	n.log.Info("start to sign message")

	go func() {
		defer n.wg.Done()
		defer func() {
			n.log.Info("exit sign process")
		}()
		for {
			select {
			case <-n.stopChan:
				return
			case req := <-n.signRequestChan:
				var resId = req.ID.(tdtypes.JSONRPCStringID).String()
				n.log.Info(fmt.Sprintf("dealing resId (%s) ", resId))

				var nodeSignRequest types.NodeSignRequestKYC
				if err := json.Unmarshal(req.Params, &nodeSignRequest); err != nil {
					n.log.Error("failed to unmarshal ask request")
					RpcResponse := tdtypes.NewRPCErrorResponse(req.ID, 201, "failed", err.Error())
					if err := n.wsClient.SendMsg(RpcResponse); err != nil {
						n.log.Error("failed to send msg to manager", "err", err)
					}
					continue
				}

				log.Info("request body vrf", "RequestId", nodeSignRequest.RequestMessage.RequestId)

				if nodeSignRequest.RequestMessage.RequestId == "" || nodeSignRequest.RequestMessage.UserAddress == "" || nodeSignRequest.RequestMessage.Commitment.Cmp(big.NewInt(0)) == 0 {
					n.log.Error("block number, request id, user address, or commitment is empty")
					RpcResponse := tdtypes.NewRPCErrorResponse(req.ID, 201, "failed", "block number, request id, user address, or commitment is empty")
					if err := n.wsClient.SendMsg(RpcResponse); err != nil {
						n.log.Error("failed to send msg to manager", "err", err)
					}
					continue
				}
				go func() {
					err := n.confirmCommitmentAndSign(req.ID.(tdtypes.JSONRPCStringID), nodeSignRequest)
					if err != nil {
						log.Error("handle exchange price sign fail", "err", err)
					}
				}()
			}
		}
	}()
}

func (n *KYCNode) confirmCommitmentAndSign(resId tdtypes.JSONRPCStringID, req types.NodeSignRequestKYC) error {
	var err error
	var bSign *sign.Signature
	requestMessage := req.RequestMessage

	bSign, err = n.SignMessage(string(requestMessage.MsgHash)) // 按说直接用 msgHash 就行，这里多转了一次是为了和之前的代码兼容
	if err != nil {
		n.log.Error("failed to sign message", "err", err)
		return err
	}

	if bSign != nil {
		signResponse := types.SignKYCMsgResponse{
			G2Point:    n.keyPairs.GetPubKeyG2().Serialize(),
			Signature:  bSign.Serialize(),
			Commitment: requestMessage.Commitment,
		}
		RpcResponse := tdtypes.NewRPCSuccessResponse(resId, signResponse)
		n.log.Info("node agree the message, start to send response to oracle manager")
		err = n.wsClient.SendMsg(RpcResponse)
		if err != nil {
			n.log.Error("failed to send message to oracle manager", "err", err)
			return err
		} else {
			n.log.Info("send sign response to oracle manager successfully ")
			return nil
		}
	}
	return nil
}

func (n *KYCNode) SignMessage(vrfMessage string) (*sign.Signature, error) {
	var bSign *sign.Signature
	n.log.Info("msg hash", "data", crypto.Keccak256Hash(common.Hex2Bytes(vrfMessage)))
	bSign = n.keyPairs.SignMessage(crypto.Keccak256Hash(common.Hex2Bytes(vrfMessage)))
	n.log.Info("success to sign SubmitOracleSignatureMsg", "signature", bSign.String())
	return bSign, nil
}
