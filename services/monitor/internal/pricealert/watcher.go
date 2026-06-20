// Package pricealert, kullanicinin Filament panelinden tanimladigi fiyat
// alarmlarini canli Binance tick'leriyle karsilastirir ve kosul saglaninca
// Telegram bildirimi gonderir. Otomatik emir ATMAZ — yalnizca sinyal.
package pricealert

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"cryptoradar/monitor/internal/binance"
	"cryptoradar/monitor/internal/notifier"
	"cryptoradar/monitor/internal/storage"
)

// Watcher, aktif fiyat alarmlarini bellekte tutar ve her tick'te kontrol eder.
type Watcher struct {
	store    *storage.Store
	notify   *notifier.Client
	logger   *slog.Logger
	refresh  time.Duration

	mu     sync.RWMutex
	bySym  map[string][]storage.PriceAlertRecord // symbol -> aktif alarmlar
}

// New, yeni bir fiyat alarmi izleyicisi olusturur.
func New(store *storage.Store, notify *notifier.Client, logger *slog.Logger) *Watcher {
	return &Watcher{
		store:   store,
		notify:  notify,
		logger:  logger,
		refresh: 30 * time.Second,
		bySym:   make(map[string][]storage.PriceAlertRecord),
	}
}

// Run, tick akisini dinler ve periyodik olarak DB'den alarmlari yeniler.
// ctx iptal edilince doner.
func (w *Watcher) Run(ctx context.Context, in <-chan binance.CoinData) {
	w.reload(ctx)

	ticker := time.NewTicker(w.refresh)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.reload(ctx)
		case coin, ok := <-in:
			if !ok {
				return
			}
			w.check(ctx, coin)
		}
	}
}

func (w *Watcher) reload(ctx context.Context) {
	alerts, err := w.store.ActivePriceAlerts(ctx)
	if err != nil {
		w.logger.Warn("fiyat alarmlari yuklenemedi", "hata", err)
		return
	}

	idx := make(map[string][]storage.PriceAlertRecord)
	for _, a := range alerts {
		sym := strings.ToUpper(a.Symbol)
		idx[sym] = append(idx[sym], a)
	}

	w.mu.Lock()
	w.bySym = idx
	w.mu.Unlock()

	w.logger.Debug("fiyat alarmlari yenilendi", "aktif", len(alerts))
}

func (w *Watcher) check(ctx context.Context, coin binance.CoinData) {
	w.mu.RLock()
	alerts := w.bySym[strings.ToUpper(coin.Symbol)]
	w.mu.RUnlock()

	for _, alert := range alerts {
		if !w.matches(alert, coin.Price) {
			continue
		}
		w.fire(ctx, alert, coin)
	}
}

// matches, alarm kosulunun saglanip saglanmadigini kontrol eder.
func (w *Watcher) matches(a storage.PriceAlertRecord, price float64) bool {
	switch a.Side {
	case storage.AlertSideBuy:
		return price <= a.TriggerPrice
	case storage.AlertSideSell:
		return price >= a.TriggerPrice
	default:
		return false
	}
}

func (w *Watcher) fire(ctx context.Context, alert storage.PriceAlertRecord, coin binance.CoinData) {
	if err := w.store.TriggerPriceAlert(ctx, alert.ID, coin.Price); err != nil {
		w.logger.Warn("alarm tetiklenemedi", "id", alert.ID, "hata", err)
		return
	}

	// Bellekten kaldir (tekrar tetiklenmesin).
	w.mu.Lock()
	sym := strings.ToUpper(alert.Symbol)
	list := w.bySym[sym]
	filtered := list[:0]
	for _, a := range list {
		if a.ID != alert.ID {
			filtered = append(filtered, a)
		}
	}
	if len(filtered) == 0 {
		delete(w.bySym, sym)
	} else {
		w.bySym[sym] = filtered
	}
	w.mu.Unlock()

	sideLabel := "AL"
	if alert.Side == storage.AlertSideSell {
		sideLabel = "SAT"
	}
	w.logger.Info("fiyat alarmi tetiklendi",
		"symbol", alert.Symbol,
		"side", sideLabel,
		"hedef", alert.TriggerPrice,
		"fiyat", coin.Price,
	)

	if w.notify != nil {
		if err := w.notify.NotifyPriceAlert(ctx, alert, coin.Price); err != nil {
			w.logger.Warn("alarm bildirimi gonderilemedi", "symbol", alert.Symbol, "hata", err)
		}
	}
}
