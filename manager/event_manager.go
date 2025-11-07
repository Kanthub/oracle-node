package manager

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"github.com/roothash-pay/oracle-node/sign"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/roothash-pay/oracle-node/bindings/event"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/log"

	"github.com/roothash-pay/oracle-node/bindings/bls"
	"github.com/roothash-pay/oracle-node/client"
	"github.com/roothash-pay/oracle-node/config"
	"github.com/roothash-pay/oracle-node/manager/types"
	"github.com/roothash-pay/oracle-node/store"
	"github.com/roothash-pay/oracle-node/ws/server"
)

type EventManager struct {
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
	eventContract      *event.EventManager
	eventContractAddr  common.Address
	rawEventContract   *bind.BoundContract
	blsRegContract     *bls.BLSApkRegistry
	blsRegContractAddr common.Address
	rawBlsRegContract  *bind.BoundContract
	signTimeout        time.Duration
	contractEventChan  chan store.ContractEvent
	eventPodAddr       common.Address
	smClient           *client.SportMonksClient
}

func NewEventManager(ctx context.Context, db *store.Storage, wsServer server.IWebsocketManager, cfg *config.Config, shutdown context.CancelCauseFunc, logger log.Logger, priv *ecdsa.PrivateKey) (*EventManager, error) {
	ethCli, err := client.DialEthClientWithTimeout(ctx, cfg.RhsChainRpc, false)
	if err != nil {
		return nil, err
	}

	log.Info("event manage address", "EventManagerAddress", cfg.EventManagerAddress)

	eventContract, err := event.NewEventManager(common.HexToAddress(cfg.EventManagerAddress), ethCli)
	if err != nil {
		return nil, err
	}
	eParsed, err := event.EventManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	rawEventContract := bind.NewBoundContract(
		common.HexToAddress(cfg.EventManagerAddress), *eParsed, ethCli, ethCli,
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

	smClient, err := client.NewSportMonksClient(cfg.SportMonks.BaseUrl, cfg.SportMonks.ApiToken)
	if err != nil {
		return nil, err
	}

	return &EventManager{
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
		eventContract:      eventContract,
		eventContractAddr:  common.HexToAddress(cfg.EventManagerAddress),
		rawEventContract:   rawEventContract,
		blsRegContract:     blsRegContract,
		blsRegContractAddr: common.HexToAddress(cfg.BlsRegistryAddress),
		rawBlsRegContract:  rawBlsRegContract,
		contractEventChan:  contractEventChan,
		eventPodAddr:       common.HexToAddress(cfg.EventPodAddress),
		smClient:           smClient,
	}, nil
}

func (m *EventManager) Start(ctx context.Context) error {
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

	fetchTicker := time.NewTicker(1 * time.Hour)
	go m.fetchDailyFixtures()
	go func() {
		for {
			select {
			case <-fetchTicker.C:
				m.fetchDailyFixtures()
			case <-m.done:
				return
			}
		}
	}()

	m.wg.Add(1)
	go m.work()

	m.log.Info("manager is started......")
	return nil
}

func (m *EventManager) Stop(ctx context.Context) error {

	close(m.done)
	m.stopped.Store(true)
	m.log.Info("Server exiting")
	return nil
}

func (m *EventManager) Stopped() bool {
	return m.stopped.Load()
}

func (m *EventManager) work() {
	fpTicker := time.NewTicker(time.Second * 10)
	defer m.wg.Done()

	for {
		select {
		case <-fpTicker.C:
			today := time.Now().Format("2006-01-02")

			fixtures, err := m.db.GetAllFixturesForDate(today)
			if err != nil {
				m.log.Error("failed to get fixtures for date", "err", err)
				return
			}

			for _, fixtureData := range fixtures {
				fixture := fixtureData.Fixture

				processed, _ := m.db.IsFixtureProcessed(fixture.ID)
				if processed {
					continue
				}

				isFinished, err := m.smClient.CheckFixtureIsFinished(fixture.ID)
				if err != nil {
					m.log.Error("failed to check fixture isFinished", "err", err)
					return
				}

				if !isFinished {
					continue
				}

				m.log.Info("found finished fixture", "id", fixture.ID, "name", fixture.Name, "state_id", fixture.StateID)

				requestBody, err := m.signEventSignal(fixtureData.Fixture.ID)
				if err != nil || requestBody == nil {
					m.log.Error("failed to get vrf sign signal fail", "err", err)
					continue
				}
				m.log.Info("success to fetch sign signal", "RequestId", requestBody.RequestId, "blockNumber", requestBody.BlockNumber)

				var signature *sign.G1Point
				var g2Point *sign.G2Point

				var NonSignerPubkeys []event.BN254G1Point

				res, err := m.NotifyNodeSubmitEventWithSignature(*requestBody)
				if err != nil {
					log.Error("sign batch fail", "err", err)
					continue
				}
				m.log.Info("success to sign message", "signature", res.Signature, "req", requestBody.RequestId)

				signature = res.Signature
				g2Point = res.G2Point
				for _, v := range res.NonSignerPubkeys {
					NonSignerPubkeys = append(NonSignerPubkeys, event.BN254G1Point{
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

				eventBatch := event.IEventManagerPredictEvents{
					RequestId:   new(big.Int).SetUint64(requestBody.BlockNumber),
					Winner:      res.Winner,
					BlockHash:   common.Hash{},
					BlockNumber: big.NewInt(0),
					MsgHash:     crypto.Keccak256Hash(common.Hex2Bytes(requestBody.RequestId)),
				}

				oracleNonSignerAndSignature := event.IBLSApkRegistryOracleNonSignerAndSignature{
					NonSignerPubkeys: NonSignerPubkeys,
					ApkG2: event.BN254G2Point{
						X: [2]*big.Int{g2Point.X.A1.BigInt(new(big.Int)), g2Point.X.A0.BigInt(new(big.Int))},
						Y: [2]*big.Int{g2Point.Y.A1.BigInt(new(big.Int)), g2Point.Y.A0.BigInt(new(big.Int))},
					},
					Sigma: event.BN254G1Point{
						X: signature.X.BigInt(new(big.Int)),
						Y: signature.Y.BigInt(new(big.Int)),
					},
					TotalStake: big.NewInt(0),
				}

				signatureIsValid, err := sign.VerifySig(signature.G1Affine, g2Point.G2Affine, crypto.Keccak256Hash(common.Hex2Bytes(res.Winner)))
				if err != nil {
					m.log.Error("failed to check signature is valid", "err", err)
					continue
				}
				m.log.Info("signature", "is", signatureIsValid)

				tx, err := m.eventContract.FillEventResultWithSignature(opts, m.eventPodAddr, eventBatch, oracleNonSignerAndSignature)
				if err != nil {
					m.log.Error("failed to craft FillRandWordsWithSignature transaction", "err", err)
					continue
				}
				rTx, err := m.rawEventContract.RawTransact(opts, tx.Data())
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

				if err := m.db.MarkFixtureProcessed(fixtureData.Fixture.ID, res.Winner, time.Now().Unix()); err != nil {
					m.log.Error("failed to mark fixture as processed", "err", err)
				}

				m.log.Info("success to send fill rand words with signature transaction", "tx_hash", receipt.TxHash.String())

			}

		case <-m.done:
			return
		}
	}
}

func (m *EventManager) NotifyNodeSubmitEventWithSignature(request types.RequestBody) (*types.SignEventResult, error) {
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
	var resp types.SignEventResult
	var signErr error
	resp, signErr = m.sign(ctx, request, types.NotifyNodeSubmitEventWithSignature)
	if signErr != nil {
		return nil, signErr
	}
	if resp.Signature == nil {
		return nil, errNotEnoughSignal
	}

	return &resp, nil
}

func (m *EventManager) availableNodes(nodeMembers []string) []string {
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

func (m *EventManager) signEventSignal(id int64) (*types.RequestBody, error) {
	blockNumber, err := m.ethClient.BlockNumber(context.Background())
	if err != nil {
		return nil, err
	}
	return &types.RequestBody{
		BlockNumber: blockNumber,
		RequestId:   strconv.FormatInt(id, 10),
	}, nil
}

func (m *EventManager) fetchDailyFixtures() {
	today := time.Now().Format("2006-01-02")
	m.log.Info("fetching fixtures for today", "date", today)

	fixtures, err := m.smClient.GetFixturesByDate(today)
	if err != nil {
		m.log.Error("failed to fetch fixtures", "err", err)
		return
	}

	m.log.Info("fetched fixtures", "count", len(fixtures))

	if len(fixtures) == 0 {
		return
	}

	if err := m.db.StoreFixturesForDate(today, fixtures, time.Now().Unix()); err != nil {
		m.log.Error("failed to update fixtures in db", "err", err)
		return
	}

	m.log.Info("successfully updated fixtures in database", "count", len(fixtures))
}
