// Package config, ortam degiskenlerini (.env) okuyup uygulama genelinde
// kullanilan tipli bir yapilandirma nesnesine donusturur.
//
// Tasarim notu: API anahtarlari ve endpoint'ler kod icine gomulmez;
// hepsi ortam degiskenlerinden gelir. Boylece ayni binary farkli
// ortamlarda (local / staging / prod) ayni sekilde calisir.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config, servisin ihtiyac duydugu tum yapilandirmayi tutar.
type Config struct {
	Binance  BinanceConfig
	Ollama   OllamaConfig
	Analysis AnalysisConfig
	Filter   FilterConfig
	Database DatabaseConfig
	Notify   NotifyConfig
	Dex      DexConfig
	Outcome  OutcomeConfig
	LogLevel string
}

// OutcomeConfig, sinyal isabet takibi ayarlari.
type OutcomeConfig struct {
	Enabled     bool
	BinanceREST string        // ornek: https://api.binance.com
	EvalAfter   time.Duration // sinyalden sonra bekle (ornek: 1h)
	Window      time.Duration // degerlendirme penceresi (ornek: 24h)
	Interval    time.Duration // kontrol araligi
	BatchSize   int
	Timeout     time.Duration
}

// FilterConfig, watchlist ve bildirim filtreleri.
type FilterConfig struct {
	WatchlistOnly      bool     // true ise yalnizca watchlist'teki semboller
	WatchlistSymbols   []string // env'den virgulle ayrilmis yedek liste
	Direction          string   // both | dip | pump
	DailyNotifyLimit   int      // sembol basina gunluk bildirim limiti (0=sinirsiz)
	StopLossPct        float64  // stop-loss yuzdesi (alis alti)
	WatchlistReload    time.Duration
}

// DexConfig, DexScreener on-chain veri zenginlestirmesi icin ayarlar.
// Enabled=false ise analizler on-chain veri olmadan yapilir.
type DexConfig struct {
	Enabled bool
	BaseURL string
	Timeout time.Duration
}

// NotifyConfig, analiz sonuclarinin Node.js bot servisine (Telegram bildirimi)
// iletilmesi icin ayarlar. Enabled=false ise bildirim gonderilmez.
type NotifyConfig struct {
	Enabled bool
	URL     string // bot webhook adresi, ornek: http://localhost:3001/notify
	Timeout time.Duration
}

// DatabaseConfig, PostgreSQL baglantisi icin ayarlar. Enabled=false ise
// servis veritabanisiz calisir (analizler yalnizca loglanir).
type DatabaseConfig struct {
	Enabled  bool
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string // disable | require | verify-full ...
	TimeZone string
}

// DSN, gorm postgres surucusu icin baglanti dizesini uretir.
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode, d.TimeZone,
	)
}

// OllamaConfig, yerel Ollama sunucusu ile HTTP haberlesmesine ozel ayarlar.
type OllamaConfig struct {
	URL       string        // ornek: http://localhost:11434
	Model     string        // ornek: llama3.1
	Timeout   time.Duration // tek analiz icin ust sure siniri
	KeepAlive string        // modeli bellekte tutma suresi (ornek: "10m")
}

// AnalysisConfig, hangi tick'lerin Ollama'ya gonderilecegini belirleyen
// anomali esik ve hiz sinirlama (rate-limit) ayarlari. Ollama'yi saniyede
// binlerce tick'le bogmamak icin kritik.
type AnalysisConfig struct {
	Enabled       bool          // false ise yalnizca konsola tick basilir
	MinChangePct  float64       // |24sa % degisim| bu esigi gecerse aday
	MinQuoteVol   float64       // minimum USDT hacmi (dusuk likiditeyi ele)
	Cooldown      time.Duration // ayni sembol icin tekrar analiz araligi
	MaxConcurrent int           // es zamanli Ollama cagrisi tavani
}

// BinanceConfig, Binance WebSocket baglantisina ozel ayarlar.
type BinanceConfig struct {
	WSURL  string // ornek: wss://stream.binance.com:9443/ws
	Stream string // ornek: !miniTicker@arr

	ReconnectBaseDelay time.Duration // ilk yeniden deneme gecikmesi
	ReconnectMaxDelay  time.Duration // ust sinir (exponential backoff tavani)
	ReadTimeout        time.Duration // bu sure veri gelmezse baglanti olu sayilir
}

// Endpoint, tam WebSocket adresini dondurur (base + stream).
func (b BinanceConfig) Endpoint() string {
	return fmt.Sprintf("%s/%s", strings.TrimRight(b.WSURL, "/"), b.Stream)
}

// Load, calisma dizinindeki .env dosyasini (varsa) yukler ve Config uretir.
// .env bulunamazsa hata vermez; degerler gercek ortam degiskenlerinden okunur.
func Load() (*Config, error) {
	// .env opsiyonel: production'da genelde gercek env vars kullanilir.
	_ = godotenv.Load()

	cfg := &Config{
		LogLevel: getEnv("LOG_LEVEL", "info"),
		Binance: BinanceConfig{
			WSURL:  getEnv("BINANCE_WS_URL", "wss://stream.binance.com:9443/ws"),
			Stream: getEnv("BINANCE_STREAM", "!miniTicker@arr"),
		},
		Ollama: OllamaConfig{
			URL:       getEnv("OLLAMA_URL", "http://localhost:11434"),
			Model:     getEnv("OLLAMA_MODEL", "llama3.1"),
			KeepAlive: getEnv("OLLAMA_KEEP_ALIVE", "10m"),
		},
		Analysis: AnalysisConfig{
			Enabled:       getEnvBool("ANALYSIS_ENABLED", true),
			MaxConcurrent: getEnvInt("ANALYSIS_MAX_CONCURRENT", 1),
		},
		Filter: FilterConfig{
			WatchlistOnly:    getEnvBool("FILTER_WATCHLIST_ONLY", false),
			WatchlistSymbols: parseCSV(getEnv("WATCHLIST", "")),
			Direction:        strings.ToLower(getEnv("FILTER_DIRECTION", "both")),
			DailyNotifyLimit: getEnvInt("FILTER_DAILY_NOTIFY_LIMIT", 3),
			StopLossPct:      4,
		},
		Database: DatabaseConfig{
			Enabled:  getEnvBool("DB_ENABLED", false),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", ""),
			Name:     getEnv("DB_NAME", "cryptoradar"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
			TimeZone: getEnv("DB_TIMEZONE", "Europe/Istanbul"),
		},
		Notify: NotifyConfig{
			Enabled: getEnvBool("NOTIFY_ENABLED", false),
			URL:     getEnv("NOTIFY_URL", "http://localhost:3001/notify"),
		},
		Dex: DexConfig{
			Enabled: getEnvBool("DEX_ENABLED", false),
			BaseURL: getEnv("DEX_BASE_URL", "https://api.dexscreener.com"),
		},
		Outcome: OutcomeConfig{
			Enabled:     getEnvBool("OUTCOME_ENABLED", true),
			BinanceREST: getEnv("BINANCE_REST_URL", "https://api.binance.com"),
			BatchSize:   getEnvInt("OUTCOME_BATCH_SIZE", 20),
		},
	}

	var err error
	if cfg.Binance.ReconnectBaseDelay, err = getEnvDuration("WS_RECONNECT_BASE_DELAY", time.Second); err != nil {
		return nil, err
	}
	if cfg.Binance.ReconnectMaxDelay, err = getEnvDuration("WS_RECONNECT_MAX_DELAY", 30*time.Second); err != nil {
		return nil, err
	}
	if cfg.Binance.ReadTimeout, err = getEnvDuration("WS_READ_TIMEOUT", 60*time.Second); err != nil {
		return nil, err
	}

	if cfg.Ollama.Timeout, err = getEnvDuration("OLLAMA_TIMEOUT", 120*time.Second); err != nil {
		return nil, err
	}

	if cfg.Analysis.MinChangePct, err = getEnvFloat("ANALYSIS_MIN_CHANGE_PCT", 5.0); err != nil {
		return nil, err
	}
	if cfg.Analysis.MinQuoteVol, err = getEnvFloat("ANALYSIS_MIN_QUOTE_VOL", 1_000_000); err != nil {
		return nil, err
	}
	if cfg.Analysis.Cooldown, err = getEnvDuration("ANALYSIS_COOLDOWN", 5*time.Minute); err != nil {
		return nil, err
	}

	if cfg.Analysis.MaxConcurrent < 1 {
		cfg.Analysis.MaxConcurrent = 1
	}

	if cfg.Notify.Timeout, err = getEnvDuration("NOTIFY_TIMEOUT", 5*time.Second); err != nil {
		return nil, err
	}

	if cfg.Dex.Timeout, err = getEnvDuration("DEX_TIMEOUT", 8*time.Second); err != nil {
		return nil, err
	}

	if cfg.Filter.StopLossPct, err = getEnvFloat("FILTER_STOP_LOSS_PCT", 4.0); err != nil {
		return nil, err
	}
	if cfg.Filter.WatchlistReload, err = getEnvDuration("FILTER_WATCHLIST_RELOAD", 30*time.Second); err != nil {
		return nil, err
	}

	if cfg.Outcome.EvalAfter, err = getEnvDuration("OUTCOME_EVAL_AFTER", time.Hour); err != nil {
		return nil, err
	}
	if cfg.Outcome.Window, err = getEnvDuration("OUTCOME_WINDOW", 24*time.Hour); err != nil {
		return nil, err
	}
	if cfg.Outcome.Interval, err = getEnvDuration("OUTCOME_CHECK_INTERVAL", 15*time.Minute); err != nil {
		return nil, err
	}
	if cfg.Outcome.Timeout, err = getEnvDuration("OUTCOME_TIMEOUT", 10*time.Second); err != nil {
		return nil, err
	}
	if cfg.Outcome.BatchSize < 1 {
		cfg.Outcome.BatchSize = 20
	}

	switch cfg.Filter.Direction {
	case "both", "dip", "pump":
	default:
		cfg.Filter.Direction = "both"
	}

	return cfg, nil
}

func parseCSV(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.ToUpper(strings.TrimSpace(p))
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch raw {
	case "":
		return fallback
	case "1", "true", "yes", "y", "on":
		return true
	default:
		return false
	}
}

func getEnvInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return n
}

func getEnvFloat(key string, fallback float64) (float64, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("gecersiz sayi formati %q=%q: %w", key, raw, err)
	}
	return f, nil
}

func getEnvDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("gecersiz sure formati %q=%q: %w", key, raw, err)
	}
	return d, nil
}
