package manager

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	tmjson "github.com/tendermint/tendermint/libs/json"
	tmtypes "github.com/tendermint/tendermint/rpc/jsonrpc/types"

	"github.com/roothash-pay/oracle-node/manager/types"
	"github.com/roothash-pay/oracle-node/sign"
	"github.com/roothash-pay/oracle-node/ws/server"
)

func (m *EventManager) sign(ctx types.Context, request types.RequestBody, method types.Method) (types.SignEventResult, error) {
	respChan := make(chan server.ResponseMsg)
	stopChan := make(chan struct{})

	if err := m.wsServer.RegisterResChannel(ctx.RequestId(), respChan, stopChan); err != nil {
		m.log.Error("failed to register response channel at signing step", "err", err)
		return types.SignEventResult{}, err
	}
	m.log.Info("Registered ResChannel with requestID", "requestID", ctx.RequestId())

	errSendChan := make(chan struct{})
	responseNodes := make(map[string]struct{})

	var err error
	var respNumber int
	var validSignResult types.SignEventResult
	var g2Point *sign.G2Point
	var g2Points []*sign.G2Point
	var g1Point *sign.G1Point
	var g1Points []*sign.G1Point
	var NonSignerPubkeys []*sign.G1Point
	var winnerList []string

	wg := &sync.WaitGroup{}
	wg.Add(1)
	go func() {
		cctx, cancel := context.WithTimeout(context.Background(), m.signTimeout)
		defer func() {
			m.log.Info("exit signing process")
			cancel()
			close(stopChan)
			wg.Done()
		}()
		for {
			select {
			case <-errSendChan:
				return
			case resp := <-respChan:
				m.log.Info(fmt.Sprintf("signed response: %s", resp.RpcResponse.String()), "node", resp.SourceNode)
				if !ExistsIgnoreCase(ctx.AvailableNodes(), resp.SourceNode) { // ignore the message which the sender should not be involved in approver set
					continue
				}
				func() {
					defer func() {
						responseNodes[resp.SourceNode] = struct{}{}
					}()
					if resp.RpcResponse.Error != nil {
						m.log.Error("Unrecognized error code",
							"err_code", resp.RpcResponse.Error.Code,
							"err_data", resp.RpcResponse.Error.Data,
							"err_message", resp.RpcResponse.Error.Message)
						return
					} else {
						var signResponse types.SignEventMsgResponse
						if err = tmjson.Unmarshal(resp.RpcResponse.Result, &signResponse); err != nil {
							m.log.Error("failed to unmarshal sign response", "err", err)
							return
						}
						if signResponse.Winner == "" {
							g1Point, err = new(sign.G1Point).Deserialize(signResponse.NonSignerPubkey)
							if err != nil {
								m.log.Error("failed to deserialize g1Point", "err", err)
								return
							}
							NonSignerPubkeys = append(NonSignerPubkeys, g1Point)
							return
						} else {
							respNumber++ // fix node available
							winnerList = append(winnerList, signResponse.Winner)
						}

						dG2Point, err := g2Point.Deserialize(signResponse.G2Point)
						if err != nil {
							m.log.Error("failed to deserialize g2Point", "err", err)
							return
						}

						dSign, err := g1Point.Deserialize(signResponse.Signature)
						if err != nil {
							m.log.Error("failed to deserialize signature", "err", err)
							return
						}
						g2Points = append(g2Points, dG2Point)
						g1Points = append(g1Points, dSign)
						return
					}
				}()

			case <-cctx.Done():
				m.log.Warn("wait for signature timeout", "requestId", ctx.RequestId(), "received responses len", respNumber)
				return
			default:
				if respNumber == len(ctx.AvailableNodes()) {
					m.log.Info("received all signing responses", "requestId", ctx.RequestId(), "received responses len", respNumber)
					return
				}
			}
		}
	}()

	m.sendToNodes(ctx, request, method, errSendChan)
	wg.Wait()

	if respNumber < len(ctx.AvailableNodes())*2/3 {
		return validSignResult, errNotEnoughSignal
	}
	aSign, aG2Point := aggregateSignaturesAndG2Point(g1Points, g2Points)
	if aSign != nil {
		validSignResult = types.SignEventResult{
			NonSignerPubkeys: NonSignerPubkeys,
			Signature:        aSign,
			G2Point:          aG2Point,
			Winner:           findMostFrequentString(winnerList),
		}
	}
	return validSignResult, nil
}

func (m *EventManager) sendToNodes(ctx types.Context, request types.RequestBody, method types.Method, errSendChan chan struct{}) {
	nodes := ctx.AvailableNodes()
	nodeRequest := types.NodeSignRequest{
		Nodes:       ctx.Approvers(),
		RequestBody: request,
	}
	requestBz, err := json.Marshal(nodeRequest)
	if err != nil {
		m.log.Error("failed to json marshal node request", "err", err)
		errSendChan <- struct{}{}
		return
	}

	rpcRequest := tmtypes.NewRPCRequest(tmtypes.JSONRPCStringID(ctx.RequestId()), method.String(), requestBz)
	for _, node := range nodes {
		go func(node string, request tmtypes.RPCRequest) {
			if err := m.wsServer.SendMsg(
				server.RequestMsg{
					RpcRequest: request,
					TargetNode: node,
				}); err != nil {
				m.log.Error("failed to send sign request to nodes", "err", err)
				errSendChan <- struct{}{}
				return
			}
		}(node, rpcRequest)
	}
}

func findMostFrequentString(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	countMap := make(map[string]int)

	for _, str := range strs {
		countMap[str]++
	}

	var mostFrequent string
	maxCount := 0

	for str, count := range countMap {
		if count > maxCount {
			maxCount = count
			mostFrequent = str
		}
	}

	return mostFrequent
}
