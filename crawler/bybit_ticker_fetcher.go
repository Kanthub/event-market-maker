package crawler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/dapplink-labs/event-market-maker/common/rediskeys"
	"github.com/dapplink-labs/event-market-maker/redis"
	"github.com/gorilla/websocket"
)

// BybitTickerFetcher handles Bybit Option Ticker AND Orderbook streams.
// Merges data locally to ensure complete Trade Snapshot (Price + Vol/OI).
type BybitTickerFetcher struct {
	redisClient  *redis.Client
	conn         *websocket.Conn
	mu           sync.Mutex
	pubMu        sync.Mutex // Protects shouldPub
	running      bool
	msgChan      chan []byte
	wg           sync.WaitGroup
	shardID      int
	subscription []string // Symbols for this shard

	// localState stores the merged trade data for each instrument.
	localState map[string]map[string]interface{}
}

func NewBybitTickerFetcher(redisClient *redis.Client, shardID int) *BybitTickerFetcher {
	return &BybitTickerFetcher{
		redisClient: redisClient,
		msgChan:     make(chan []byte, 1000),
		shardID:     shardID,
		localState:  make(map[string]map[string]interface{}),
	}
}

func (b *BybitTickerFetcher) Start(ctx context.Context, symbols []string) {
	b.subscription = symbols
	b.running = true
	b.wg.Add(1)
	go b.worker(ctx)
	go b.runLoop(ctx)
}

func (b *BybitTickerFetcher) Stop() {
	b.running = false
	b.mu.Lock()
	if b.conn != nil {
		b.conn.Close()
	}
	b.mu.Unlock()
	close(b.msgChan)
	b.wg.Wait()
}

func (b *BybitTickerFetcher) runLoop(ctx context.Context) {
	for b.running {
		select {
		case <-ctx.Done():
			return
		default:
			if err := b.connectAndListen(ctx); err != nil {
				time.Sleep(2 * time.Second)
			}
		}
	}
}

func (b *BybitTickerFetcher) connectAndListen(ctx context.Context) error {
	dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	conn, _, err := dialer.Dial("wss://stream.bybit.com/v5/public/option", nil)
	if err != nil {
		return err
	}

	b.mu.Lock()
	b.conn = conn
	b.mu.Unlock()
	defer conn.Close()

	// Batch Subscribe
	// We need to subscribe to Tickers AND Orderbook
	// topic: tickers.{symbol}, orderbook.1.{symbol}

	// Bybit limit is high, but let's be safe.
	batchSize := 20
	for i := 0; i < len(b.subscription); i += batchSize {
		end := i + batchSize
		if end > len(b.subscription) {
			end = len(b.subscription)
		}
		var args []string
		for _, s := range b.subscription[i:end] {
			args = append(args, "tickers."+s)
			args = append(args, "orderbook.1."+s)
		}

		req := map[string]interface{}{
			"op":   "subscribe",
			"args": args,
		}
		if err := conn.WriteJSON(req); err != nil {
			return err
		}
		time.Sleep(50 * time.Millisecond)
	}

	fmt.Printf("[Fetcher] [Bybit-Trade-%d] Subscribed to %d symbols (Tickers + BBO)\n", b.shardID, len(b.subscription))

	// Heartbeat
	pingCtx, pingCancel := context.WithCancel(ctx)
	defer pingCancel()
	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-pingCtx.Done():
				return
			case <-ticker.C:
				b.mu.Lock()
				if b.conn != nil {
					_ = b.conn.WriteJSON(map[string]string{"op": "ping"})
				}
				b.mu.Unlock()
			}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			_, message, err := conn.ReadMessage()
			if err != nil {
				return err
			}
			select {
			case b.msgChan <- message:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func (b *BybitTickerFetcher) worker(ctx context.Context) {
	defer b.wg.Done()

	// 800ms Snapshot Flush
	pubTicker := time.NewTicker(800 * time.Millisecond)
	defer pubTicker.Stop()

	dirty := false

	for {
		select {
		case <-ctx.Done():
			return

		case msg, ok := <-b.msgChan:
			if !ok {
				return
			}
			updated := b.processMessage(ctx, msg)
			if updated {
				dirty = true
			}

		case <-pubTicker.C:
			if dirty {
				b.flushSnapshot(ctx)
				dirty = false
			}
		}
	}
}

func (b *BybitTickerFetcher) processMessage(ctx context.Context, message []byte) bool {
	var raw map[string]interface{}
	if err := json.Unmarshal(message, &raw); err != nil {
		return false
	}
	if _, ok := raw["success"]; ok {
		return false
	}
	if op, ok := raw["op"]; ok && op == "pong" {
		return false
	}

	topic, _ := raw["topic"].(string)

	// Handle Tickers OR Orderbook
	isTicker := strings.HasPrefix(topic, "tickers.")
	isBook := strings.HasPrefix(topic, "orderbook.")

	if !isTicker && !isBook {
		return false
	}

	data, ok := raw["data"].(map[string]interface{})
	if !ok {
		return false
	}

	var symbol string
	if isTicker {
		symbol = strings.TrimPrefix(topic, "tickers.")
	} else {
		symbol = strings.TrimPrefix(topic, "orderbook.1.") // Assuming orderbook.1
	}

	// Also ensure symbol in data matches or inject it
	if _, has := data["symbol"]; !has {
		data["symbol"] = symbol
	}

	pipeline := b.redisClient.Pipeline()

	// 1. RISK PATH (Tickers Only)
	// Risk data (greeks/mark) only comes from tickers.
	// We handle it mainly when it is a ticker.
	// Risk Hash key logic remains same.
	if isTicker {
		riskFields := make(map[string]interface{})
		// Risk Fields: markPrice, markIv, delta, gamma, vega, theta
		if v, exists := data["markPrice"]; exists {
			riskFields["markPrice"] = v
		}
		if v, exists := data["markPriceIv"]; exists {
			riskFields["markPriceIv"] = v
		}
		if v, exists := data["delta"]; exists {
			riskFields["delta"] = v
		}
		if v, exists := data["gamma"]; exists {
			riskFields["gamma"] = v
		}
		if v, exists := data["vega"]; exists {
			riskFields["vega"] = v
		}
		if v, exists := data["theta"]; exists {
			riskFields["theta"] = v
		}
		riskFields["symbol"] = symbol

		if len(riskFields) > 1 {
			valBytes, _ := json.Marshal(riskFields)
			hashKeyRisk := rediskeys.QuoteFullChainRisk("bybit")
			pipeline.HSet(ctx, hashKeyRisk, symbol, valBytes)
		}
	}

	// 2. TRADE PATH (Tickers + Orderbook)
	// We merge data locally into `b.localState`.

	// Get or Init Local State
	currentTrade, exists := b.localState[symbol]
	if !exists {
		currentTrade = make(map[string]interface{})
		currentTrade["symbol"] = symbol
	}

	// Update Fields based on Source
	if isTicker {
		// Tickers: lastPrice, volume24h, turnover24h, openInterest
		// (Also has bid1Price/ask1Price but we prefer Orderbook if available?
		// User says: "Bybit options Trade price MUST come from orderbook, NOT ticker".
		// So we IGNORE bid1Price from ticker if we are doing Orderbook.
		// BUT if we haven't seen Orderbook yet? Ticker is better than nothing?
		// No, User says "Strictly prohibited".
		// "Bybit Trade price must come from orderbook".
		// So we ignore ticker BBO.

		if v, exists := data["lastPrice"]; exists {
			currentTrade["lastPrice"] = v
		}
		if v, exists := data["volume24h"]; exists {
			currentTrade["volume24h"] = v
		}
		if v, exists := data["turnover24h"]; exists {
			currentTrade["turnover24h"] = v
		}
		if v, exists := data["openInterest"]; exists {
			currentTrade["openInterest"] = v
		}
	} else if isBook {
		// Orderbook: "b": [[price, size]], "a": [[price, size]]
		// Reset/Overwrite BBO
		var bidPx, askPx string
		if bids, ok := data["b"].([]interface{}); ok && len(bids) > 0 {
			if b0, ok := bids[0].([]interface{}); ok && len(b0) > 0 {
				if p, ok := b0[0].(string); ok {
					bidPx = p
				}
			}
		}
		if asks, ok := data["a"].([]interface{}); ok && len(asks) > 0 {
			if a0, ok := asks[0].([]interface{}); ok && len(a0) > 0 {
				if p, ok := a0[0].(string); ok {
					askPx = p
				}
			}
		}
		// Write to state (even if empty string -> means cleared)
		currentTrade["bidPx"] = bidPx
		currentTrade["askPx"] = askPx
	}

	// Save back to local state
	b.localState[symbol] = currentTrade

	// Write Merged State to Redis
	valBytes, _ := json.Marshal(currentTrade)
	hashKeyTrade := rediskeys.QuoteFullChainTrade("bybit")
	pipeline.HSet(ctx, hashKeyTrade, symbol, valBytes)

	if _, err := pipeline.Exec(ctx); err == nil {
		return true
	}
	return false
}

func (b *BybitTickerFetcher) flushSnapshot(ctx context.Context) {
	// Helper to fetch and construct snapshot JSON
	fetchAndBuild := func(hashKey string) ([]byte, bool) {
		allData, err := b.redisClient.HGetAll(ctx, hashKey)
		if err != nil || len(allData) == 0 {
			return nil, false
		}
		var sb strings.Builder
		sb.WriteString("{")
		first := true
		for sym, jsonStr := range allData {
			if !first {
				sb.WriteString(",")
			}
			first = false
			sb.WriteString(fmt.Sprintf("%q:", sym))
			sb.WriteString(jsonStr)
		}
		sb.WriteString("}")
		return []byte(sb.String()), true
	}

	// 1. Flush Risk
	if snapJSON, ok := fetchAndBuild(rediskeys.QuoteFullChainRisk("bybit")); ok {
		finalPayload := map[string]interface{}{
			"exchange":       "bybit",
			"data_type":      "risk",
			"exchange_ts_ms": time.Now().UnixMilli(),
			"data":           json.RawMessage(snapJSON),
		}
		finalBytes, _ := json.Marshal(finalPayload)
		// Publish KEY as payload
		// SNAPSHOT KEY: quote:fullchain:snapshot:bybit:risk:{shardID}
		snapKey := fmt.Sprintf("%s:%d", rediskeys.QuoteFullChainSnapshotRisk("bybit"), b.shardID)

		pipeline := b.redisClient.Pipeline()
		pipeline.Set(ctx, snapKey, finalBytes, 0)
		pipeline.Publish(ctx, rediskeys.InternalRawTickerChannelRisk("bybit"), snapKey)
		pipeline.Exec(ctx)
	}

	// 2. Flush Trade
	if snapJSON, ok := fetchAndBuild(rediskeys.QuoteFullChainTrade("bybit")); ok {
		finalPayload := map[string]interface{}{
			"exchange":       "bybit",
			"data_type":      "trade",
			"exchange_ts_ms": time.Now().UnixMilli(),
			"data":           json.RawMessage(snapJSON),
		}
		finalBytes, _ := json.Marshal(finalPayload)
		// SNAPSHOT KEY: quote:fullchain:snapshot:bybit:trade:{shardID}
		snapKey := fmt.Sprintf("%s:%d", rediskeys.QuoteFullChainSnapshotTrade("bybit"), b.shardID)

		pipeline := b.redisClient.Pipeline()
		pipeline.Set(ctx, snapKey, finalBytes, 0)
		// Publish KEY as payload
		pipeline.Publish(ctx, rediskeys.InternalRawTickerChannelTrade("bybit"), snapKey)
		pipeline.Exec(ctx)
	}
}
