package binance

// TradeLevels, 24s OHLC verisinden basit alis/satis hedefleri uretir.
// Dip senaryosunda destek (low) alis, toparlanma (open/high) satis;
// yukselis senaryosunda pullback alis, direnc (high) satis onerilir.
func TradeLevels(coin CoinData) (buy, sell float64) {
	p := coin.Price
	low := coin.Low
	high := coin.High
	open := coin.Open

	if p <= 0 {
		return 0, 0
	}

	if coin.ChangePct < 0 {
		if low > 0 {
			buy = low
		} else {
			buy = p * 0.99
		}
		if p < buy {
			buy = p * 0.995
		}

		if open > p {
			sell = open
		} else if high > p {
			sell = high
		} else {
			sell = p * 1.03
		}
	} else {
		buy = p * 0.98
		if low > 0 && low < buy {
			buy = low * 1.005
		}

		if high > p {
			sell = high
		} else {
			sell = p * 1.05
		}
	}

	if buy <= 0 || sell <= 0 || sell <= buy {
		return 0, 0
	}
	return buy, sell
}
