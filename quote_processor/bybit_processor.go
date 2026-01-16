package quote_processor

import (
	"encoding/json"
)

type BybitProcessor struct{}

func (p *BybitProcessor) Parse(raw json.RawMessage, ts int64, dataType string) ([]*QuoteData, error) {
	// Bybit Fetcher sends a Map: symbol -> tickerData
	// `var tickers map[string]interface{}`

	var tickers map[string]interface{}
	if err := json.Unmarshal(raw, &tickers); err != nil {
		return nil, err
	}

	quotes := make([]*QuoteData, 0, len(tickers))

	for symbol, rawTicker := range tickers {
		item, ok := rawTicker.(map[string]interface{})
		if !ok {
			continue
		}

		parsed := parseSymbol(symbol)
		if parsed == nil {
			continue
		}

		// Fields
		var bid, ask, last, vol, oi float64
		var delta, gamma, vega, theta, iv, mark float64
		var mid float64

		// Helper for multi-key fallback
		getFromMap := func(m map[string]interface{}, keys ...string) float64 {
			for _, k := range keys {
				if v, ok := m[k]; ok {
					if f, valid := parseFloat(v); valid {
						return f
					}
				}
			}
			return 0
		}

		switch dataType {
		case "trade":
			// Trade Data: Last, Volume, OI
			// Forbidden: Bid, Ask, Greeks, IV, Mark
			last = getFromMap(item, "lastPrice")
			vol = getFromMap(item, "turnover24h", "volume24h")
			oi = getFromMap(item, "openInterest")
			// NO MID

		case "bbo":
			// BBO Data: Bid, Ask
			bid = getFromMap(item, "bid", "bidPx") // "bid" from new BBO fetcher, "bidPx" legacy
			ask = getFromMap(item, "ask", "askPx")

			// Mid Logic (Strict BBO Only)
			if bid > 0 && ask > 0 {
				mid = (bid + ask) / 2
			} else if bid > 0 {
				mid = bid
			} else if ask > 0 {
				mid = ask
			}

		case "risk":
			// Risk Data: Greeks, IV, Mark
			// Forbidden: Price, Vol, OI
			delta = getFloat(item, "delta")
			gamma = getFloat(item, "gamma")
			vega = getFloat(item, "vega")
			theta = getFloat(item, "theta")
			iv = getFloat(item, "markPriceIv")
			mark, _ = parseFloat(item["markPrice"])
			// OI strictly forbidden in Risk?
			// User said Risk -> Greeks. Trade -> OI. (For Bybit).
			// OKX is different (Risk -> OI).
			// Bybit API provides OI in Tickers (Trade). So OK.

		default:
			continue
		}
		quotes = append(quotes, &QuoteData{
			Symbol:     symbol,
			Exchange:   "bybit",
			Underlying: parsed.Underlying,
			Expiry:     parsed.Expiry,
			Strike:     parsed.Strike,
			Type:       parsed.Type,
			Bid:        bid,
			Ask:        ask,
			Mid:        mid,
			Last:       last,
			Mark:       mark,
			IV:         iv,
			Delta:      delta,
			Gamma:      gamma,
			Vega:       vega,
			Theta:      theta,
			OI:         oi,
			Volume:     vol,
			Ts:         ts,
			DataType:   dataType,
		})
	}
	return quotes, nil
}
