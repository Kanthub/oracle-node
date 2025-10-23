package manager

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"github.com/google/uuid"
	"github.com/roothash-pay/oracle-node/bindings/vrf"
	"math/big"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/log"

	"github.com/roothash-pay/oracle-node/bindings/bls"
	"github.com/roothash-pay/oracle-node/client"
	"github.com/roothash-pay/oracle-node/config"
	"github.com/roothash-pay/oracle-node/manager/types"
	"github.com/roothash-pay/oracle-node/sign"
	"github.com/roothash-pay/oracle-node/store"
	"github.com/roothash-pay/oracle-node/ws/server"
)

type VrfManager struct {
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
	vrfContract        *vrf.VrfManager
	vrfContractAddr    common.Address
	rawVrfContract     *bind.BoundContract
	blsRegContract     *bls.BLSApkRegistry
	blsRegContractAddr common.Address
	rawBlsRegContract  *bind.BoundContract
	signTimeout        time.Duration
	contractEventChan  chan store.ContractEvent
	vrfPodAddr         common.Address
}

func NewVrfManager(ctx context.Context, db *store.Storage, wsServer server.IWebsocketManager, cfg *config.Config, shutdown context.CancelCauseFunc, logger log.Logger, priv *ecdsa.PrivateKey) (*VrfManager, error) {
	ethCli, err := client.DialEthClientWithTimeout(ctx, cfg.RhsChainRpc, false)
	if err != nil {
		return nil, err
	}

	log.Info("vrf manage address", "VrfManagerAddress", cfg.VrfManagerAddress)

	vrfContract, err := vrf.NewVrfManager(common.HexToAddress(cfg.VrfManagerAddress), ethCli)
	if err != nil {
		return nil, err
	}
	vParsed, err := vrf.VrfManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	rawVrfContract := bind.NewBoundContract(
		common.HexToAddress(cfg.VrfManagerAddress), *vParsed, ethCli, ethCli,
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

	return &VrfManager{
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
		vrfContractAddr:    common.HexToAddress(cfg.VrfManagerAddress),
		rawVrfContract:     rawVrfContract,
		blsRegContract:     blsRegContract,
		blsRegContractAddr: common.HexToAddress(cfg.BlsRegistryAddress),
		rawBlsRegContract:  rawBlsRegContract,
		contractEventChan:  contractEventChan,
		vrfPodAddr:         common.HexToAddress(cfg.VrfPodAddress),
	}, nil
}

func (m *VrfManager) Start(ctx context.Context) error {
	waitNodeTicker := time.NewTicker(5 * time.Second)
	var done bool
	for !done {
		select {
		case <-waitNodeTicker.C:
			availableNodes := m.availableNodes(m.NodeMembers)
			if len(availableNodes) < len(m.NodeMembers) {
				m.log.Warn("wait node to connect", "availableNodesNum", len(availableNodes), "connectedNodeNum", len(m.NodeMembers))
				done = true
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

func (m *VrfManager) Stop(ctx context.Context) error {
	close(m.done)
	m.stopped.Store(true)
	m.log.Info("Server exiting")
	return nil
}

func (m *VrfManager) Stopped() bool {
	return m.stopped.Load()
}

func (m *VrfManager) work() {
	fpTicker := time.NewTicker(time.Minute * 1)
	defer m.wg.Done()

	for {
		select {
		case <-fpTicker.C:
			requestBody, err := m.signVrfSignal()
			if err != nil || requestBody == nil {
				m.log.Error("failed to get vrf sign signal fail", "err", err)
				continue
			}
			m.log.Info("success to fetch sign signal", "RequestId", requestBody.RequestId, "blockNumber", requestBody.BlockNumber)

			var signature *sign.G1Point
			var g2Point *sign.G2Point

			var NonSignerPubkeys []vrf.BN254G1Point

			res, err := m.NotifyNodeSubmitVrfWithSignature(*requestBody)
			if err != nil {
				log.Error("sign batch fail", "err", err)
				continue
			}
			m.log.Info("success to sign message", "signature", res.Signature, "req", requestBody.RequestId)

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

			vrfBatch := vrf.IVrfManagerVrfRandomWords{
				RequestId:   new(big.Int).SetUint64(requestBody.BlockNumber),
				RandomWords: res.RandWords,
				BlockHash:   common.Hash{},
				BlockNumber: big.NewInt(0),
				MsgHash:     crypto.Keccak256Hash(common.Hex2Bytes(requestBody.RequestId)),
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

			signatureIsValid, err := sign.VerifySig(signature.G1Affine, g2Point.G2Affine, crypto.Keccak256Hash(common.Hex2Bytes(requestBody.RequestId)))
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

func (m *VrfManager) NotifyNodeSubmitVrfWithSignature(request types.RequestBody) (*types.SignVrfResult, error) {
	m.log.Info("received sign request", "blockNumber", request.BlockNumber, "requestId", request.RequestId)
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
	var resp types.SignVrfResult
	var signErr error
	resp, signErr = m.sign(ctx, request, types.NotifyNodeSubmitVrfWithSignature)
	if signErr != nil {
		return nil, signErr
	}
	if resp.Signature == nil {
		return nil, errNotEnoughSignal
	}

	return &resp, nil
}

func (m *VrfManager) availableNodes(nodeMembers []string) []string {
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

func (m *VrfManager) signVrfSignal() (*types.RequestBody, error) {
	blockNumber, err := m.ethClient.BlockNumber(context.Background())
	if err != nil {
		return nil, err
	}
	return &types.RequestBody{
		BlockNumber: blockNumber,
		RequestId:   uuid.NewString(),
	}, nil
}
