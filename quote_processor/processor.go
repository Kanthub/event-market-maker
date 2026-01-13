package quote_processor

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dapplink-labs/event-market-maker/common/rediskeys"
	"github.com/dapplink-labs/event-market-maker/redis"
	goredis "github.com/redis/go-redis/v9"
)

type QuoteProcessor struct {
	redisClient *redis.Client
	running     bool
	mu          sync.Mutex
	wg          sync.WaitGroup
	cancel      context.CancelFunc
}

func NewQuoteProcessor(redisClient *redis.Client) *QuoteProcessor {
	return &QuoteProcessor{
		redisClient: redisClient,
	}
}

func (p *QuoteProcessor) Start(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.running {
		return fmt.Errorf("quote processor is already running")
	}

	ctx, cancel := context.WithCancel(ctx)
	p.cancel = cancel
	p.running = true

	fmt.Println("[QuoteProcessor] Started")

	p.wg.Add(1)
	go p.runEventLoop(ctx)

	return nil
}

func (p *QuoteProcessor) Stop(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.running {
		return nil
	}

	p.cancel()

	done := make(chan struct{})
	go func() {
		p.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		fmt.Println("[QuoteProcessor] Stopped gracefully")
	case <-ctx.Done():
		return ctx.Err()
	}

	p.running = false
	return nil
}

func (p *QuoteProcessor) Stopped() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return !p.running
}

func (p *QuoteProcessor) runEventLoop(ctx context.Context) {
	defer p.wg.Done()

	channels := []string{
		rediskeys.InternalRawTickerChannel("okx"),
		rediskeys.InternalRawTickerChannel("bybit"),
	}

	pubsub := p.redisClient.Subscribe(ctx, channels...)
	defer pubsub.Close()

	ch := pubsub.Channel()

	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-ch:
			if msg == nil {
				continue
			}
			// Determine exchange from channel
			// ch:quote:raw:okx -> okx
			var exchange string
			if strings.Contains(msg.Channel, "okx") {
				exchange = "okx"
			} else if strings.Contains(msg.Channel, "bybit") {
				exchange = "bybit"
			}

			if strings.Contains(msg.Channel, "okx") {
				exchange = "okx"
			} else if strings.Contains(msg.Channel, "bybit") {
				exchange = "bybit"
			}

			fmt.Printf("[Processor] Signal received: %s from channel: %s\n", msg.Payload, msg.Channel)

			p.processMessage(ctx, exchange, msg.Payload)
		}
	}
}

func (p *QuoteProcessor) processMessage(ctx context.Context, exchange, payloadStr string) {
	fmt.Printf("[Processor] Received signal from %s\n", exchange)

	var payloadBytes []byte

	// 1. Handle Lightweight Signal "u"
	if payloadStr == "u" {
		// Fetch full data from Redis Snapshot
		key := rediskeys.QuoteFullChainTicker(exchange)
		val, err := p.redisClient.Get(ctx, key)
		if err != nil {
			// fmt.Printf("[Processor] Failed to fetch snapshot for %s: %v\n", exchange, err)
			return
		}
		if val == "" {
			return
		}
		payloadBytes = []byte(val)
	} else {
		// Full payload provided directly
		payloadBytes = []byte(payloadStr)
	}

	// 2. Unmarshal RawQuoteData
	var rawData RawQuoteData
	if err := json.Unmarshal(payloadBytes, &rawData); err != nil {
		fmt.Printf("[Processor] Unmarshal payload error: %v\n", err)
		return
	}

	// 3. Process Data
	switch exchange {
	case "bybit":
		// Native Bybit Fetcher now sends a snapshot map[string]interface{}
		// OR list of tickers if we didn't cache?
		// Fetcher implementation says: `b.tickerCache[symbol] = data` (Object)
		// and Marshals the Map.
		// So Data is `map[string]interface{}` (Symbol -> TickerData)

		var tickers map[string]interface{}
		// Use interface{} because Bybit raw data structure is flexible
		if err := json.Unmarshal(rawData.Data, &tickers); err != nil {
			fmt.Printf("[Processor] Unmarshal Bybit tickers error: %v\n", err)
			return
		}
		p.processBybitData(ctx, tickers, rawData.ExchangeTsMs)

	case "okx":
		var wsMsg map[string]interface{}
		if err := json.Unmarshal(rawData.Data, &wsMsg); err != nil {
			return
		}
		dataList, ok := wsMsg["data"].([]interface{})
		if !ok {
			return
		}
		p.processOkxData(ctx, dataList, rawData.ExchangeTsMs)
	}
}

func (p *QuoteProcessor) processBybitData(ctx context.Context, tickers map[string]interface{}, ts int64) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("[Processor] [Bybit] Recovered from panic: %v\n", r)
		}
	}()

	pipeline := p.redisClient.Pipeline()
	cnt := 0

	for symbol, rawTicker := range tickers {
		// rawTicker is the data object from Bybit
		// Needs parsing fields like "bid1Price", "ask1Price" etc.
		// Bybit V5 Ticker Data
		item, ok := rawTicker.(map[string]interface{})
		if !ok {
			continue
		}

		parsed := parseSymbol(symbol)
		if parsed == nil {
			continue
		}

		bid, _ := parseFloat(item["bid1Price"])
		ask, _ := parseFloat(item["ask1Price"])
		last, _ := parseFloat(item["lastPrice"])

		// Greeks in V5 are often directly in root or different?
		// V5 Option Ticker: delta, gamma, vega, theta, turnover24h, openInterest, markPrice, indexPrice
		delta, _ := parseFloat(item["delta"])
		gamma, _ := parseFloat(item["gamma"])
		vega, _ := parseFloat(item["vega"])
		theta, _ := parseFloat(item["theta"])

		iv, _ := parseFloat(item["markIv"])
		oi, _ := parseFloat(item["openInterest"])
		vol, _ := parseFloat(item["turnover24h"]) // or volume24h

		mid := (bid + ask) / 2

		// 1. Hash
		contractKey := rediskeys.QuoteContract("bybit", symbol)
		values := map[string]interface{}{
			"bid": bid, "ask": ask, "last": last, "mid": mid,
			"iv": iv, "delta": delta, "gamma": gamma, "vega": vega, "theta": theta,
			"oi": oi, "volume": vol,
			"ts": ts,
		}
		pipeline.HSet(ctx, contractKey, values)

		// 2. Chain ZSET
		keyChain := rediskeys.QuoteChainCall("bybit", parsed.Underlying, parsed.Expiry)
		if parsed.Type == "put" {
			keyChain = rediskeys.QuoteChainPut("bybit", parsed.Underlying, parsed.Expiry)
		}
		pipeline.ZAdd(ctx, keyChain, goredis.Z{Score: parsed.Strike, Member: symbol})

		// 3. Top Lists
		pipeline.ZAdd(ctx, rediskeys.QuoteOITop("bybit", parsed.Underlying), goredis.Z{Score: oi, Member: symbol})
		pipeline.ZAdd(ctx, rediskeys.QuoteVolumeTop("bybit", parsed.Underlying), goredis.Z{Score: vol, Member: symbol})

		// 4. View
		viewData, _ := json.Marshal(values)
		pipeline.Set(ctx, rediskeys.QuoteView(symbol), viewData, 10*time.Second)

		// 5. Notify
		pipeline.Publish(ctx, rediskeys.QuoteTickChannel(symbol), ts)

		cnt++
	}

	if cnt > 0 {
		_, err := pipeline.Exec(ctx)
		if err != nil {
			fmt.Printf("[Processor] [Bybit] Pipeline Exec error: %v\n", err)
		} else {
			latency := time.Now().UnixMilli() - ts
			fmt.Printf("[Processor] [Bybit] Processed %d symbols. Avg Latency: %d ms\n", cnt, latency)
		}
	}
}

func (p *QuoteProcessor) processOkxData(ctx context.Context, dataList []interface{}, ts int64) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("[Processor] [OKX] Recovered from panic: %v\n", r)
		}
	}()

	pipeline := p.redisClient.Pipeline()
	cnt := 0

	for _, itemObj := range dataList {
		item, ok := itemObj.(map[string]interface{})
		if !ok {
			continue
		}

		symbol, _ := item["instId"].(string)
		if symbol == "" {
			continue
		}

		parsed := parseSymbol(symbol)
		if parsed == nil {
			continue
		}

		// OKX Field Mapping
		// IV: markVol
		// Prices: bidPx, askPx
		// Last: lastPx -> markPx
		// Greeks: delta, gamma, vega, theta

		bid, _ := parseFloat(item["bidPx"])
		ask, _ := parseFloat(item["askPx"])

		last, ok := parseFloat(item["lastPx"])
		if !ok || last == 0 {
			last, _ = parseFloat(item["markPx"])
		}

		vol, _ := parseFloat(item["vol24h"])
		oi, _ := parseFloat(item["oi"])

		delta, _ := parseFloat(item["delta"])
		gamma, _ := parseFloat(item["gamma"])
		vega, _ := parseFloat(item["vega"])
		theta, _ := parseFloat(item["theta"])

		iv, _ := parseFloat(item["markVol"])

		mid := (bid + ask) / 2

		// 1. Hash: QuoteContract
		contractKey := rediskeys.QuoteContract("okx", symbol)
		values := map[string]interface{}{
			"bid": bid, "ask": ask, "last": last, "mid": mid,
			"iv": iv, "delta": delta, "gamma": gamma, "vega": vega, "theta": theta,
			"oi": oi, "volume": vol,
			"ts": ts,
		}
		pipeline.HSet(ctx, contractKey, values)

		// 2. ZSET: Chain
		keyChain := rediskeys.QuoteChainCall("okx", parsed.Underlying, parsed.Expiry)
		if parsed.Type == "put" {
			keyChain = rediskeys.QuoteChainPut("okx", parsed.Underlying, parsed.Expiry)
		}
		pipeline.ZAdd(ctx, keyChain, goredis.Z{Score: parsed.Strike, Member: symbol})

		// 3. ZSET: Rankings
		pipeline.ZAdd(ctx, rediskeys.QuoteOITop("okx", parsed.Underlying), goredis.Z{Score: oi, Member: symbol})
		pipeline.ZAdd(ctx, rediskeys.QuoteVolumeTop("okx", parsed.Underlying), goredis.Z{Score: vol, Member: symbol})

		// 4. QuoteView (10s Expiry)
		viewData, _ := json.Marshal(values)
		pipeline.Set(ctx, rediskeys.QuoteView(symbol), viewData, 10*time.Second)

		// 5. Notify Tick
		pipeline.Publish(ctx, rediskeys.QuoteTickChannel(symbol), ts)

		cnt++
	}

	if cnt > 0 {
		_, err := pipeline.Exec(ctx)
		if err != nil {
			fmt.Printf("[Processor] [OKX] Pipeline Exec error: %v\n", err)
		} else {
			// Calculate Latency
			latency := time.Now().UnixMilli() - ts
			fmt.Printf("[Processor] [OKX] Processed %d updates. Avg Latency: %d ms\n", cnt, latency)
		}
	}
}

// Helpers

type ParsedSymbol struct {
	Underlying string
	Expiry     string
	Strike     float64
	Type       string
}

func parseSymbol(s string) *ParsedSymbol {
	parts := strings.Split(s, "-")

	var underlying, dateStr, strikeRaw, typeRaw string
	var expiryParsed time.Time
	var err error

	if len(parts) == 4 {
		// Bybit: BTC-27MAR26-100000-C
		// Date: 27MAR26 (02Jan06)
		underlying = parts[0]
		dateStr = parts[1]
		strikeRaw = parts[2]
		typeRaw = parts[3]

		// Handle generic Upper case Month by title casing it
		// 27MAR26 -> 27Mar26
		// We lower case everything first, then Title case.
		// "27mar26" -> "27Mar26" ?? Title works on words.
		// strings.Title is deprecated in new Go versions for cases.
		// But for simple ASCII date, it's fine or we construct manually.
		// Better: Manual Title Casing for Month (Indices might vary if Day has 1 digit?)
		// Bybit always uses DDMMMYY (e.g. 05JAN24) or DMMMYY? Official docs say DDMMMYY usually.
		// "27MAR26" length is 7.
		if len(dateStr) >= 5 {
			normalizedDate := strings.Title(strings.ToLower(dateStr))
			expiryParsed, err = time.Parse("02Jan06", normalizedDate)
		}
	} else if len(parts) >= 5 {
		// OKX: BTC-USD-260327-65000-C
		// Date: 260327 (060102 -> YYMMDD)
		underlying = parts[0]
		dateStr = parts[2]
		strikeRaw = parts[3]
		typeRaw = parts[4]

		// Parse in UTC directly to avoid local timezone offset issues
		expiryParsed, err = time.Parse("060102", dateStr)
	} else {
		return nil
	}

	if err != nil {
		return nil
	}

	strike, _ := strconv.ParseFloat(strikeRaw, 64)

	t := "call"
	if typeRaw == "P" {
		t = "put"
	}

	return &ParsedSymbol{
		Underlying: underlying,
		Expiry:     expiryParsed.Format("2006-01-02"),
		Strike:     strike,
		Type:       t,
	}
}

func parseFloat(v interface{}) (float64, bool) {
	if v == nil {
		return 0, false
	}
	switch i := v.(type) {
	case float64:
		return i, true
	case string:
		f, err := strconv.ParseFloat(i, 64)
		return f, err == nil
	}
	return 0, false
}

func getFloat(m map[string]interface{}, keys ...string) (float64, bool) {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			return parseFloat(v)
		}
	}
	return 0, false
}

type RawQuoteData struct {
	Exchange     string          `json:"exchange"`
	Data         json.RawMessage `json:"data"`
	ExchangeTsMs int64           `json:"exchange_ts_ms"`
}
