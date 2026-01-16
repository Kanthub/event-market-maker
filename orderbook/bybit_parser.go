package orderbook

import (
	"encoding/json"
	"strconv"
)

// ParseBybit extracts data without state modification.
func ParseBybit(raw []byte) (*ParsedEvent, error) {
	var msg map[string]interface{}
	if err := json.Unmarshal(raw, &msg); err != nil {
		return nil, err
	}

	typeStr, _ := msg["type"].(string) // "snapshot" or "delta"
	tsMs, _ := msg["ts"].(float64)
	ts := int64(tsMs)

	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		return nil, nil
	}

	u, _ := data["u"].(float64)
	seq := int64(u)

	event := &ParsedEvent{
		Action: typeStr, // Reusing Action field: "snapshot" or "delta"
		Seq:    seq,
		Ts:     ts,
	}

	if typeStr == "snapshot" {
		event.Bids = parseBybitList(data["b"])
		event.Asks = parseBybitList(data["a"])
	} else if typeStr == "delta" {
		event.BidsDelta = parseBybitUpdate(data["b"])
		event.AsksDelta = parseBybitUpdate(data["a"])
	}

	return event, nil
}

// ValidateBybitSeq implements relaxed continuity check
func ValidateBybitSeq(event *ParsedEvent, localLastSeq int64, localReady bool) *ValidationResult {
	if event.Action == "delta" {
		if !localReady {
			// Received delta but we are not ready -> missed snapshot?
			return &ValidationResult{ShouldResubscribe: true, Reason: "delta_before_snapshot"}
		}

		// Relaxed Check: only reject stale/duplicate
		if event.Seq <= localLastSeq {

			return &ValidationResult{
				ShouldResubscribe: false,
				Reason:            "stale_seq", // Caller should check Reason == "stale_seq" to skip
			}
		}

		// Gap? We explicitly ALLOW gaps for Bybit (per requirements)
		// So if seq > localLastSeq, we accept.
	}
	return nil
}

func parseBybitList(raw interface{}) map[float64]float64 {
	res := make(map[float64]float64)
	list, ok := raw.([]interface{})
	if !ok {
		return res
	}
	for _, itemObj := range list {
		entry, ok := itemObj.([]interface{})
		if !ok || len(entry) < 2 {
			continue
		}
		pxStr, _ := entry[0].(string)
		szStr, _ := entry[1].(string)
		px, _ := strconv.ParseFloat(pxStr, 64)
		sz, _ := strconv.ParseFloat(szStr, 64)
		res[px] = sz
	}
	return res
}

func parseBybitUpdate(raw interface{}) [][2]float64 {
	var res [][2]float64
	list, ok := raw.([]interface{})
	if !ok {
		return res
	}
	for _, itemObj := range list {
		entry, ok := itemObj.([]interface{})
		if !ok || len(entry) < 2 {
			continue
		}
		pxStr, _ := entry[0].(string)
		szStr, _ := entry[1].(string)
		px, _ := strconv.ParseFloat(pxStr, 64)
		sz, _ := strconv.ParseFloat(szStr, 64)
		res = append(res, [2]float64{px, sz})
	}
	return res
}
