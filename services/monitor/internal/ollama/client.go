// Package ollama, yerel olarak calisan Ollama sunucusuyla HTTP uzerinden
// haberlesir. AnalyzeCoin, bir CoinData anlik goruntusunu "Yatirim Danismani"
// rolundeki llama3.1 modeline gonderir ve modelin JSON formatindaki
// (skor / risk / ozet) yanitini tipli bir Analysis nesnesine cevirir.
package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"cryptoradar/monitor/internal/binance"
	"cryptoradar/monitor/internal/config"
	"cryptoradar/monitor/internal/dexscreener"
)

// Risk seviyeleri (modelin donmesi beklenen degerler).
const (
	RiskLow    = "low"
	RiskMedium = "medium"
	RiskHigh   = "high"
)

// Analysis, Ollama'dan donen yapilandirilmis analiz sonucudur.
// Bu struct ayni zamanda persistence (Laravel/PostgreSQL) ve bildirim
// (Telegram) katmanlarinda kullanilacak ortak sozlesmedir.
type Analysis struct {
	Symbol  string    `json:"symbol"`
	Score   int       `json:"score"`   // 0-100 firsat skoru
	Risk    string    `json:"risk"`    // low | medium | high
	Summary string    `json:"summary"` // kisa Turkce gerekce
	Model   string    `json:"model"`   // analizi yapan model (audit icin)
	At      time.Time `json:"at"`      // analiz zamani
}

// Client, Ollama sunucusuna istek atan HTTP istemcisidir.
type Client struct {
	baseURL   string
	model     string
	timeout   time.Duration // tek analiz icin ust sure (context ile uygulanir)
	keepAlive string        // modeli bellekte tutma suresi (ornek: "10m")
	http      *http.Client
}

// NewClient, verilen yapilandirma ile yeni bir Ollama istemcisi olusturur.
//
// Not: http.Client.Timeout bilerek 0 birakilir; zaman asimini her istek icin
// context uzerinden uygularız. Boylece warmup (soguk yukleme) icin uzun,
// normal analiz icin kisa sure tanimlayabiliriz.
func NewClient(cfg config.OllamaConfig) *Client {
	return &Client{
		baseURL:   strings.TrimRight(cfg.URL, "/"),
		model:     cfg.Model,
		timeout:   cfg.Timeout,
		keepAlive: cfg.KeepAlive,
		http:      &http.Client{},
	}
}

// --- Ollama /api/chat istek & yanit govdeleri ---

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model     string        `json:"model"`
	Messages  []chatMessage `json:"messages"`
	Stream    bool          `json:"stream"`
	Format    any           `json:"format,omitempty"`     // JSON schema -> ciktiyi semaya zorlar
	KeepAlive string        `json:"keep_alive,omitempty"` // modeli bellekte tut (soguk start'i onler)
	Options   chatOptions   `json:"options"`
}

// analysisSchema, Ollama "structured outputs" icin JSON semasidir. Bu sema
// modele dayatilir; boylece kucuk modeller bile score'u tam sayi, risk'i
// gecerli enum olarak dondurmek zorunda kalir (serbest metin uretemez).
var analysisSchema = json.RawMessage(`{
  "type": "object",
  "properties": {
    "score":   {"type": "integer", "minimum": 0, "maximum": 100},
    "risk":    {"type": "string", "enum": ["low", "medium", "high"]},
    "summary": {"type": "string"}
  },
  "required": ["score", "risk", "summary"]
}`)

type chatOptions struct {
	Temperature float64 `json:"temperature"`
	NumPredict  int     `json:"num_predict"` // uretilecek max token; kisa JSON icin sinirla
}

type chatResponse struct {
	Message chatMessage `json:"message"`
	Done    bool        `json:"done"`
}

// modelOutput, modelin "content" alaninda dondurdugu JSON'in semasidir.
type modelOutput struct {
	Score   int    `json:"score"`
	Risk    string `json:"risk"`
	Summary string `json:"summary"`
}

const systemPrompt = `Sen kidemli bir kripto yatirim danismanisin. Sana verilen
anlik piyasa ve (varsa) on-chain verisini degerlendirip SADECE gecerli JSON dondur.
JSON semasi: {"score": <0-100 tam sayi>, "risk": "low|medium|high", "summary": "<en fazla 2 cumle Turkce gerekce>"}.
score: kisa vadeli firsat potansiyeli (yuksek = daha cazip).
risk: oynaklik VE likiditeye gore risk seviyesi (dusuk likidite = yuksek risk).
On-chain likidite dusukse veya satislar alimlardan cok fazlaysa riski yuksek degerlendir.
Asla JSON disinda metin, markdown veya aciklama ekleme.`

// Warmup, modeli onceden bellege yukler. Boylece ilk gercek analiz, soguk
// yukleme (~birkac GB) gecikmesine takilmaz. Soguk yukleme uzun surebilecegi
// icin burada cagrinin kendi genis timeout'u kullanilir.
func (c *Client) Warmup(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	reqBody := chatRequest{
		Model:     c.model,
		Stream:    false,
		KeepAlive: c.keepAlive,
		Messages: []chatMessage{
			{Role: "user", Content: "ping"},
		},
	}
	if _, err := c.doChat(ctx, reqBody); err != nil {
		return err
	}
	return nil
}

// AnalyzeCoin, tek bir CoinData'yi (ve varsa on-chain veriyi) modele gonderip
// Analysis dondurur. onchain nil olabilir; bu durumda yalnizca CEX verisi
// kullanilir. ctx, cagiran tarafin iptal kontrolu icindir; ayrica istek
// bazinda yapilandirilmis timeout uygulanir.
func (c *Client) AnalyzeCoin(ctx context.Context, coin binance.CoinData, onchain *dexscreener.OnChainData) (Analysis, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	userPrompt := fmt.Sprintf(
		"Sembol: %s\nFiyat: %.8f\n24sa Degisim: %.2f%%\n24sa Yuksek: %.8f\n24sa Dusuk: %.8f\nQuote Hacim (USDT): %.2f",
		coin.Symbol, coin.Price, coin.ChangePct, coin.High, coin.Low, coin.QuoteVol,
	)

	if onchain != nil {
		userPrompt += fmt.Sprintf(
			"\n\n-- On-chain (%s/%s) --\nLikidite (USD): %.0f\nFDV: %.0f\nMarketCap: %.0f\n24sa DEX Hacim (USD): %.0f\n24sa Alim/Satim: %d/%d",
			onchain.ChainID, onchain.DexID,
			onchain.LiquidityUSD, onchain.FDV, onchain.MarketCap,
			onchain.Volume24hUSD, onchain.Buys24h, onchain.Sells24h,
		)
	}

	reqBody := chatRequest{
		Model:     c.model,
		Stream:    false,
		Format:    analysisSchema,
		KeepAlive: c.keepAlive,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		// Dusuk sicaklik -> daha tutarli/deterministik analiz.
		// num_predict: ciktimiz kisa bir JSON; token sinirlamak inference
		// suresini ciddi sekilde kisaltir (ozellikle CPU'da).
		Options: chatOptions{Temperature: 0.2, NumPredict: 256},
	}

	chatResp, err := c.doChat(ctx, reqBody)
	if err != nil {
		return Analysis{}, err
	}

	var out modelOutput
	if err := json.Unmarshal([]byte(chatResp.Message.Content), &out); err != nil {
		return Analysis{}, fmt.Errorf("model JSON ciktisi gecersiz: %w (icerik: %q)", err, chatResp.Message.Content)
	}

	return Analysis{
		Symbol:  coin.Symbol,
		Score:   clampScore(out.Score),
		Risk:    normalizeRisk(out.Risk),
		Summary: strings.TrimSpace(out.Summary),
		Model:   c.model,
		At:      time.Now(),
	}, nil
}

// doChat, /api/chat'e POST yapip yaniti cozumleyen ortak yardimcidir.
func (c *Client) doChat(ctx context.Context, reqBody chatRequest) (chatResponse, error) {
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return chatResponse{}, fmt.Errorf("istek serilestirilemedi: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(payload))
	if err != nil {
		return chatResponse{}, fmt.Errorf("istek olusturulamadi: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return chatResponse{}, fmt.Errorf("ollama'ya ulasilamadi (calisiyor mu?): %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return chatResponse{}, fmt.Errorf("ollama %d dondu: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var chatResp chatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return chatResponse{}, fmt.Errorf("ollama yaniti cozumlenemedi: %w", err)
	}

	return chatResp, nil
}

func clampScore(s int) int {
	switch {
	case s < 0:
		return 0
	case s > 100:
		return 100
	default:
		return s
	}
}

func normalizeRisk(r string) string {
	switch strings.ToLower(strings.TrimSpace(r)) {
	case RiskLow, "dusuk":
		return RiskLow
	case RiskHigh, "yuksek":
		return RiskHigh
	default:
		return RiskMedium
	}
}
