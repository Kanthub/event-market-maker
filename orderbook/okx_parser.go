package orderbook

import (
	"encoding/json"
	"strconv"
)

// ParsedEvent holds extracted data from the exchange message
type ParsedEvent struct {
	Action    string              // "snapshot", "update", "delta"
	Bids      map[float64]float64 // For Snapshot
	Asks      map[float64]float64 // For Snapshot
	BidsDelta [][2]float64        // For Update
	AsksDelta [][2]float64        // For Update
	Seq       int64
	PrevSeq   int64
	Ts        int64
}

type ValidationResult struct {
	ShouldResubscribe bool
	Reason            string
	PrevSeq           int64 // Expected/Message Prev
	MsgSeq            int64
}

// ParseOKX extracts data and validates protocol rules purely on message content + provided state (optional).
// It does NOT modify the orderbook.
func ParseOKX(raw []byte) (*ParsedEvent, error) {
	var msg map[string]interface{}
	if err := json.Unmarshal(raw, &msg); err != nil {
		return nil, err
	}

	action, _ := msg["action"].(string)
	if action == "" {
		return nil, nil // Unknown/Ping
	}

	dataList, ok := msg["data"].([]interface{})
	if !ok || len(dataList) == 0 {
		return nil, nil
	}

	// OKX books usually matches one instId per message
	data := dataList[0].(map[string]interface{})

	tsStr, _ := data["ts"].(string)
	ts, _ := strconv.ParseInt(tsStr, 10, 64)

	seqIdStr, _ := data["seqId"].(string)
	seqId, _ := strconv.ParseInt(seqIdStr, 10, 64)

	prevSeqIdStr, _ := data["prevSeqId"].(string)
	prevSeqId, _ := strconv.ParseInt(prevSeqIdStr, 10, 64)

	event := &ParsedEvent{
		Action:  action,
		Seq:     seqId,
		PrevSeq: prevSeqId,
		Ts:      ts,
	}

	if action == "snapshot" {
		event.Bids = parseRawList(data["bids"])
		event.Asks = parseRawList(data["asks"])
	} else if action == "update" {
		event.BidsDelta = parseRawUpdate(data["bids"])
		event.AsksDelta = parseRawUpdate(data["asks"])
	}

	return event, nil
}

// ValidateSeq checks continuity against the local book state
func ValidateOKXSeq(event *ParsedEvent, localLastSeq int64, localReady bool) *ValidationResult {
	if event.Action == "update" {
		if !localReady {
			return &ValidationResult{ShouldResubscribe: true, Reason: "update_before_snapshot"}
		}
		// OKX Rule: prevSeqId must match local LastSeq
		if event.PrevSeq != localLastSeq {
			return &ValidationResult{
				ShouldResubscribe: true,
				Reason:            "seq_mismatch",
				PrevSeq:           event.PrevSeq, // The msg says "I follow X", but we have Y
				MsgSeq:            event.Seq,
			}
		}
	}
	return nil
}

func parseRawList(raw interface{}) map[float64]float64 {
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

func parseRawUpdate(raw interface{}) [][2]float64 {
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
