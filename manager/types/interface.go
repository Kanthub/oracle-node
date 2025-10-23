package types

type SignService interface {
	NotifyNodeSubmitPriceWithSignature(request RequestBody) (*SignPriceResult, error)
}
