package dexscreener

// --- DexScreener API ham yanit struct'lari ---
// Yalnizca ihtiyac duydugumuz alanlar modellenir; gerisi yok sayilir.

type searchResponse struct {
	Pairs []pair `json:"pairs"`
}

type pair struct {
	ChainID    string    `json:"chainId"`
	DexID      string    `json:"dexId"`
	URL        string    `json:"url"`
	BaseToken  token     `json:"baseToken"`
	QuoteToken token     `json:"quoteToken"`
	PriceUSD   string    `json:"priceUsd"` // API string olarak doner
	Txns       txnGroups `json:"txns"`
	Volume     timeframe `json:"volume"`
	PriceChng  timeframe `json:"priceChange"`
	Liquidity  liquidity `json:"liquidity"`
	FDV        float64   `json:"fdv"`
	MarketCap  float64   `json:"marketCap"`
}

type token struct {
	Address string `json:"address"`
	Name    string `json:"name"`
	Symbol  string `json:"symbol"`
}

type liquidity struct {
	USD float64 `json:"usd"`
}

type timeframe struct {
	H24 float64 `json:"h24"`
}

type txnGroups struct {
	H24 txnCount `json:"h24"`
}

type txnCount struct {
	Buys  int `json:"buys"`
	Sells int `json:"sells"`
}

// OnChainData, analiz katmaninin kullandigi normalize on-chain anlik
// goruntudur. DexScreener'in en likit eslesen pair'inden turetilir.
//
// Not: DexScreener "holders" (cuzdan sayisi) saglamaz; bu metrik icin
// chain explorer (Etherscan/Solscan vb.) gerekir. Burada likidite, hacim,
// FDV/marketcap ve 24s alim/satim islem sayilari toplanir.
type OnChainData struct {
	ChainID        string  `json:"chain_id"`
	DexID          string  `json:"dex_id"`
	PairURL        string  `json:"pair_url"`
	PriceUSD       float64 `json:"price_usd"`
	LiquidityUSD   float64 `json:"liquidity_usd"`
	FDV            float64 `json:"fdv"`
	MarketCap      float64 `json:"market_cap"`
	Volume24hUSD   float64 `json:"volume_24h_usd"`
	PriceChange24h float64 `json:"price_change_24h"`
	Buys24h        int     `json:"buys_24h"`
	Sells24h       int     `json:"sells_24h"`
}
