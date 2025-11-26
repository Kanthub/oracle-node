package types

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/roothash-pay/oracle-node/sign"
)

type RequestBody struct {
	BlockNumber uint64 `json:"block_number"`
	RequestId   string `json:"request_id"`
}

type NodeSignRequest struct {
	Nodes       []string    `json:"nodes"`
	RequestBody RequestBody `json:"request_body"`
}

type NodeSignRequestKYC struct {
	Nodes          []string       `json:"nodes"`
	RequestMessage KycSignMessage `json:"request_message"`
}

type KycRequestBody struct {
	UserAddress common.Address

	// 敏感信息：只在中心节点计算，不允许广播给节点
	Name        string
	Nationality string
	Address     string
	Age         int64
	IdentityID  int64
	AttrValue   []byte

	// KYC 规则参数
	PolicyID int64
	Version  int64
}

type KycSignMessage struct {
	RequestId   string   `json:"request_id"`
	UserAddress string   `json:"user_address"`
	Commitment  *big.Int `json:"commitment"`
	IsVerified  bool     `json:"is_verified"`
	MsgHash     []byte   `json:"msg_hash"`
}

type SignPriceMsgResponse struct {
	Signature       []byte  `json:"signature"`
	G2Point         []byte  `json:"g2_point"`
	NonSignerPubkey []byte  `json:"non_signer_pubkey"`
	MarketPrice     float64 `json:"market_price"`
}

type SignVrfMsgResponse struct {
	Signature       []byte   `json:"signature"`
	G2Point         []byte   `json:"g2_point"`
	NonSignerPubkey []byte   `json:"non_signer_pubkey"`
	RandWord        *big.Int `json:"rand_word"`
}

type SignEventMsgResponse struct {
	Signature       []byte `json:"signature"`
	G2Point         []byte `json:"g2_point"`
	NonSignerPubkey []byte `json:"non_signer_pubkey"`
	Winner          string `json:"winner"`
}

type SignKYCMsgResponse struct {
	Signature       []byte   `json:"signature"`
	G2Point         []byte   `json:"g2_point"`
	NonSignerPubkey []byte   `json:"non_signer_pubkey"`
	Commitment      *big.Int `json:"commitment"`
}

type SignPriceResult struct {
	Signature        *sign.G1Point   `json:"signature"`
	G2Point          *sign.G2Point   `json:"g2_point"`
	NonSignerPubkeys []*sign.G1Point `json:"non_signer_pubkeys"`
	MarketPrice      string          `json:"market_price"`
}

type SignVrfResult struct {
	Signature        *sign.G1Point   `json:"signature"`
	G2Point          *sign.G2Point   `json:"g2_point"`
	NonSignerPubkeys []*sign.G1Point `json:"non_signer_pubkeys"`
	RandWords        []*big.Int      `json:"rand_words"`
}

type SignEventResult struct {
	Signature        *sign.G1Point   `json:"signature"`
	G2Point          *sign.G2Point   `json:"g2_point"`
	NonSignerPubkeys []*sign.G1Point `json:"non_signer_pubkeys"`
	Winner           string          `json:"winner"`
}

type SignKycResult struct {
	Signature        *sign.G1Point   `json:"signature"`
	G2Point          *sign.G2Point   `json:"g2_point"`
	NonSignerPubkeys []*sign.G1Point `json:"non_signer_pubkeys"`
	IsVerified       bool            `json:"is_verified"`
}

// Method ---------------------------------------------

type Method string

const (
	NotifyNodeSubmitPriceWithSignature Method = "signPriceMsgBatch"
	NotifyNodeSubmitVrfWithSignature   Method = "signVrfMsgBatch"
	NotifyNodeSubmitEventWithSignature Method = "signEventMsgBatch"
	NotifyNodeSubmitKycWithSignature   Method = "signKycMsgBatch"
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
