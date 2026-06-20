// Package dexscreener, DexScreener public API'sinden bir tokenin on-chain
// likidite/hacim verisini ceker. CEX sembolu (ornek BTCUSDT) base asset'ine
// (BTC) gore aranir ve en likit eslesen pair secilir.
package dexscreener

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"cryptoradar/monitor/internal/config"
)

// Client, DexScreener API istemcisidir.
type Client struct {
	baseURL string
	http    *http.Client
}

// NewClient, verilen yapilandirma ile yeni bir istemci olusturur.
func NewClient(cfg config.DexConfig) *Client {
	return &Client{
		baseURL: strings.TrimRight(cfg.BaseURL, "/"),
		http:    &http.Client{Timeout: cfg.Timeout},
	}
}

// Lookup, verilen base asset (ornek "RIF") icin en likit eslesen pair'in
// on-chain verisini doner. Eslesme bulunamazsa (nil, nil) doner; bu hata
// degildir (token DEX'te islem gormuyor olabilir).
func (c *Client) Lookup(ctx context.Context, base string) (*OnChainData, error) {
	base = strings.ToUpper(strings.TrimSpace(base))
	if base == "" {
		return nil, nil
	}

	endpoint := fmt.Sprintf("%s/latest/dex/search?q=%s", c.baseURL, url.QueryEscape(base))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("istek olusturulamadi: %w", err)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("dexscreener'a ulasilamadi: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return nil, fmt.Errorf("dexscreener %d dondu: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}

	var sr searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return nil, fmt.Errorf("dexscreener yaniti cozumlenemedi: %w", err)
	}

	best := pickBestPair(sr.Pairs, base)
	if best == nil {
		return nil, nil
	}

	return &OnChainData{
		ChainID:        best.ChainID,
		DexID:          best.DexID,
		PairURL:        best.URL,
		PriceUSD:       parseFloat(best.PriceUSD),
		LiquidityUSD:   best.Liquidity.USD,
		FDV:            best.FDV,
		MarketCap:      best.MarketCap,
		Volume24hUSD:   best.Volume.H24,
		PriceChange24h: best.PriceChng.H24,
		Buys24h:        best.Txns.H24.Buys,
		Sells24h:       best.Txns.H24.Sells,
	}, nil
}

// pickBestPair, base sembolu tam eslesen pair'ler arasindan en yuksek 24sa
// HACME sahip olani secer (likidite tiebreaker). Likiditeye gore secmek
// riskli: DexScreener'da likiditesi sahte sekilde sisirilmis scam pool'lar
// vardir. Gercek hacim ise taklidi cok daha zor bir sinyaldir.
func pickBestPair(pairs []pair, base string) *pair {
	var best *pair
	for i := range pairs {
		p := &pairs[i]
		if !strings.EqualFold(p.BaseToken.Symbol, base) {
			continue
		}
		if best == nil ||
			p.Volume.H24 > best.Volume.H24 ||
			(p.Volume.H24 == best.Volume.H24 && p.Liquidity.USD > best.Liquidity.USD) {
			best = p
		}
	}
	return best
}

func parseFloat(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return f
}
