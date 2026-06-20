package storage

import "context"

// ListActiveWatchlist, enabled=true sembolleri doner.
func (s *Store) ListActiveWatchlist(ctx context.Context) ([]string, error) {
	var rows []WatchlistEntry
	if err := s.db.WithContext(ctx).
		Where("enabled = ?", true).
		Order("symbol ASC").
		Find(&rows).Error; err != nil {
		return nil, err
	}

	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Symbol)
	}
	return out, nil
}
