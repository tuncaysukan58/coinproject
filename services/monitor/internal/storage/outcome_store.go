package storage

import (
	"context"
	"time"
)

// ListPendingOutcomes, degerlendirilmeyi bekleyen analizleri doner.
func (s *Store) ListPendingOutcomes(ctx context.Context, evalAfter time.Time, limit int) ([]AnalysisRecord, error) {
	var rows []AnalysisRecord
	q := s.db.WithContext(ctx).
		Where("outcome = ? OR outcome = ''", OutcomePending).
		Where("created_at <= ?", evalAfter).
		Order("created_at ASC").
		Limit(limit)

	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// UpdateOutcome, sinyal sonucunu yazar.
func (s *Store) UpdateOutcome(ctx context.Context, id uint, outcome, note string, profitPct float64, buy, sell, stop float64) error {
	now := time.Now()
	updates := map[string]any{
		"outcome":            outcome,
		"outcome_note":       note,
		"outcome_profit_pct": profitPct,
		"outcome_checked_at": now,
	}
	if buy > 0 {
		updates["buy_price"] = buy
	}
	if sell > 0 {
		updates["sell_price"] = sell
	}
	if stop > 0 {
		updates["stop_price"] = stop
	}
	return s.db.WithContext(ctx).Model(&AnalysisRecord{}).Where("id = ?", id).Updates(updates).Error
}

// OutcomeStats, isabet istatistiklerini doner.
type OutcomeStats struct {
	Win     int64
	Loss    int64
	Expired int64
	Pending int64
}

func (s *Store) OutcomeStats(ctx context.Context) (OutcomeStats, error) {
	var st OutcomeStats
	type row struct {
		Outcome string
		Cnt     int64
	}
	var rows []row
	if err := s.db.WithContext(ctx).
		Model(&AnalysisRecord{}).
		Select("outcome, count(*) as cnt").
		Group("outcome").
		Find(&rows).Error; err != nil {
		return st, err
	}
	for _, r := range rows {
		switch r.Outcome {
		case OutcomeWin:
			st.Win = r.Cnt
		case OutcomeLoss:
			st.Loss = r.Cnt
		case OutcomeExpired:
			st.Expired = r.Cnt
		case OutcomePending, "":
			st.Pending += r.Cnt
		}
	}
	return st, nil
}
