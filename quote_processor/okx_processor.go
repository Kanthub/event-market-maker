package quote_processor

import (
	"encoding/json"
)

type OkxProcessor struct{}

func (p *OkxProcessor) Parse(raw json.RawMessage, ts int64, dataType string) ([]*QuoteData, error) {
	// OKX Raw Data Structure: { "data": [ ... ] }
	// But `RawQuoteData.Data` is just the inner part usually?
	// Look at Fetcher: The fetcher wraps `wsMsg` into `RawQuoteData.Data`.
	// Wait, Fetcher code says `rawTicker` map is inside.
	// Let's assume `raw` is the object containing "data":[] or just the list?
	// In the old `processor.go`, it did:
	/*
		var wsMsg map[string]interface{}
		json.Unmarshal(rawData.Data, &wsMsg)
		dataList := wsMsg["data"]
	*/

	var wsMsg map[string]interface{}
	if err := json.Unmarshal(raw, &wsMsg); err != nil {
		return nil, err
	}

	// Handle both List (WS/Legacy) and Map (BBO Snapshot)
	var list []interface{}

	if dataMap, ok := wsMsg["data"].(map[string]interface{}); ok {
		// New BBO Map format: Convert values to list
		list = make([]interface{}, 0, len(dataMap))
		for _, v := range dataMap {
			list = append(list, v)
		}
	} else if dataList, ok := wsMsg["data"].([]interface{}); ok {
		// Legacy WS List format
		list = dataList
	} else {
		return nil, nil
	}

	quotes := make([]*QuoteData, 0, len(list))

	for _, itemObj := range list {
		item, ok := itemObj.(map[string]interface{})
		if !ok {
			continue
		}

		// Symbol Parsing
		instId, _ := item["instId"].(string)
		if instId == "" {
			continue
		}
		symbol := instId // Use instId as symbol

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

		// Start of Semantic Separation
		switch dataType {
		case "risk":
			// Risk Snapshot: ONLY Greeks, IV, Mark, OI
			delta, _ = parseFloat(item["delta"])
			gamma, _ = parseFloat(item["gamma"])
			vega, _ = parseFloat(item["vega"])
			theta, _ = parseFloat(item["theta"])
			iv, _ = parseFloat(item["markVol"])
			mark, _ = parseFloat(item["markPx"])
			oi = getFromMap(item, "oi", "openInterest")
			// Mid is NOT calculated here

		case "trade":
			// Trade Data: Last, Volume ONLY.
			// Forbidden: Bid, Ask, OI, Greeks.
			last = getFromMap(item, "lastPx", "last", "px")
			vol = getFromMap(item, "vol24h", "vol", "volCcy24h", "volCcy")
			// No Mid calculation either (Mid depends on BBO)

		case "bbo":
			// BBO Data: Bid, Ask.
			// Sourced from Orderbook.
			bid = getFromMap(item, "bidPx", "bid")
			ask = getFromMap(item, "askPx", "ask")

			// Mid Logic (Strict BBO Only)
			if bid > 0 && ask > 0 {
				mid = (bid + ask) / 2
			} else if bid > 0 {
				mid = bid
			} else if ask > 0 {
				mid = ask
			}
			// No fallback to Last.

		default:
			// Unknown data type, skip to prevent pollution
			// Log warning if needed, but for now just skip
			continue
		}

		quotes = append(quotes, &QuoteData{
			Symbol:     symbol,
			Exchange:   "okx",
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
