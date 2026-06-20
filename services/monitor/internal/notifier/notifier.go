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
	"cryptoradar/monitor/internal/storage"
)

// Client, bot webhook'una POST yapan ince bir HTTP istemcisidir.
type Client struct {
	url         string
	stopLossPct float64
	http        *http.Client
}

// payload, bot'un /notify endpoint'inin bekledigi govdedir.
type payload struct {
	Symbol     string  `json:"symbol"`
	Score      int     `json:"score"`
	Risk       string  `json:"risk"`
	Summary    string  `json:"summary"`
	Price      float64 `json:"price"`
	BuyPrice   float64 `json:"buy_price"`
	SellPrice  float64 `json:"sell_price"`
	StopPrice  float64 `json:"stop_price"`
	ProfitPct  float64 `json:"profit_pct"`
	RiskPct    float64 `json:"risk_pct"`
	RewardRisk float64 `json:"reward_risk"`
	ChangePct  float64 `json:"change_pct"`
	QuoteVol   float64 `json:"quote_vol"`
	ChainID    string  `json:"chain_id,omitempty"`
	DexID      string  `json:"dex_id,omitempty"`
}

// NewClient, verilen yapilandirma ile yeni bir bildirim istemcisi olusturur.
func NewClient(cfg config.NotifyConfig, filterCfg config.FilterConfig) *Client {
	return &Client{
		url:         cfg.URL,
		stopLossPct: filterCfg.StopLossPct,
		http:        &http.Client{Timeout: cfg.Timeout},
	}
}

// Notify, bir analizi bota gonderir. Bot, skor esigi/Telegram gonderimini
// kendisi yonetir; buradaki gorev sadece veriyi iletmektir.
func (c *Client) Notify(ctx context.Context, coin binance.CoinData, result ollama.Analysis, onchainChain, onchainDex string) error {
	plan := binance.BuildTradePlan(coin, c.stopLossPct)

	body, err := json.Marshal(payload{
		Symbol:     result.Symbol,
		Score:      result.Score,
		Risk:       result.Risk,
		Summary:    result.Summary,
		Price:      coin.Price,
		BuyPrice:   plan.Buy,
		SellPrice:  plan.Sell,
		StopPrice:  plan.Stop,
		ProfitPct:  plan.ProfitPct,
		RiskPct:    plan.RiskPct,
		RewardRisk: plan.RewardRisk,
		ChangePct:  coin.ChangePct,
		QuoteVol:   coin.QuoteVol,
		ChainID:    onchainChain,
		DexID:      onchainDex,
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

// priceAlertPayload, fiyat alarmi bildirimi icin bot govdesi.
type priceAlertPayload struct {
	Type         string  `json:"type"` // "price_alert"
	Symbol       string  `json:"symbol"`
	Side         string  `json:"side"` // buy | sell
	TriggerPrice float64 `json:"trigger_price"`
	CurrentPrice float64 `json:"current_price"`
	Note         string  `json:"note,omitempty"`
}

// NotifyPriceAlert, tetiklenen fiyat alarmini bota gonderir.
func (c *Client) NotifyPriceAlert(ctx context.Context, alert storage.PriceAlertRecord, currentPrice float64) error {
	body, err := json.Marshal(priceAlertPayload{
		Type:         "price_alert",
		Symbol:       alert.Symbol,
		Side:         alert.Side,
		TriggerPrice: alert.TriggerPrice,
		CurrentPrice: currentPrice,
		Note:         alert.Note,
	})
	if err != nil {
		return fmt.Errorf("alarm bildirimi serilestirilemedi: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("istek olusturulamadi: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("bot servisine ulasilamadi: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("bot %d dondu: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}
