package binance

import "testing"

func TestTradeLevels_Dip(t *testing.T) {
	buy, sell := TradeLevels(CoinData{
		Price:     0.444,
		Open:      0.492,
		High:      0.50,
		Low:       0.42,
		ChangePct: -9.76,
	})
	if buy != 0.42 {
		t.Fatalf("buy=%v, want 0.42", buy)
	}
	if sell != 0.492 {
		t.Fatalf("sell=%v, want 0.492", sell)
	}
}

func TestTradeLevels_Pump(t *testing.T) {
	buy, sell := TradeLevels(CoinData{
		Price:     10,
		Open:      9,
		High:      11,
		Low:       8.5,
		ChangePct: 11.1,
	})
	if buy <= 0 || sell <= buy {
		t.Fatalf("invalid levels buy=%v sell=%v", buy, sell)
	}
	if sell != 11 {
		t.Fatalf("sell=%v, want 11", sell)
	}
}
