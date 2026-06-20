package binance

import "testing"

func TestBuildTradePlan_Dip(t *testing.T) {
	plan := BuildTradePlan(CoinData{
		Price:     0.444,
		Open:      0.492,
		High:      0.50,
		Low:       0.42,
		ChangePct: -9.76,
	}, 4)

	if plan.Buy != 0.42 {
		t.Fatalf("buy=%v", plan.Buy)
	}
	if plan.Sell != 0.492 {
		t.Fatalf("sell=%v", plan.Sell)
	}
	if plan.Stop <= 0 || plan.Stop >= plan.Buy {
		t.Fatalf("stop=%v invalid", plan.Stop)
	}
	if plan.ProfitPct <= 0 {
		t.Fatalf("profit=%v", plan.ProfitPct)
	}
	if plan.RewardRisk <= 0 {
		t.Fatalf("rr=%v", plan.RewardRisk)
	}
}
