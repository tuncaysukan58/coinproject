package storage

import "time"

// AnalysisRecord, bir anomali tespiti + Ollama analizinin kalici kaydidir.
// Tek (denormalize) tablo: hem analizi (skor/risk/ozet) hem de analizi
// tetikleyen piyasa anlik goruntusunu (fiyat/degisim/hacim) birlikte saklar.
// Bu yapi, Laravel/Filament panelinde gecmis analizleri sorgulamak ve
// ileride backtest yapmak icin idealdir.
type AnalysisRecord struct {
	ID        uint      `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"index"` // kayit zamani (gorm otomatik doldurur)

	// --- Piyasa anlik goruntusu (anomali aninda) ---
	Symbol    string    `gorm:"size:32;index;not null"`
	Price     float64   `gorm:"not null"`
	ChangePct float64   `gorm:"column:change_pct;not null"`
	QuoteVol  float64   `gorm:"column:quote_vol;not null"`
	EventAt   time.Time `gorm:"column:event_at"` // Binance event zamani

	// --- Ollama analiz sonucu ---
	Score   int    `gorm:"index;not null"`
	Risk    string `gorm:"size:16;index;not null"` // low | medium | high
	Summary string `gorm:"type:text"`
	Model   string `gorm:"size:64"` // analizi yapan model (audit)

	// --- On-chain (DexScreener) zenginlestirmesi (opsiyonel) ---
	OnChain      bool    `gorm:"column:on_chain;default:false"` // on-chain veri bulundu mu
	ChainID      string  `gorm:"column:chain_id;size:32"`
	DexID        string  `gorm:"column:dex_id;size:32"`
	LiquidityUSD float64 `gorm:"column:liquidity_usd"`
	FDV          float64 `gorm:"column:fdv"`
	MarketCap    float64 `gorm:"column:market_cap"`
	DexVolume24h float64 `gorm:"column:dex_volume_24h"`
	Buys24h      int     `gorm:"column:buys_24h"`
	Sells24h     int     `gorm:"column:sells_24h"`

	// --- Islem plani + sinyal sonucu (backtest) ---
	BuyPrice          float64    `gorm:"column:buy_price"`
	SellPrice         float64    `gorm:"column:sell_price"`
	StopPrice         float64    `gorm:"column:stop_price"`
	Outcome           string     `gorm:"column:outcome;size:16;index;default:pending"`
	OutcomeNote       string     `gorm:"column:outcome_note;type:text"`
	OutcomeProfitPct  float64    `gorm:"column:outcome_profit_pct"`
	OutcomeCheckedAt  *time.Time `gorm:"column:outcome_checked_at"`
}

// TableName, gorm icin tablo adini sabitler.
func (AnalysisRecord) TableName() string {
	return "analyses"
}
