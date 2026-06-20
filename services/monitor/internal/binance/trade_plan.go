package binance

// TradePlan, alis/satis/stop ve risk-odul metriklerini icerir.
type TradePlan struct {
	Buy        float64
	Sell       float64
	Stop       float64
	ProfitPct  float64 // (sell-buy)/buy * 100
	RiskPct    float64 // (buy-stop)/buy * 100
	RewardRisk float64 // profit/risk orani
}

// TradePlan, 24s OHLC'den islem plani uretir.
// stopLossPct: alis fiyatinin yuzde kaci altinda stop (ornek: 4 = %4).
func BuildTradePlan(coin CoinData, stopLossPct float64) TradePlan {
	buy, sell := TradeLevels(coin)
	if buy <= 0 || sell <= 0 {
		return TradePlan{}
	}

	if stopLossPct <= 0 {
		stopLossPct = 4
	}

	stop := buy * (1 - stopLossPct/100)
	if coin.Low > 0 && coin.Low < stop {
		stop = coin.Low * 0.995
	}
	if stop <= 0 || stop >= buy {
		stop = buy * 0.96
	}

	profitPct := (sell - buy) / buy * 100
	riskPct := (buy - stop) / buy * 100

	rr := 0.0
	if riskPct > 0 {
		rr = profitPct / riskPct
	}

	return TradePlan{
		Buy:        buy,
		Sell:       sell,
		Stop:       stop,
		ProfitPct:  round4(profitPct),
		RiskPct:    round4(riskPct),
		RewardRisk: round4(rr),
	}
}

func round4(v float64) float64 {
	return float64(int(v*10000+0.5)) / 10000
}
