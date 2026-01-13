package quote

type Health struct {
	PriceAgeMs  int64  `json:"price_age_ms"`
	GreeksAgeMs int64  `json:"greeks_age_ms"`
	Stale       bool   `json:"stale"`
	Reason      string `json:"reason"`
}
