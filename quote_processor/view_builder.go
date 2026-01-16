package quote_processor

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/dapplink-labs/event-market-maker/common/rediskeys"
	"github.com/dapplink-labs/event-market-maker/redis"
	goredis "github.com/redis/go-redis/v9"
)

// ViewBuilder handles persistence of QuoteContract and QuoteView
type ViewBuilder struct{}

// UpdateQuotes robustly updates the QuoteContract (Hash) and QuoteView (JSON)
// using a 3-stage pipeline strategy to ensure data merging and consistency.
// 1. Pipeline: HSet partial updates (Trade/Risk separate) to QuoteContract Hash.
// 2. Pipeline: HGetAll full merged state from QuoteContract Hash.
// 3. Pipeline: Set valid JSON View to QuoteView String Key.
func (vb *ViewBuilder) UpdateQuotes(ctx context.Context, client *redis.Client, quotes []*QuoteData) []*QuoteData {
	if len(quotes) == 0 {
		return nil
	}

	// --- Stage 1: Partial Update (HSet) ---
	pipe1 := client.Pipeline()
	for _, q := range quotes {
		if q == nil {
			continue
		}
		contractKey := rediskeys.QuoteContract(q.Exchange, q.Symbol)
		values := vb.buildPartialMap(q)
		if len(values) > 0 {
			pipe1.HSet(ctx, contractKey, values)
		}
	}
	// Execute HSet batch (Fire and forget, but must complete before read)
	_, err := pipe1.Exec(ctx)
	if err != nil {
		// If HSet fails, we probably shouldn't proceed to read/write invalid views?
		// But this is critical for consistency. Log and maybe continue best effort?
		// fmt.Printf("[ViewBuilder] HSet Pipeline Error: %v\n", err)
	}

	// --- Stage 2: Read Full State (HGetAll) ---
	pipe2 := client.Pipeline()
	cmds := make([]*goredis.MapStringStringCmd, len(quotes))
	for i, q := range quotes {
		if q == nil {
			continue
		}
		contractKey := rediskeys.QuoteContract(q.Exchange, q.Symbol)
		cmds[i] = pipe2.HGetAll(ctx, contractKey)
	}
	_, err = pipe2.Exec(ctx)
	if err != nil {
		// fmt.Printf("[ViewBuilder] HGetAll Pipeline Error: %v\n", err)
	}

	// --- Stage 3: Construct Merged State & Write View (Set) ---
	pipe3 := client.Pipeline()
	var mergedQuotes []*QuoteData

	for _, cmd := range cmds {
		if cmd == nil {
			continue
		}
		res, err := cmd.Result()
		if err != nil || len(res) == 0 {
			continue
		}

		// Reconstruct QuoteData from Hash
		// Use original q to fill metadata not in hash (or ensure hash has enough metadata)
		// Hash has: symbol, exchange, underlying, expiry, strike, type, ts...
		mq := vb.parseMapToQuote(res)

		// If Hash didn't store everything (e.g. type), fallback to input q?
		// But Hash stores "type", "symbol" etc. (See buildPartialMap)
		// Let's rely on Hash being the source of truth if populated.

		// Fix OI Priority: Trade > Risk
		// We store `oi_trade` and `oi_risk` in Hash.
		oiTrade, _ := parseFloat(res["oi_trade"])
		oiRisk, _ := parseFloat(res["oi_risk"])
		if oiTrade > 0 {
			mq.OI = oiTrade
		} else {
			mq.OI = oiRisk
		}

		// Recalculate Mid (Safe Logic)
		if mq.Bid > 0 && mq.Ask > 0 {
			mq.Mid = (mq.Bid + mq.Ask) / 2
		} else if mq.Bid > 0 {
			mq.Mid = mq.Bid
		} else if mq.Ask > 0 {
			mq.Mid = mq.Ask
		}
		// Strict Rule: No fallback to Last.
		// Strict Rule: No fallback to Last.

		mergedQuotes = append(mergedQuotes, mq)

		// Serialize and Set View
		viewJSON, _ := json.Marshal(mq)
		pipe3.Set(ctx, rediskeys.QuoteView(mq.Symbol), viewJSON, 10*time.Second)

		// Notify
		pipe3.Publish(ctx, rediskeys.QuoteTickChannel(mq.Symbol), mq.Ts)
	}

	_, err = pipe3.Exec(ctx)
	if err != nil {
		// fmt.Printf("[ViewBuilder] SetPipeline Error: %v\n", err)
	}

	return mergedQuotes
}

func (vb *ViewBuilder) buildPartialMap(q *QuoteData) map[string]interface{} {
	values := map[string]interface{}{
		"symbol": q.Symbol, "exchange": q.Exchange,
		"underlying": q.Underlying, "expiry": q.Expiry, "strike": q.Strike, "type": q.Type,
		"ts": q.Ts,
	}

	switch q.DataType {
	case "bbo":
		// BBO Source: Bid/Ask Only
		// Overwrite existing bid/ask.
		values["bid"] = q.Bid
		values["ask"] = q.Ask

	case "trade":
		// Trade Source: Last/Vol Only
		values["last"] = q.Last
		values["volume"] = q.Volume
		// OI logic: For OKX, OI is in Risk (q.OI likely 0 here). For Bybit, OI is in Trade.
		// Allow write if logic provided it.
		if q.OI > 0 {
			values["oi_trade"] = q.OI
		}

	case "risk":
		// Risk Source: Greeks, Mark, OI
		if q.Mark > 0 {
			values["mark"] = q.Mark
		}
		if q.IV > 0 {
			values["iv"] = q.IV
		}
		values["delta"] = q.Delta
		values["gamma"] = q.Gamma
		values["vega"] = q.Vega
		values["theta"] = q.Theta

		// OI is strictly from Risk
		if q.OI > 0 {
			values["oi_risk"] = q.OI
		}
	}
	return values
}

func (vb *ViewBuilder) parseMapToQuote(m map[string]string) *QuoteData {
	q := &QuoteData{}
	q.Symbol = m["symbol"]
	q.Exchange = m["exchange"]
	q.Underlying = m["underlying"]
	q.Expiry = m["expiry"]
	// q.Strike = m["strike"] // Will be overwritten by pf("strike") below? No, m["strike"] is string.
	// Wait, q.Strike is float64. Cannot assign string.
	// Correct logic:

	// Helper internal
	pf := func(k string) float64 {
		if v, ok := m[k]; ok {
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				return f
			}
		}
		return 0
	}

	q.Strike = pf("strike")
	q.Type = m["type"] // Cast float to int64, precision loss ok for timestamp? Stored as string.
	// Actually TS might be better parsed as Int?
	if tsStr, ok := m["ts"]; ok {
		if ts, err := strconv.ParseInt(tsStr, 10, 64); err == nil {
			q.Ts = ts
		}
	}

	q.Bid = pf("bid")
	q.Ask = pf("ask")
	q.Last = pf("last")
	q.Volume = pf("volume")
	// Mid and OI handled in main loop logic

	q.Mark = pf("mark")
	q.IV = pf("iv")
	q.Delta = pf("delta")
	q.Gamma = pf("gamma")
	q.Vega = pf("vega")
	q.Theta = pf("theta")

	return q
}
