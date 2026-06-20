// Package notifier, analiz sonuclarini Node.js bot servisine (Telegram
// bildirimi) HTTP uzerinden iletir. Bot tarafi mesaji bicimleyip Telegram'a
// gonderir ve skor esigine gore filtreler.
package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"cryptoradar/monitor/internal/binance"
	"cryptoradar/monitor/internal/config"
	"cryptoradar/monitor/internal/ollama"
)

// Client, bot webhook'una POST yapan ince bir HTTP istemcisidir.
type Client struct {
	url  string
	http *http.Client
}

// payload, bot'un /notify endpoint'inin bekledigi govdedir.
type payload struct {
	Symbol    string  `json:"symbol"`
	Score     int     `json:"score"`
	Risk      string  `json:"risk"`
	Summary   string  `json:"summary"`
	Price     float64 `json:"price"`
	ChangePct float64 `json:"change_pct"`
	QuoteVol  float64 `json:"quote_vol"`
}

// NewClient, verilen yapilandirma ile yeni bir bildirim istemcisi olusturur.
func NewClient(cfg config.NotifyConfig) *Client {
	return &Client{
		url:  cfg.URL,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// Notify, bir analizi bota gonderir. Bot, skor esigi/Telegram gonderimini
// kendisi yonetir; buradaki gorev sadece veriyi iletmektir.
func (c *Client) Notify(ctx context.Context, coin binance.CoinData, result ollama.Analysis) error {
	body, err := json.Marshal(payload{
		Symbol:    result.Symbol,
		Score:     result.Score,
		Risk:      result.Risk,
		Summary:   result.Summary,
		Price:     coin.Price,
		ChangePct: coin.ChangePct,
		QuoteVol:  coin.QuoteVol,
	})
	if err != nil {
		return fmt.Errorf("bildirim serilestirilemedi: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("bildirim istegi olusturulamadi: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("bot servisine ulasilamadi (calisiyor mu?): %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("bot %d dondu: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}
