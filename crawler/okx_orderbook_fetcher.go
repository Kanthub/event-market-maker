package crawler

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/dapplink-labs/event-market-maker/common/rediskeys"
	"github.com/dapplink-labs/event-market-maker/redis"
	"github.com/gorilla/websocket"
)

// OkxOrderbookFetcher handles OKX Orderbook (books) stream.
// Maintains local orderbook state (snapshot + delta) and publishes Top-50 snapshots and BBO.
type OkxOrderbookFetcher struct {
	redisClient *redis.Client
	conn        *websocket.Conn
	mu          sync.Mutex
	running     bool
	msgChan     chan []byte
	wg          sync.WaitGroup
	// Sharding config
	shardID      int
	totalShards  int
	subscription []string // Assigned underlyings

	// Local Orderbook State
	localBooks map[string]*Orderbook

	// Local BBO State (for snapshot flushing)
	localBBOs map[string]map[string]interface{}
}

func NewOkxOrderbookFetcher(redisClient *redis.Client, shardID, totalShards int) *OkxOrderbookFetcher {
	return &OkxOrderbookFetcher{
		redisClient: redisClient,
		msgChan:     make(chan []byte, 2000),
		shardID:     shardID,
		totalShards: totalShards,
		localBooks:  make(map[string]*Orderbook),
		localBBOs:   make(map[string]map[string]interface{}),
	}
}

func (o *OkxOrderbookFetcher) Start(ctx context.Context, underlyings []string) {
	o.subscription = underlyings
	o.running = true
	o.wg.Add(1)
	go o.worker(ctx)
	go o.runLoop(ctx)
}

func (o *OkxOrderbookFetcher) Stop() {
	o.running = false
	o.mu.Lock()
	if o.conn != nil {
		o.conn.Close()
	}
	o.mu.Unlock()
	close(o.msgChan)
	o.wg.Wait()
}

func (o *OkxOrderbookFetcher) runLoop(ctx context.Context) {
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

func (o *OkxOrderbookFetcher) connectAndListen(ctx context.Context) error {
	dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	conn, _, err := dialer.Dial("wss://ws.okx.com:8443/ws/v5/public", nil)
	if err != nil {
		return err
	}

	o.mu.Lock()
	o.conn = conn
	o.mu.Unlock()
	defer conn.Close()

	if len(o.subscription) > 0 {
		var args []map[string]string
		for _, u := range o.subscription {
			// Subscribe to 'books' (Full Depth)
			args = append(args, map[string]string{
				"channel": "books",
				"instId":  u,
			})
		}

		chunkSize := 100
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
		}

		fmt.Printf("[Fetcher] [OKX-Book-%d] Subscribed to %d instruments (books)\n", o.shardID, len(o.subscription))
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
					_ = o.conn.WriteMessage(websocket.TextMessage, []byte("ping"))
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
			if string(message) == "pong" {
				continue
			}
			select {
			case o.msgChan <- message:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

func (o *OkxOrderbookFetcher) worker(ctx context.Context) {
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

func (o *OkxOrderbookFetcher) processMessage(ctx context.Context, message []byte) bool {
	var rawMap map[string]interface{}
	if err := json.Unmarshal(message, &rawMap); err != nil {
		return false
	}

	if event, ok := rawMap["event"]; ok {
		if event == "error" {
			// log error
		}
		return false
	}

	arg, _ := rawMap["arg"].(map[string]interface{})
	instId, _ := arg["instId"].(string)
	if instId == "" {
		return false
	}

	action, _ := rawMap["action"].(string) // "snapshot" or "update"

	dataList, ok := rawMap["data"].([]interface{})
	if !ok || len(dataList) == 0 {
		return false
	}

	// OKX usually sends 1 data object for books
	data, ok := dataList[0].(map[string]interface{})
	if !ok {
		return false
	}

	// 1. Maintain Local Orderbook
	book, exists := o.localBooks[instId]
	if !exists {
		book = &Orderbook{
			Bids: make(map[string]string),
			Asks: make(map[string]string),
		}
		o.localBooks[instId] = book
	}

	updateMap := func(m map[string]string, items interface{}) {
		list, ok := items.([]interface{})
		if !ok {
			return
		}
		for _, item := range list {
			// [price, size, ...]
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

	if action == "snapshot" {
		book.Bids = make(map[string]string)
		book.Asks = make(map[string]string)
		updateMap(book.Bids, data["bids"])
		updateMap(book.Asks, data["asks"])
	} else if action == "update" {
		updateMap(book.Bids, data["bids"])
		updateMap(book.Asks, data["asks"])
	} else {
		return false
	}

	// 2. Generate Top Snapshot
	processSide := func(m map[string]string, desc bool) ([][]string, float64) {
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
		var bestPx float64
		count := 0
		limit := 50 // Increased limit to 50

		for _, e := range list {
			if count == 0 {
				bestPx = e.px
			}
			if count < limit {
				res = append(res, []string{e.pxStr, e.sz})
			}
			count++
		}
		return res, bestPx
	}

	bids, bestBid := processSide(book.Bids, true)
	asks, bestAsk := processSide(book.Asks, false)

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

	obKey := fmt.Sprintf("quote:orderbook:okx:%s", instId)
	for k, v := range snapParams {
		pipeline.HSet(ctx, obKey, k, v)
	}

	// BBO & FullChain
	hashKeyFull := rediskeys.QuoteFullChainBBO("okx")

	bboData := map[string]interface{}{
		"bid": bestBid,
		"ask": bestAsk,
		"ts":  now,
	}

	// Debug Logic: If Bid=0 but Depth > 0, log it.
	if bestBid == 0 && len(bids) > 0 {
		// fmt.Printf("[Fetcher] [OKX-Book] ZERO BID DETECTED: %s. Top Bid: %v\n", instId, bids[0])
	}

	bboJson, _ := json.Marshal(bboData)

	bboKey := fmt.Sprintf("quote:bbo:okx:%s", instId)
	pipeline.Set(ctx, bboKey, bboJson, 0)

	pipeline.HSet(ctx, hashKeyFull, instId, bboJson)

	// 4. Update local state for flushing
	bboWithId := map[string]interface{}{
		"instId": instId,
		"bid":    bestBid,
		"ask":    bestAsk,
		"ts":     now,
	}
	o.localBBOs[instId] = bboWithId

	_, err := pipeline.Exec(ctx)
	if err != nil {
		fmt.Printf("[Fetcher] [OKX-Book-%d] HSET error: %v\n", o.shardID, err)
		return false
	}
	return true
}

func (o *OkxOrderbookFetcher) flushSnapshot(ctx context.Context) {
	if len(o.localBBOs) == 0 {
		return
	}

	// Construct Snapshot as Map (Symbol -> Data)
	snapshotMap := make(map[string]interface{})
	for symbol, bbo := range o.localBBOs {
		snapshotMap[symbol] = bbo
	}

	// Wrapper to match Processor expectation (wsMsg["data"])
	wrapper := map[string]interface{}{
		"data": snapshotMap,
	}

	snapshotBytes, err := json.Marshal(wrapper)
	if err != nil {
		fmt.Printf("[Fetcher] [OKX-Book] Marshal error: %v\n", err)
		return
	}

	finalPayload := map[string]interface{}{
		"exchange":       "okx",
		"data_type":      "bbo",
		"exchange_ts_ms": time.Now().UnixMilli(),
		"data":           json.RawMessage(snapshotBytes),
	}

	finalBytes, err := json.Marshal(finalPayload)
	if err != nil {
		return
	}

	// 4. Write Snapshot (0 = No Expiry, for stability)
	// TARGET KEY: quote:fullchain:snapshot:okx:bbo:{shardID}
	snapKey := fmt.Sprintf("%s:%d", rediskeys.QuoteFullChainSnapshotBBO("okx"), o.shardID)
	if err := o.redisClient.Set(ctx, snapKey, finalBytes, 0); err != nil {
		return
	}

	// Notify
	if err := o.redisClient.Publish(ctx, rediskeys.InternalRawTickerChannelBBO("okx"), snapKey); err != nil {
		fmt.Printf("[Fetcher] [OKX-Book] Publish error: %v\n", err)
	}
}
