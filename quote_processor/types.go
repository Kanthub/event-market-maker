package quote_processor

import (
	"encoding/json"
)

// Internal Unified Quote Structure
type QuoteData struct {
	Symbol     string  `json:"symbol"`
	Exchange   string  `json:"exchange"`
	Underlying string  `json:"underlying"`
	Expiry     string  `json:"expiry"`
	Strike     float64 `json:"strike"`
	Type       string  `json:"type"` // call / put

	Bid  float64 `json:"bid"`
	Ask  float64 `json:"ask"`
	Mid  float64 `json:"mid"`
	Last float64 `json:"last"`
	Mark float64 `json:"mark"`

	IV    float64 `json:"iv"`
	Delta float64 `json:"delta"`
	Gamma float64 `json:"gamma"`
	Vega  float64 `json:"vega"`
	Theta float64 `json:"theta"`

	OI     float64 `json:"oi"`
	Volume float64 `json:"volume"`

	Ts       int64  `json:"ts"`        // Exchange Timestamp
	DataType string `json:"data_type"` // risk | trade | orderbook
}

// Data received from Fetcher via PubSub
type RawQuoteData struct {
	Exchange     string          `json:"exchange"`
	DataType     string          `json:"data_type"`
	Data         json.RawMessage `json:"data"`
	ExchangeTsMs int64           `json:"exchange_ts_ms"`
}

type ParsedSymbol struct {
	Underlying string
	Expiry     string
	Strike     float64
	Type       string
}
