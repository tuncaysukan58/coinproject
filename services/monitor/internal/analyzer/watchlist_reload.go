// Watchlist yenileme: panelden eklenen sembolleri periyodik okur.
package analyzer

import (
	"context"
	"log/slog"
	"time"

	"cryptoradar/monitor/internal/config"
	"cryptoradar/monitor/internal/filter"
	"cryptoradar/monitor/internal/storage"
)

// RunWatchlistReloader, DB'deki aktif watchlist'i gate'e yazar.
func RunWatchlistReloader(ctx context.Context, store *storage.Store, gate *filter.Gate, cfg config.FilterConfig, log *slog.Logger) {
	if store == nil || gate == nil {
		return
	}

	reload := func() {
		symbols, err := store.ListActiveWatchlist(ctx)
		if err != nil {
			log.Warn("watchlist okunamadi", "hata", err)
			return
		}
		if len(symbols) > 0 {
			gate.SetWatchlist(symbols)
			log.Debug("watchlist guncellendi", "adet", len(symbols))
		}
	}

	reload()
	ticker := time.NewTicker(cfg.WatchlistReload)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			reload()
		}
	}
}
