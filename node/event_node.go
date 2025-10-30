package node

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/holiman/uint256"
	"math/rand"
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

type EventNode struct {
	wg         sync.WaitGroup
	done       chan struct{}
	log        log.Logger
	db         *store.Storage
	privateKey *ecdsa.PrivateKey
	from       common.Address

	ctx      context.Context
	cancel   context.CancelFunc
	stopChan chan struct{}
	stopped  atomic.Bool

	wsClient *wsclient.WSClients
	keyPairs *sign.KeyPair

	signTimeout      time.Duration
	waitScanInterval time.Duration
	signRequestChan  chan tdtypes.RPCRequest
}

func NewEventNode(ctx context.Context, db *store.Storage, privKey *ecdsa.PrivateKey, keyPairs *sign.KeyPair, shouldRegister bool, cfg *config.Config, logger log.Logger, shutdown context.CancelCauseFunc) (*EventNode, error) {
	from := crypto.PubkeyToAddress(privKey.PublicKey)

	pubkey := crypto.CompressPubkey(&privKey.PublicKey)
	pubkeyHex := hex.EncodeToString(pubkey)
	logger.Info("event node register information", "publicKey", pubkeyHex, "address", from)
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

	return &EventNode{
		wg:               sync.WaitGroup{},
		done:             make(chan struct{}),
		stopChan:         make(chan struct{}),
		log:              logger,
		db:               db,
		privateKey:       privKey,
		from:             from,
		ctx:              ctx,
		wsClient:         wsClient,
		keyPairs:         keyPairs,
		signRequestChan:  make(chan tdtypes.RPCRequest, 100),
		signTimeout:      cfg.Node.SignTimeout,
		waitScanInterval: cfg.Node.WaitScanInterval,
	}, nil
}

func (n *EventNode) Start(ctx context.Context) error {
	n.wg.Add(2)
	go n.ProcessMessage()
	go n.sign()
	return nil
}

func (n *EventNode) Stop(ctx context.Context) error {
	n.cancel()
	close(n.done)
	n.wg.Wait()
	n.stopped.Store(true)
	return nil
}

func (n *EventNode) Stopped() bool {
	return n.stopped.Load()
}

func (n *EventNode) sign() {
	defer n.wg.Done()

	n.log.Info("start to sign message")

	go func() {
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

				var nodeSignRequest types.NodeSignRequest
				if err := json.Unmarshal(req.Params, &nodeSignRequest); err != nil {
					n.log.Error("failed to unmarshal ask request")
					RpcResponse := tdtypes.NewRPCErrorResponse(req.ID, 201, "failed", err.Error())
					if err := n.wsClient.SendMsg(RpcResponse); err != nil {
						n.log.Error("failed to send msg to manager", "err", err)
					}
					continue
				}

				log.Info("request body event", "RequestId", nodeSignRequest.RequestBody.RequestId)

				if nodeSignRequest.RequestBody.BlockNumber == 0 || nodeSignRequest.RequestBody.RequestId == "" {
					n.log.Error("block number and request id is empty")
					RpcResponse := tdtypes.NewRPCErrorResponse(req.ID, 201, "failed", "block number and request id is empty")
					if err := n.wsClient.SendMsg(RpcResponse); err != nil {
						n.log.Error("failed to send msg to manager", "err", err)
					}
					continue
				}
				go func() {
					err := n.fetchEventAndSign(req.ID.(tdtypes.JSONRPCStringID), nodeSignRequest)
					if err != nil {
						log.Error("handle exchange price sign fail", "err", err)
					}
				}()
			}
		}
	}()
}

func (n *EventNode) fetchEventAndSign(resId tdtypes.JSONRPCStringID, req types.NodeSignRequest) error {
	var err error
	var bSign *sign.Signature
	requestBody := req.RequestBody

	var randomUint256 uint256.Int

	buf := make([]byte, 32)
	_, err = rand.Read(buf)
	if err != nil {
		n.log.Error("failed get rand buf", "err", err)
		return err
	}

	randomUint256.SetBytes(buf)

	n.log.Info("success to get random number", "rand", randomUint256.String())

	bSign, err = n.SignMessage(requestBody.RequestId)
	if bSign != nil {
		signResponse := types.SignVrfMsgResponse{
			G2Point:   n.keyPairs.GetPubKeyG2().Serialize(),
			Signature: bSign.Serialize(),
			RandWord:  randomUint256.ToBig(),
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

func (n *EventNode) SignMessage(vrfMessage string) (*sign.Signature, error) {
	var bSign *sign.Signature
	n.log.Info("msg hash", "data", crypto.Keccak256Hash(common.Hex2Bytes(vrfMessage)))
	bSign = n.keyPairs.SignMessage(crypto.Keccak256Hash(common.Hex2Bytes(vrfMessage)))
	n.log.Info("success to sign SubmitOracleSignatureMsg", "signature", bSign.String())
	return bSign, nil
}
