package quote

type PriceLevel struct {
	Px float64 `json:"px"`
	Sz float64 `json:"sz"`
}

type Greeks struct {
	Delta float64 `json:"delta"`
	Gamma float64 `json:"gamma"`
	Vega  float64 `json:"vega"`
	Theta float64 `json:"theta"`
	Rho   float64 `json:"rho"`
	IV    float64 `json:"iv"`
}

type ViewQuote struct {
	Meta   Meta   `json:"meta"`
	Health Health `json:"health"`

	Symbol string `json:"symbol"`

	ExchangeTsMs int64 `json:"exchange_ts_ms"`
	RecvTsMs     int64 `json:"recv_ts_ms"`

	BestBid PriceLevel `json:"best_bid"`
	BestAsk PriceLevel `json:"best_ask"`

	Mid       float64 `json:"mid"`
	SpreadAbs float64 `json:"spread_abs"`
	DepthN    int     `json:"depth_n"`

	Bids []PriceLevel `json:"bids"`
	Asks []PriceLevel `json:"asks"`

	ExchangeGreeks *Greeks `json:"exchange_greeks,omitempty"`
}
