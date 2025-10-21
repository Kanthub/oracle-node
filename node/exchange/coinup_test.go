package exchange

import (
	"testing"
)

func TestClient_isZero(t *testing.T) {
	if isZero(0) {
		t.Log(true)
	} else {
		t.Log(false)
	}
}

func TestClient_GetMarketPrice(t *testing.T) {
	cpCli, err := NewCoinUpClient("https://openapi.coinup.io")
	if err != nil {
		t.Error("new CoinUp client", "err", err)
		return
	}
	price, err := cpCli.GetMarketPrice()
	if err != nil {
		t.Error("get market price", "err", err)
		return
	}
	t.Log("price===", price)
}
