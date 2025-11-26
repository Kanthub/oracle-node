// 需要补充的实现：替换 VRF 合约绑定 → KYC 合约绑定
package manager

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/roothash-pay/oracle-node/bindings/vrf"
	tmtypes "github.com/tendermint/tendermint/rpc/jsonrpc/types"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/log"

	"github.com/roothash-pay/oracle-node/bindings/bls"
	"github.com/roothash-pay/oracle-node/client"
	"github.com/roothash-pay/oracle-node/config"
	"github.com/roothash-pay/oracle-node/manager/types"
	"github.com/roothash-pay/oracle-node/manager/utils"
	"github.com/roothash-pay/oracle-node/sign"
	"github.com/roothash-pay/oracle-node/store"
	"github.com/roothash-pay/oracle-node/ws/server"

	wsclient "github.com/roothash-pay/oracle-node/ws/client"
	tdtypes "github.com/tendermint/tendermint/rpc/jsonrpc/types"
)

type KYCManager struct {
	wg                 sync.WaitGroup
	done               chan struct{}
	log                log.Logger
	db                 *store.Storage
	wsServer           server.IWebsocketManager
	NodeMembers        []string
	mu                 sync.Mutex
	ctx                context.Context
	stopped            atomic.Bool
	ethChainID         uint64
	privateKey         *ecdsa.PrivateKey
	from               common.Address
	ethClient          *ethclient.Client
	vrfContract        *vrf.VrfManager // *** 暂且写成vrf.VrfManager，后续改成KYCManager
	vrfContractAddr    common.Address
	rawVrfContract     *bind.BoundContract
	blsRegContract     *bls.BLSApkRegistry
	blsRegContractAddr common.Address
	rawBlsRegContract  *bind.BoundContract
	signTimeout        time.Duration
	contractEventChan  chan store.ContractEvent
	vrfPodAddr         common.Address

	kycRequestChan chan tmtypes.RPCRequest
	wsClient       *wsclient.WSClients
}

func NewKYCManager(ctx context.Context, db *store.Storage, wsServer server.IWebsocketManager, cfg *config.Config, shutdown context.CancelCauseFunc, logger log.Logger, priv *ecdsa.PrivateKey) (*KYCManager, error) {
	ethCli, err := client.DialEthClientWithTimeout(ctx, cfg.RhsChainRpc, false)
	if err != nil {
		return nil, err
	}

	log.Info("vrf manage address", "KYCManagerAddress", cfg.KYCManagerAddress)

	vrfContract, err := vrf.NewVrfManager(common.HexToAddress(cfg.KYCManagerAddress), ethCli)
	if err != nil {
		return nil, err
	}
	vParsed, err := vrf.VrfManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	rawVrfContract := bind.NewBoundContract(
		common.HexToAddress(cfg.KYCManagerAddress), *vParsed, ethCli, ethCli,
		ethCli,
	)

	blsRegContract, err := bls.NewBLSApkRegistry(common.HexToAddress(cfg.BlsRegistryAddress), ethCli)
	if err != nil {
		return nil, err
	}
	bParsed, err := bls.BLSApkRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	rawBlsRegContract := bind.NewBoundContract(
		common.HexToAddress(cfg.BlsRegistryAddress), *bParsed, ethCli, ethCli,
		ethCli,
	)

	nodeMemberS := strings.Split(cfg.Manager.NodeMembers, ",")
	for _, nodeMember := range nodeMemberS {
		if err := db.SetActiveMember(nodeMember); err != nil {
			return nil, fmt.Errorf("failed to set node member, err: %v", err)
		}
	}

	contractEventChan := make(chan store.ContractEvent, 100)

	return &KYCManager{
		done:               make(chan struct{}),
		log:                logger,
		db:                 db,
		wsServer:           wsServer,
		NodeMembers:        nodeMemberS,
		ctx:                ctx,
		privateKey:         priv,
		from:               crypto.PubkeyToAddress(priv.PublicKey),
		signTimeout:        cfg.Manager.SignTimeout,
		ethChainID:         cfg.RhsChainID,
		ethClient:          ethCli,
		vrfContract:        vrfContract,
		vrfContractAddr:    common.HexToAddress(cfg.KYCManagerAddress),
		rawVrfContract:     rawVrfContract,
		blsRegContract:     blsRegContract,
		blsRegContractAddr: common.HexToAddress(cfg.BlsRegistryAddress),
		rawBlsRegContract:  rawBlsRegContract,
		contractEventChan:  contractEventChan,
		vrfPodAddr:         common.HexToAddress(cfg.VrfPodAddress),
	}, nil
}

func (m *KYCManager) Start(ctx context.Context) error {
	waitNodeTicker := time.NewTicker(5 * time.Second)
	var done bool
	for !done {
		select {
		case <-waitNodeTicker.C:
			availableNodes := m.availableNodes(m.NodeMembers)
			if len(availableNodes) < len(m.NodeMembers) {
				m.log.Warn("wait node to connect", "availableNodesNum", len(availableNodes), "connectedNodeNum", len(m.NodeMembers))
				done = false
				continue
			} else {
				done = true
				break
			}
		}
	}

	m.wg.Add(1)
	go m.work()
	m.log.Info("manager is started......")
	return nil
}

func (m *KYCManager) Stop(ctx context.Context) error {
	close(m.done)
	m.stopped.Store(true)
	m.log.Info("Server exiting")
	return nil
}

func (m *KYCManager) Stopped() bool {
	return m.stopped.Load()
}

func (m *KYCManager) work() {
	defer m.wg.Done()

	for {
		select {
		case req := <-m.kycRequestChan: // 这里接收 KYC 签名请求, 请求可能来自websocket, rpc， http或者数据库查询

			m.log.Info("received kyc sign request", "req", req)

			var nodeSignRequest types.KycRequestBody
			if err := json.Unmarshal(req.Params, &nodeSignRequest); err != nil {
				m.log.Error("failed to unmarshal kyc sign request")
				RpcResponse := tdtypes.NewRPCErrorResponse(req.ID, 201, "failed", err.Error())
				if err := m.wsClient.SendMsg(RpcResponse); err != nil {
					m.log.Error("failed to send msg to manager", "err", err)
				}
				continue
			}

			log.Info("request body kyc", "UserAddress", nodeSignRequest.UserAddress)
			if nodeSignRequest.UserAddress.Hex() == "" || nodeSignRequest.Name == "" {
				m.log.Error("user address and name is empty")
				RpcResponse := tdtypes.NewRPCErrorResponse(req.ID, 201, "failed", "user address and name is empty")
				if err := m.wsClient.SendMsg(RpcResponse); err != nil {
					m.log.Error("failed to send msg to manager", "err", err)
				}
				continue
			}

			requestMessage, err := m.signKycSignal(&nodeSignRequest) // 计算 DID, Commitment, MsgHash
			if err != nil || requestMessage == nil {
				m.log.Error("failed to get vrf sign signal fail", "err", err)
				continue
			}
			m.log.Info("success to fetch sign signal", "RequestId", requestMessage.RequestId, "UserAddress", requestMessage.UserAddress)

			var signature *sign.G1Point
			var g2Point *sign.G2Point

			var NonSignerPubkeys []vrf.BN254G1Point

			res, err := m.NotifyNodeSubmitKycWithSignature(*requestMessage)
			if err != nil {
				log.Error("sign batch fail", "err", err)
				continue
			}
			m.log.Info("success to sign message", "signature", res.Signature, "req", requestMessage.RequestId)

			signature = res.Signature
			g2Point = res.G2Point
			for _, v := range res.NonSignerPubkeys {
				NonSignerPubkeys = append(NonSignerPubkeys, vrf.BN254G1Point{
					X: v.X.BigInt(new(big.Int)),
					Y: v.Y.BigInt(new(big.Int)),
				})
			}

			m.log.Info("oracle caller", "address", crypto.PubkeyToAddress(m.privateKey.PublicKey))

			opts, err := client.NewTransactOpts(m.ctx, m.ethChainID, m.privateKey)
			if err != nil {
				m.log.Error("failed to new transact opts", "err", err)
				continue
			}

			vrfBatch := vrf.IVrfManagerVrfRandomWords{ // 这里仍然沿用 VRF 的结构体，后续需要替换成 KYC 相关的结构体
				RequestId:   new(big.Int).SetUint64(0),
				RandomWords: []*big.Int{},
				BlockHash:   common.Hash{},
				BlockNumber: big.NewInt(0),
				MsgHash:     crypto.Keccak256Hash(common.Hex2Bytes(requestMessage.RequestId)),
			}

			oracleNonSignerAndSignature := vrf.IBLSApkRegistryOracleNonSignerAndSignature{
				NonSignerPubkeys: NonSignerPubkeys,
				ApkG2: vrf.BN254G2Point{
					X: [2]*big.Int{g2Point.X.A1.BigInt(new(big.Int)), g2Point.X.A0.BigInt(new(big.Int))},
					Y: [2]*big.Int{g2Point.Y.A1.BigInt(new(big.Int)), g2Point.Y.A0.BigInt(new(big.Int))},
				},
				Sigma: vrf.BN254G1Point{
					X: signature.X.BigInt(new(big.Int)),
					Y: signature.Y.BigInt(new(big.Int)),
				},
				TotalStake: big.NewInt(0),
			}

			signatureIsValid, err := sign.VerifySig(signature.G1Affine, g2Point.G2Affine, crypto.Keccak256Hash(common.Hex2Bytes(requestMessage.RequestId)))
			if err != nil {
				m.log.Error("failed to check signature is valid", "err", err)
				continue
			}
			m.log.Info("signature", "is", signatureIsValid)

			tx, err := m.vrfContract.FillRandWordsWithSignature(opts, m.vrfPodAddr, vrfBatch, oracleNonSignerAndSignature)
			if err != nil {
				m.log.Error("failed to craft FillRandWordsWithSignature transaction", "err", err)
				continue
			}
			rTx, err := m.rawVrfContract.RawTransact(opts, tx.Data())
			if err != nil {
				m.log.Error("failed to raw FillRandWordsWithSignature transaction", "err", err)
				continue
			}
			err = m.ethClient.SendTransaction(m.ctx, tx)
			if err != nil {
				m.log.Error("failed to send FillRandWordsWithSignature transaction", "err", err)
				continue
			}

			receipt, err := client.GetTransactionReceipt(m.ctx, m.ethClient, rTx.Hash())
			if err != nil {
				m.log.Error("failed to get fill rand words with signature transaction receipt", "err", err)
				continue
			}

			m.log.Info("success to send fill rand words with signature transaction", "tx_hash", receipt.TxHash.String())

		case <-m.done:
			return
		}
	}
}

func (m *KYCManager) NotifyNodeSubmitKycWithSignature(request types.KycSignMessage) (*types.SignKycResult, error) {
	m.log.Info("received sign request", "UserAddress", request.UserAddress, "requestId", request.RequestId)
	activeMember, err := m.db.GetActiveMember()
	if err != nil {
		m.log.Error("failed to get active member from db", "err", err)
		return nil, err
	}

	m.log.Info("get active member success", "length", len(activeMember.Members))
	for _, mbr := range activeMember.Members {
		m.log.Info("address is", "member", mbr)
	}
	availableNodes := m.availableNodes(activeMember.Members)
	if len(availableNodes) == 0 {
		m.log.Warn("not enough sign node", "availableNodes", availableNodes)
		return nil, errNotEnoughSignNode
	}
	ctx := types.NewContext().WithAvailableNodes(availableNodes).WithRequestId(randomRequestId())
	var resp types.SignKycResult
	var signErr error
	resp, signErr = m.sign(ctx, request, types.NotifyNodeSubmitKycWithSignature)
	if signErr != nil {
		return nil, signErr
	}
	if resp.Signature == nil {
		return nil, errNotEnoughSignal
	}

	return &resp, nil
}

func (m *KYCManager) availableNodes(nodeMembers []string) []string {
	aliveNodes := m.wsServer.AliveNodes()
	m.log.Info("check available nodes", "expected", fmt.Sprintf("%v", nodeMembers), "alive nodes", fmt.Sprintf("%v", aliveNodes))
	availableNodes := make([]string, 0)
	for _, n := range aliveNodes {
		pubkeyBytes, err := hex.DecodeString(n)
		if err != nil {
			continue
		}
		pubkey, err := crypto.DecompressPubkey(pubkeyBytes)
		if err != nil {
			continue
		}
		address := crypto.PubkeyToAddress(*pubkey)

		log.Info("public key to address", "address", address.String())

		if ExistsIgnoreCase(nodeMembers, address.String()) {
			availableNodes = append(availableNodes, n)
		}
	}
	return availableNodes
}

func (m *KYCManager) signKycSignal(req *types.KycRequestBody) (*types.KycSignMessage, error) {
	// 1. 本地计算 DID 和 Commitment
	did := utils.ComputeLocalDID(
		req.Name,
		req.Nationality,
		req.Address,
		req.Age,
		req.IdentityID,
		req.AttrValue,
	)

	C := utils.ComputeCommitment(req.PolicyID, req.Version, req.Name, req.Nationality, req.Address, req.Age, req.IdentityID, req.AttrValue, did)

	// 2. 用 DID 和 commitment 构造 message hash
	msgHash := utils.BuildKycMsgHash(did, C, req.PolicyID, req.Version)

	// 3. 返回一个给 nodes 去签名的结构
	return &types.KycSignMessage{
		RequestId:   uuid.NewString(),
		UserAddress: req.UserAddress.Hex(),
		Commitment:  C,
		MsgHash:     msgHash,
		IsVerified:  true,
	}, nil
}
