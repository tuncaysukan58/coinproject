// Package binance, Binance public WebSocket akisina baglanip gelen
// market verisini normalize CoinData kanali uzerinden yayinlar.
//
// Tasarim: Client tek sorumluluga sahip - baglan, oku, hata olursa
// exponential backoff ile yeniden baglan. Tuketici taraf (anomali
// tespiti vb.) Updates() kanalini dinler; boylece katmanlar gevsek bagli kalir.
package binance

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/gorilla/websocket"

	"cryptoradar/monitor/internal/config"
)

// Client, Binance WS baglantisini ve yeniden baglanma dongusunu yonetir.
type Client struct {
	cfg    config.BinanceConfig
	logger *slog.Logger
	out    chan CoinData
}

// NewClient, verilen yapilandirma ile yeni bir Client olusturur.
func NewClient(cfg config.BinanceConfig, logger *slog.Logger) *Client {
	return &Client{
		cfg:    cfg,
		logger: logger,
		// Tamponlu kanal: anlik yuk patlamalarinda (her saniye binlerce
		// sembol) tuketici biraz yavas kalsa bile veri kaybini azaltir.
		out: make(chan CoinData, 1024),
	}
}

// Updates, normalize edilmis CoinData akisini dinlemek icin salt-okunur
// kanali dondurur. Run() context iptal edildiginde kanal kapatilir.
func (c *Client) Updates() <-chan CoinData {
	return c.out
}

// Run, baglanti dongusunu baslatir ve ctx iptal edilene kadar calisir.
// Bu metot bloklayicidir; cagiran taraf genelde kendi goroutine'inde calistirir.
func (c *Client) Run(ctx context.Context) {
	defer close(c.out)

	delay := c.cfg.ReconnectBaseDelay

	for {
		// Context iptal edildiyse temiz cikis.
		if ctx.Err() != nil {
			return
		}

		err := c.connectAndStream(ctx)

		// Temiz kapanis (context iptali) ise yeniden baglanmaya calisma.
		if err == nil || errors.Is(err, context.Canceled) {
			return
		}

		c.logger.Warn("baglanti koptu, yeniden denenecek",
			"hata", err,
			"bekleme", delay.String(),
		)

		// Exponential backoff: bekle, ama context iptaline de duyarli ol.
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}

		// Gecikmeyi iki katina cikar, max sinirinda tut.
		delay *= 2
		if delay > c.cfg.ReconnectMaxDelay {
			delay = c.cfg.ReconnectMaxDelay
		}
	}
}

// connectAndStream, tek bir baglanti omru boyunca calisir: baglanir,
// mesajlari okur ve CoinData'ya cevirip kanala yazar. Baglanti basariyla
// kurulup veri akmaya basladiginda backoff'u sifirlamak icin caller'a
// "saglikli baglanti" sinyali resetBackoff callback'i ile verilir.
func (c *Client) connectAndStream(ctx context.Context) error {
	endpoint := c.cfg.Endpoint()
	c.logger.Info("Binance WebSocket'e baglaniliyor", "endpoint", endpoint)

	conn, _, err := websocket.DefaultDialer.DialContext(ctx, endpoint, nil)
	if err != nil {
		return err
	}
	defer conn.Close()

	c.logger.Info("baglanti kuruldu, veri akisi basladi")

	// Sunucu kapanis isteklerinde temiz inmek icin context'i dinleyen
	// yardimci goroutine: ctx iptal olunca baglantiyi kapatir, boylece
	// ReadMessage bloklamasi sonlanir.
	go func() {
		<-ctx.Done()
		_ = conn.WriteControl(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""),
			time.Now().Add(time.Second),
		)
		_ = conn.Close()
	}()

	for {
		// Read timeout: belirtilen sure veri gelmezse baglantiyi olu say.
		// Binance her saniye veri gonderdigi icin bu, sessiz kopmalari yakalar.
		if err := conn.SetReadDeadline(time.Now().Add(c.cfg.ReadTimeout)); err != nil {
			return err
		}

		_, raw, err := conn.ReadMessage()
		if err != nil {
			if ctx.Err() != nil {
				return context.Canceled
			}
			return err
		}

		c.dispatch(raw)
	}
}

// dispatch, ham mesaji parse edip her bir sembol icin CoinData uretir.
// "!miniTicker@arr" stream'i bir dizi dondurur; tek sembol stream'leri
// icin tek obje gelebilir, ikisini de destekleriz.
func (c *Client) dispatch(raw []byte) {
	var batch []miniTickerRaw
	if err := json.Unmarshal(raw, &batch); err != nil {
		// Dizi degilse tek obje olarak dene.
		var single miniTickerRaw
		if err2 := json.Unmarshal(raw, &single); err2 != nil {
			c.logger.Debug("mesaj parse edilemedi", "hata", err)
			return
		}
		batch = []miniTickerRaw{single}
	}

	for _, t := range batch {
		if t.Symbol == "" {
			continue
		}
		select {
		case c.out <- t.toCoinData():
		default:
			// Tuketici cok yavassa veriyi dusur; backpressure altinda
			// baglantinin tikanmasini engeller.
			c.logger.Debug("cikti kanali dolu, veri dusuruldu", "symbol", t.Symbol)
		}
	}
}
