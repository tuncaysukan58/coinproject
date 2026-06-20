package binance

import (
	"strconv"
	"strings"
	"time"
)

// miniTickerRaw, Binance "!miniTicker@arr" stream'inden gelen ham JSON
// objesini temsil eder. Alan adlari Binance protokolundeki tek harfli
// anahtarlarla eslesir (bkz: Binance WS API dokumantasyonu).
//
// Tum fiyat/hacim degerleri Binance tarafinda string olarak gonderilir;
// bu yuzden burada string olarak alip CoinData'ya cevirirken parse ederiz.
type miniTickerRaw struct {
	EventType string `json:"e"` // "24hrMiniTicker"
	EventTime int64  `json:"E"` // event zamani (ms epoch)
	Symbol    string `json:"s"` // ornek: BTCUSDT
	Close     string `json:"c"` // son (kapanis) fiyat
	Open      string `json:"o"` // 24sa onceki acilis fiyati
	High      string `json:"h"` // 24sa en yuksek
	Low       string `json:"l"` // 24sa en dusuk
	BaseVol   string `json:"v"` // 24sa toplam base asset hacmi
	QuoteVol  string `json:"q"` // 24sa toplam quote asset hacmi (USDT cinsi)
}

// CoinData, sistem genelinde dolasacak normalize edilmis piyasa anlik
// goruntusudur. Anomali tespiti, Ollama analizi ve persistence katmanlari
// hep bu temiz struct uzerinden calisir; ham Binance formatina bagimli kalmaz.
type CoinData struct {
	Symbol    string    `json:"symbol"`
	Price     float64   `json:"price"`      // son fiyat
	Open      float64   `json:"open"`       // 24sa acilis
	High      float64   `json:"high"`       // 24sa en yuksek
	Low       float64   `json:"low"`        // 24sa en dusuk
	BaseVol   float64   `json:"base_vol"`   // base asset hacmi
	QuoteVol  float64   `json:"quote_vol"`  // quote (USDT) hacmi
	ChangePct float64   `json:"change_pct"` // 24sa yuzde degisim
	EventAt   time.Time `json:"event_at"`   // Binance event zamani
}

// toCoinData, ham miniTicker objesini normalize CoinData'ya cevirir.
// Parse hatalarinda ilgili alan 0 kalir; tek bir bozuk alan tum
// veriyi dusurmemeli (defensive parsing).
func (m miniTickerRaw) toCoinData() CoinData {
	price := parseFloat(m.Close)
	open := parseFloat(m.Open)

	var changePct float64
	if open > 0 {
		changePct = (price - open) / open * 100
	}

	return CoinData{
		Symbol:    m.Symbol,
		Price:     price,
		Open:      open,
		High:      parseFloat(m.High),
		Low:       parseFloat(m.Low),
		BaseVol:   parseFloat(m.BaseVol),
		QuoteVol:  parseFloat(m.QuoteVol),
		ChangePct: changePct,
		EventAt:   time.UnixMilli(m.EventTime),
	}
}

func parseFloat(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}

// knownQuotes, Binance sembolundeki olasi quote asset son ekleridir.
// Uzun olanlar once denenir (ornek FDUSD, USDT).
var knownQuotes = []string{
	"FDUSD", "USDC", "USDT", "TUSD", "BUSD", "DAI",
	"TRY", "EUR", "BRL", "GBP", "AUD", "ARS",
	"BTC", "ETH", "BNB", "SOL", "XRP",
}

// BaseAsset, bir Binance sembolunden (ornek "RIFUSDT") base asset'i (RIF)
// cikarir. Bilinen bir quote son eki bulunamazsa sembol oldugu gibi doner.
func BaseAsset(symbol string) string {
	s := strings.ToUpper(strings.TrimSpace(symbol))
	for _, q := range knownQuotes {
		if len(s) > len(q) && strings.HasSuffix(s, q) {
			return strings.TrimSuffix(s, q)
		}
	}
	return s
}
