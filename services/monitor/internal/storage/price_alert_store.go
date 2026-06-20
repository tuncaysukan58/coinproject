package storage

import (
	"context"
	"fmt"
	"time"
)

// ActivePriceAlerts, tetiklenmemis (active) tum fiyat alarmlarini doner.
func (s *Store) ActivePriceAlerts(ctx context.Context) ([]PriceAlertRecord, error) {
	var alerts []PriceAlertRecord
	err := s.db.WithContext(ctx).
		Where("status = ?", AlertStatusActive).
		Find(&alerts).Error
	if err != nil {
		return nil, fmt.Errorf("aktif alarmlar okunamadi: %w", err)
	}
	return alerts, nil
}

// TriggerPriceAlert, alarmi tetiklenmis olarak isaretler.
func (s *Store) TriggerPriceAlert(ctx context.Context, id uint, price float64) error {
	now := time.Now()
	res := s.db.WithContext(ctx).
		Model(&PriceAlertRecord{}).
		Where("id = ? AND status = ?", id, AlertStatusActive).
		Updates(map[string]any{
			"status":          AlertStatusTriggered,
			"triggered_at":    now,
			"triggered_price": price,
		})
	if res.Error != nil {
		return fmt.Errorf("alarm guncellenemedi: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("alarm bulunamadi veya zaten tetiklendi: id=%d", id)
	}
	return nil
}
