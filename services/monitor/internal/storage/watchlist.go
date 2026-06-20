package storage

import "time"

// WatchlistEntry, panelden yonetilen izleme listesi kaydidir.
// Monitor periyodik olarak enabled=true kayitlari okur.
type WatchlistEntry struct {
	ID        uint      `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`

	Symbol  string `gorm:"size:32;uniqueIndex;not null"`
	Enabled bool   `gorm:"default:true;not null"`
	Note    string `gorm:"type:text"`
}

func (WatchlistEntry) TableName() string { return "watchlist_entries" }
