package types

import (
	"context"
	"github.com/cpchain-network/oracle-node/sign"
)

type RequestBody struct {
	BlockNumber uint64 `json:"block_number"`
	RequestId   string `json:"request_id"`
}

type NodeSignRequest struct {
	Nodes       []string    `json:"nodes"`
	RequestBody RequestBody `json:"request_body"`
}

type SignMsgResponse struct {
	Signature       []byte  `json:"signature"`
	G2Point         []byte  `json:"g2_point"`
	NonSignerPubkey []byte  `json:"non_signer_pubkey"`
	MarketPrice     float64 `json:"market_price"`
}

type SignResult struct {
	Signature        *sign.G1Point   `json:"signature"`
	G2Point          *sign.G2Point   `json:"g2_point"`
	NonSignerPubkeys []*sign.G1Point `json:"non_signer_pubkeys"`
	MarketPrice      string          `json:"market_price"`
}

type Method string

const (
	NotifyNodeSubmitPriceWithSignature Method = "signMsgBatch"
)

func (m Method) String() string {
	return string(m)
}

// Context ---------------------------------------------
type Context struct {
	ctx            context.Context
	requestId      string
	availableNodes []string
	approvers      []string
	unApprovers    []string
	electionId     uint64
	stateBatchRoot [32]byte
}

func NewContext() Context {
	return Context{
		ctx: context.Background(),
	}
}

func (c Context) RequestId() string {
	return c.requestId
}

func (c Context) AvailableNodes() []string {
	return c.availableNodes
}
func (c Context) Approvers() []string {
	return c.approvers
}

func (c Context) UnApprovers() []string {
	return c.unApprovers
}

func (c Context) StateBatchRoot() [32]byte {
	return c.stateBatchRoot
}

func (c Context) WithRequestId(requestId string) Context {
	c.requestId = requestId
	return c
}

func (c Context) WithAvailableNodes(nodes []string) Context {
	c.availableNodes = nodes
	return c
}

func (c Context) WithApprovers(nodes []string) Context {
	c.approvers = nodes
	return c
}

func (c Context) WithUnApprovers(nodes []string) Context {
	c.unApprovers = nodes
	return c
}

func (c Context) WithStateBatchRoot(stateBatchRoot [32]byte) Context {
	c.stateBatchRoot = stateBatchRoot
	return c
}
