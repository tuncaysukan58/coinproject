// Package filter, watchlist ve bildirim yonu/gunluk limit kurallarini uygular.
package filter

import (
	"strings"
	"sync"
	"time"

	"cryptoradar/monitor/internal/config"
)

// Gate, analiz ve bildirim on-kontrolu yapar.
type Gate struct {
	cfg config.FilterConfig

	mu          sync.RWMutex
	watchlist   map[string]struct{} // bos = kisit yok
	dailyCount  map[string]int
	dailyDate   string
}

// New, yeni bir filtre kapisi olusturur.
func New(cfg config.FilterConfig) *Gate {
	g := &Gate{
		cfg:        cfg,
		watchlist:  make(map[string]struct{}),
		dailyCount: make(map[string]int),
	}
	if len(cfg.WatchlistSymbols) > 0 {
		g.SetWatchlist(cfg.WatchlistSymbols)
	}
	return g
}

// SetWatchlist, aktif izleme listesini gunceller (buyuk harf normalize).
func (g *Gate) SetWatchlist(symbols []string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.watchlist = make(map[string]struct{}, len(symbols))
	for _, s := range symbols {
		s = strings.ToUpper(strings.TrimSpace(s))
		if s != "" {
			g.watchlist[s] = struct{}{}
		}
	}
}

// WatchlistSize, aktif sembol sayisini doner.
func (g *Gate) WatchlistSize() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return len(g.watchlist)
}

// AllowAnalyze, sembolun analiz kuyruguna girebilip giremeyecegini kontrol eder.
func (g *Gate) AllowAnalyze(symbol string) bool {
	if !g.cfg.WatchlistOnly {
		return true
	}
	return g.inWatchlist(symbol)
}

// AllowNotify, bildirim yonu ve gunluk limit kontrolu yapar.
func (g *Gate) AllowNotify(symbol string, changePct float64) bool {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))

	if g.cfg.WatchlistOnly && !g.inWatchlist(symbol) {
		return false
	}

	switch g.cfg.Direction {
	case "dip":
		if changePct >= 0 {
			return false
		}
	case "pump":
		if changePct <= 0 {
			return false
		}
	}

	if g.cfg.DailyNotifyLimit <= 0 {
		return true
	}

	g.mu.Lock()
	defer g.mu.Unlock()

	today := time.Now().Format("2006-01-02")
	if g.dailyDate != today {
		g.dailyDate = today
		g.dailyCount = make(map[string]int)
	}

	if g.dailyCount[symbol] >= g.cfg.DailyNotifyLimit {
		return false
	}
	return true
}

// RecordNotify, basarili bildirimden sonra gunluk sayaci artirir.
func (g *Gate) RecordNotify(symbol string) {
	if g.cfg.DailyNotifyLimit <= 0 {
		return
	}

	symbol = strings.ToUpper(strings.TrimSpace(symbol))
	g.mu.Lock()
	defer g.mu.Unlock()

	today := time.Now().Format("2006-01-02")
	if g.dailyDate != today {
		g.dailyDate = today
		g.dailyCount = make(map[string]int)
	}
	g.dailyCount[symbol]++
}

func (g *Gate) inWatchlist(symbol string) bool {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))
	g.mu.RLock()
	defer g.mu.RUnlock()

	if len(g.watchlist) == 0 {
		return true
	}
	_, ok := g.watchlist[symbol]
	return ok
}
