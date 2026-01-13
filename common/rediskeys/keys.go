package rediskeys

import "fmt"

// ---------- Quote (Market Data) ----------

// Orderbook for a specific exchange + option contract
func QuoteOrderbook(exchange, symbol string) string {
	return fmt.Sprintf("quote:%s:%s:orderbook", exchange, symbol)
}

// Price for a specific exchange + option contract
func QuotePrice(exchange, symbol string) string {
	return fmt.Sprintf("quote:%s:%s:price", exchange, symbol)
}

// Full Chain Ticker for a specific exchange (stores all active option tickers)
func QuoteFullChainTicker(exchange string) string {
	return fmt.Sprintf("quote:fullchain:ticker:%s", exchange)
}

// Greeks for a specific exchange + option contract
func QuoteGreeks(exchange, symbol string) string {
	return fmt.Sprintf("quote:%s:%s:greeks", exchange, symbol)
}

// The unique market data view read by the strategy system
func QuoteView(symbol string) string {
	return fmt.Sprintf("quote:%s:view", symbol)
}

// Market data change notification channel
func QuoteTickChannel(symbol string) string {
	return fmt.Sprintf("ch:quote:%s:tick", symbol)
}

// Internal pubsub channel for raw ticker updates from fetcher -> processor
func InternalRawTickerChannel(exchange string) string {
	return fmt.Sprintf("ch:quote:raw:%s", exchange)
}

// Internal pubsub channel for raw orderbook signal from fetcher -> processor
func InternalRawOrderbookChannel(exchange string) string {
	return fmt.Sprintf("ch:quote:raw_orderbook:%s", exchange)
}

// ---------- Instrument (Option Contract Metadata) ----------

// Metadata for a single option contract
func Instrument(symbol string) string {
	return fmt.Sprintf("instrument:%s", symbol)
}

// Index all option contracts by underlying (e.g., BTC)
func InstrumentByUnderlying(underlying string) string {
	return fmt.Sprintf("instrument:by_underlying:%s", underlying)
}

// Set of all active option contracts for a specific exchange
func InstrumentActiveSet(exchange string) string {
	return fmt.Sprintf("instrument:active:%s", exchange)
}

// ---------- Quote Processor (Structured Data) ----------

// Hash: Contract details
func QuoteContract(exchange, symbol string) string {
	return fmt.Sprintf("quote:contract:%s:%s", exchange, symbol)
}

// ZSET: Call chain sorted by strike
func QuoteChainCall(exchange, underlying, expiry string) string {
	return fmt.Sprintf("quote:chain:%s:%s:%s:call", exchange, underlying, expiry)
}

// ZSET: Put chain sorted by strike
func QuoteChainPut(exchange, underlying, expiry string) string {
	return fmt.Sprintf("quote:chain:%s:%s:%s:put", exchange, underlying, expiry)
}

// ZSET: Open Interest leadership board
func QuoteOITop(exchange, underlying string) string {
	return fmt.Sprintf("quote:oi_top:%s:%s", exchange, underlying)
}

// ZSET: Volume leadership board
func QuoteVolumeTop(exchange, underlying string) string {
	return fmt.Sprintf("quote:volume_top:%s:%s", exchange, underlying)
}

// Hash: Chain summary (ATM IV, Total OI, etc)
func QuoteSummary(exchange, underlying string) string {
	return fmt.Sprintf("quote:summary:%s:%s", exchange, underlying)
}
