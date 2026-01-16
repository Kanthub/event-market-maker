package rediskeys

import "fmt"

// ---------- Quote (Market Data) ----------

// Orderbook for a specific exchange + option contract
func QuoteOrderbook(exchange, symbol string) string {
	return fmt.Sprintf("quote:orderbook:%s:%s", exchange, symbol)
}

// Price for a specific exchange + option contract
func QuotePrice(exchange, symbol string) string {
	return fmt.Sprintf("quote:price:%s:%s", exchange, symbol)
}

// Full Chain Ticker for a specific exchange (stores all active option tickers)
// Type: HASH (field: symbol, value: json)
func QuoteFullChainTicker(exchange string) string {
	return fmt.Sprintf("quote:fullchain:ticker:%s", exchange)
}

// Full Chain Risk (OKX opt-summary)
func QuoteFullChainRisk(exchange string) string {
	return fmt.Sprintf("quote:fullchain:risk:%s", exchange)
}

// Full Chain Trade (OKX tickers)
func QuoteFullChainTrade(exchange string) string {
	return fmt.Sprintf("quote:fullchain:trade:%s", exchange)
}

// Full Chain Ticker Snapshot for Processor (stores all active option tickers as single JSON)
// Type: STRING (value: RawQuoteData JSON)
func QuoteFullChainSnapshot(exchange string) string {
	return fmt.Sprintf("quote:fullchain:snapshot:%s", exchange)
}

// Full Chain Snapshot Risk
func QuoteFullChainSnapshotRisk(exchange string) string {
	return fmt.Sprintf("quote:fullchain:snapshot:%s:risk", exchange)
}

// Full Chain Snapshot Trade
func QuoteFullChainSnapshotTrade(exchange string) string {
	return fmt.Sprintf("quote:fullchain:snapshot:%s:trade", exchange)
}

// Full Chain BBO (Map instId -> BBO JSON)
func QuoteFullChainBBO(exchange string) string {
	return fmt.Sprintf("quote:fullchain:bbo:%s", exchange)
}

// Full Chain Snapshot BBO
func QuoteFullChainSnapshotBBO(exchange string) string {
	return fmt.Sprintf("quote:fullchain:snapshot:%s:bbo", exchange)
}

// Greeks for a specific exchange + option contract
func QuoteGreeks(exchange, symbol string) string {
	return fmt.Sprintf("quote:greeks:%s:%s", exchange, symbol)
}

// The unique market data view read by the strategy system
func QuoteView(symbol string) string {
	return fmt.Sprintf("quote:view:%s", symbol)
}

// Market data change notification channel
func QuoteTickChannel(symbol string) string {
	return fmt.Sprintf("ch:quote:tick:%s", symbol)
}

// Internal pubsub channel for raw ticker updates from fetcher -> processor
func InternalRawTickerChannel(exchange string) string {
	return fmt.Sprintf("ch:quote:raw:%s", exchange)
}

// Risk (Greeks / IV / Mark ONLY)
func InternalRawTickerChannelRisk(exchange string) string {
	return fmt.Sprintf("ch:quote:raw:%s:risk", exchange)
}

// Trade (Bid / Ask / Last / Volume / OI ONLY)
func InternalRawTickerChannelTrade(exchange string) string {
	return fmt.Sprintf("ch:quote:raw:%s:trade", exchange)
}

// BBO (Bid / Ask Only)
func InternalRawTickerChannelBBO(exchange string) string {
	return fmt.Sprintf("ch:quote:raw:%s:bbo", exchange)
}

// Internal pubsub channel for raw orderbook signal from fetcher -> processor
func InternalRawOrderbookChannel(exchange string) string {
	return fmt.Sprintf("ch:quote:raw_orderbook:%s", exchange)
}

// Control channel for Aggregator -> Fetcher commands (e.g. resubscribe)
func OrderbookControlChannel(exchange string) string {
	return fmt.Sprintf("orderbook:control:%s", exchange)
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
	return fmt.Sprintf("quote:chain:call:%s:%s:%s", exchange, underlying, expiry)
}

// ZSET: Put chain sorted by strike
func QuoteChainPut(exchange, underlying, expiry string) string {
	return fmt.Sprintf("quote:chain:put:%s:%s:%s", exchange, underlying, expiry)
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
