package crawler

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/dapplink-labs/event-market-maker/common/rediskeys"
	"github.com/dapplink-labs/event-market-maker/redis"
	"github.com/gorilla/websocket"
)

// BybitOrderbookFetcher handles Bybit Orderbook (orderbook.50) stream.
// Maintains local orderbook state (snapshot + delta) and publishes Top-15 snapshots and BBO.
type BybitOrderbookFetcher struct {
	redisClient *redis.Client
	conn        *websocket.Conn
	mu          sync.Mutex
	running     bool
	msgChan     chan []byte
	wg          sync.WaitGroup
	// Sharding config
	shardID      int
	totalShards  int
	subscription []string // Assigned symbols

	// Local Orderbook State
	localBooks map[string]*Orderbook

	// Local BBO State (for snapshot flushing)
	localBBOs map[string]map[string]interface{}
}

type Orderbook struct {
	Bids map[string]string // px -> sz
	Asks map[string]string // px -> sz
}

func NewBybitOrderbookFetcher(redisClient *redis.Client, shardID, totalShards int) *BybitOrderbookFetcher {
	return &BybitOrderbookFetcher{
		redisClient: redisClient,
		msgChan:     make(chan []byte, 2000), // Larger buffer for delta flow
		shardID:     shardID,
		totalShards: totalShards,
		localBooks:  make(map[string]*Orderbook),
		localBBOs:   make(map[string]map[string]interface{}),
	}
}

func (o *BybitOrderbookFetcher) Start(ctx context.Context, symbols []string) {
	o.subscription = symbols
	o.running = true
	o.wg.Add(1)
	go o.worker(ctx)
	go o.runLoop(ctx)
}

func (o *BybitOrderbookFetcher) Stop() {
	o.running = false
	o.mu.Lock()
	if o.conn != nil {
		o.conn.Close()
	}
	o.mu.Unlock()
	close(o.msgChan)
	o.wg.Wait()
}

func (o *BybitOrderbookFetcher) runLoop(ctx context.Context) {
	for o.running {
		select {
		case <-ctx.Done():
			return
		default:
			if err := o.connectAndListen(ctx); err != nil {
				time.Sleep(2 * time.Second)
			}
		}
	}
}

func (o *BybitOrderbookFetcher) connectAndListen(ctx context.Context) error {
	dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	// Bybit V5 Option Public Stream
	conn, _, err := dialer.Dial("wss://stream.bybit.com/v5/public/option", nil)
	if err != nil {
		return err
	}

	o.mu.Lock()
	o.conn = conn
	o.mu.Unlock()
	defer conn.Close()

	if len(o.subscription) > 0 {
		var args []interface{} // Bybit args are list of strings
		for _, s := range o.subscription {
			args = append(args, "orderbook.25."+s)
		}

		// Batch subscriptions (Check Bybit limit, usually 10-20)
		chunkSize := 10
		for i := 0; i < len(args); i += chunkSize {
			end := i + chunkSize
			if end > len(args) {
				end = len(args)
			}
			subMsg := map[string]interface{}{
				"op":   "subscribe",
				"args": args[i:end],
			}
			if err := conn.WriteJSON(subMsg); err != nil {
				return err
			}
			time.Sleep(20 * time.Millisecond)
		}
		fmt.Printf("[Fetcher] [Bybit-Book-%d] Subscribed to %d instruments (orderbook.25)\n", o.shardID, len(o.subscription))
	}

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
				o.mu.Lock()
				if o.conn != nil {
					_ = o.conn.WriteMessage(websocket.TextMessage, []byte(`{"op":"ping"}`))
				}
				o.mu.Unlock()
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
			case o.msgChan <- message:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func (o *BybitOrderbookFetcher) worker(ctx context.Context) {
	defer o.wg.Done()

	// Snapshot Flush Throttler
	pubTicker := time.NewTicker(800 * time.Millisecond)
	defer pubTicker.Stop()

	dirty := false

	for {
		select {
		case <-ctx.Done():
			return

		case msg, ok := <-o.msgChan:
			if !ok {
				return
			}
			updated := o.processMessage(ctx, msg)
			if updated {
				dirty = true
			}

		case <-pubTicker.C:
			if dirty {
				o.flushSnapshot(ctx)
				dirty = false
			}
		}
	}
}

func (o *BybitOrderbookFetcher) processMessage(ctx context.Context, message []byte) bool {
	var rawMap map[string]interface{}
	if err := json.Unmarshal(message, &rawMap); err != nil {
		return false
	}

	topic, _ := rawMap["topic"].(string)
	typeStr, _ := rawMap["type"].(string)

	// Format: topic = "orderbook.25.SYMBOL"
	// (Note: we use 25 now)
	parts := strings.Split(topic, ".")
	if len(parts) < 3 {
		return false
	}
	symbol := parts[2]

	data, ok := rawMap["data"].(map[string]interface{})
	if !ok {
		return false
	}

	// 1. Maintain Local Orderbook
	book, exists := o.localBooks[symbol]
	if !exists {
		book = &Orderbook{
			Bids: make(map[string]string),
			Asks: make(map[string]string),
		}
		o.localBooks[symbol] = book
	}

	updateMap := func(m map[string]string, items interface{}) {
		list, ok := items.([]interface{})
		if !ok {
			return
		}
		for _, item := range list {
			// [price, size]
			entry, ok := item.([]interface{})
			if !ok || len(entry) < 2 {
				continue
			}
			px, _ := entry[0].(string)
			sz, _ := entry[1].(string)
			if sz == "0" {
				delete(m, px)
			} else {
				m[px] = sz
			}
		}
	}

	if typeStr == "snapshot" {
		// Replace
		book.Bids = make(map[string]string)
		book.Asks = make(map[string]string)
		updateMap(book.Bids, data["b"])
		updateMap(book.Asks, data["a"])
	} else if typeStr == "delta" {
		// Update
		updateMap(book.Bids, data["b"])
		updateMap(book.Asks, data["a"])
	} else {
		return false
	}

	// 2. Generate Top 50 Snapshot
	// Helper to Sort and Slice
	processSide := func(m map[string]string, desc bool) ([][]string, string) {
		type entry struct {
			px    float64
			pxStr string
			sz    string
		}
		var list []entry
		for px, sz := range m {
			f, _ := strconv.ParseFloat(px, 64)
			list = append(list, entry{px: f, pxStr: px, sz: sz})
		}

		sort.Slice(list, func(i, j int) bool {
			if desc {
				return list[i].px > list[j].px
			}
			return list[i].px < list[j].px
		})

		var res [][]string
		var bestPx string
		count := 0
		limit := 50 // Increased to 50
		for _, e := range list {
			if count >= limit {
				break
			}
			res = append(res, []string{e.pxStr, e.sz})
			if count == 0 {
				bestPx = e.pxStr
			}
			count++
		}
		return res, bestPx
	}

	bids, bestBid := processSide(book.Bids, true)  // Descending
	asks, bestAsk := processSide(book.Asks, false) // Ascending

	// 3. Write to Redis
	pipeline := o.redisClient.Pipeline()

	now := time.Now().UnixMilli()

	// Snapshot
	snapParams := make(map[string]interface{})
	if len(bids) > 0 {
		b, _ := json.Marshal(bids)
		snapParams["bids"] = string(b)
	} else {
		snapParams["bids"] = "[]"
	}
	if len(asks) > 0 {
		a, _ := json.Marshal(asks)
		snapParams["asks"] = string(a)
	} else {
		snapParams["asks"] = "[]"
	}

	// Dynamic Depth Logic
	currentDepth := len(bids)
	if len(asks) > currentDepth {
		currentDepth = len(asks)
	}
	snapParams["depth"] = currentDepth
	snapParams["ts"] = now

	obKey := fmt.Sprintf("quote:orderbook:bybit:%s", symbol)
	for k, v := range snapParams {
		pipeline.HSet(ctx, obKey, k, v)
	}

	// BBO & FullChain
	hashKeyFull := rediskeys.QuoteFullChainBBO("bybit")

	bboData := map[string]interface{}{
		"bid": bestBid,
		"ask": bestAsk,
		"ts":  now,
	}
	bboJson, _ := json.Marshal(bboData)

	// Individual BBO Key (String)
	bboKey := fmt.Sprintf("quote:bbo:bybit:%s", symbol)
	pipeline.Set(ctx, bboKey, bboJson, 0)

	// Hash BBO Key (Hash)
	pipeline.HSet(ctx, hashKeyFull, symbol, bboJson)

	// 4. Update local state for flushing
	bboWithId := map[string]interface{}{
		"instId": symbol,
		"bid":    bestBid,
		"ask":    bestAsk,
		"ts":     now,
	}
	o.localBBOs[symbol] = bboWithId

	_, err := pipeline.Exec(ctx)
	if err != nil {
		fmt.Printf("[Fetcher] [Bybit-Book-%d] HSET error: %v\n", o.shardID, err)
		return false
	}
	return true
}

func (o *BybitOrderbookFetcher) flushSnapshot(ctx context.Context) {
	if len(o.localBBOs) == 0 {
		return
	}

	// Construct Snapshot as Map (Symbol -> Data)
	// Processor expects map[string]interface{}
	snapshotMap := make(map[string]interface{})
	for symbol, bbo := range o.localBBOs {
		snapshotMap[symbol] = bbo
	}

	snapshotBytes, err := json.Marshal(snapshotMap)
	if err != nil {
		fmt.Printf("[Fetcher] [Bybit-Book] Marshal error: %v\n", err)
		return
	}

	finalPayload := map[string]interface{}{
		"exchange":       "bybit",
		"data_type":      "bbo",
		"exchange_ts_ms": time.Now().UnixMilli(),
		"data":           json.RawMessage(snapshotBytes),
	}

	finalBytes, err := json.Marshal(finalPayload)
	if err != nil {
		return
	}

	// Write Snapshot
	// TARGET KEY: quote:fullchain:snapshot:bybit:bbo:{shardID}
	snapKey := fmt.Sprintf("%s:%d", rediskeys.QuoteFullChainSnapshotBBO("bybit"), o.shardID)
	if err := o.redisClient.Set(ctx, snapKey, finalBytes, 0); err != nil {
		return
	}

	// Notify
	if err := o.redisClient.Publish(ctx, rediskeys.InternalRawTickerChannelBBO("bybit"), snapKey); err != nil {
		fmt.Printf("[Fetcher] [Bybit-Book] Publish error: %v\n", err)
	}
}
