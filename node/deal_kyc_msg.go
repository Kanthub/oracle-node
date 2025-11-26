package node

import (
	"errors"
	"fmt"

	"github.com/roothash-pay/oracle-node/manager/types"

	tdtypes "github.com/tendermint/tendermint/rpc/jsonrpc/types"
	tmtypes "github.com/tendermint/tendermint/rpc/jsonrpc/types"
)

func (n *KYCNode) ProcessMessage() {
	n.log.Info("process websocket message")

	reqChan := make(chan tmtypes.RPCRequest)
	stopChan := make(chan struct{})

	if err := n.wsClient.RegisterResChannel(reqChan, stopChan); err != nil {
		n.log.Error("failed to register request channel with websocket client", "err", err)
		return
	}

	go func() {
		defer n.wg.Done()
		defer func() {
			close(reqChan)
			close(stopChan)
		}()
		for {
			select {
			case <-n.ctx.Done():
				n.log.Info("KYCNode ProcessMessage exiting due to context done")
				return
			case rpcReq, ok := <-reqChan:
				if !ok {
					n.log.Info("reqChan closed, exiting ProcessMessage")
					return
				} // Added check for channel closure, to avoid panic and avoid busy loop on closed channel
				reqId := rpcReq.ID.(tdtypes.JSONRPCStringID).String()
				n.log.Info(fmt.Sprintf("receive request method : %s", rpcReq.Method), "reqId", reqId)
				if rpcReq.Method == types.NotifyNodeSubmitVrfWithSignature.String() {
					if err := n.writeChan(n.signRequestChan, rpcReq); err != nil {
						n.log.Error("failed to write msg to sign channel,channel blocked ", "err", err)
					}
				} else {
					n.log.Error(fmt.Sprintf("unknown rpc request method : %s ", rpcReq.Method))
				}
			}
		}
	}()
}

func (n *KYCNode) writeChan(cache chan tdtypes.RPCRequest, msg tdtypes.RPCRequest) error {
	select {
	case cache <- msg:
		if msg.Method == types.NotifyNodeSubmitVrfWithSignature.String() {
			n.log.Info("write msg to sign channel successfully")
		}
		return nil
	default:
		return errors.New(msg.Method + " channel blocked,can not write!")
	}
}
