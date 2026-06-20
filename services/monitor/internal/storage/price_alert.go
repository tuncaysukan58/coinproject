package storage

import "time"

// Price alert durumlari.
const (
	AlertStatusActive    = "active"
	AlertStatusTriggered = "triggered"
	AlertStatusCancelled = "cancelled"
)

// Price alert yonleri.
const (
	AlertSideBuy  = "buy"  // fiyat <= hedef → AL sinyali
	AlertSideSell = "sell" // fiyat >= hedef → SAT sinyali
)

// PriceAlertRecord, kullanicinin tanimladigi fiyat alarmi kuralidir.
// Laravel/Filament panelinden yonetilir; Go monitor canli fiyatla karsilastirir.
type PriceAlertRecord struct {
	ID            uint       `gorm:"primaryKey"`
	CreatedAt     time.Time  `gorm:"index"`
	UpdatedAt     time.Time
	Symbol        string     `gorm:"size:32;index;not null"` // ornek: BTCUSDT
	Side          string     `gorm:"size:8;not null"`        // buy | sell
	TriggerPrice  float64    `gorm:"column:trigger_price;not null"`
	Status        string     `gorm:"size:16;index;not null;default:active"`
	Note          string     `gorm:"type:text"`
	TriggeredAt   *time.Time `gorm:"column:triggered_at"`
	TriggeredPrice float64   `gorm:"column:triggered_price"`
}

func (PriceAlertRecord) TableName() string { return "price_alerts" }
