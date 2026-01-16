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

// OkxTradeFetcher handles OKX Trade/Ticker stream (Strictly NO Risk/Summary/BBO data).
type OkxTradeFetcher struct {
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

	// localState stores the merged trade data for each instrument.
	// It's accessed by the single worker goroutine, so no mutex is needed for this map itself.
	localState map[string]map[string]interface{}
}

func NewOkxTradeFetcher(redisClient *redis.Client, shardID, totalShards int) *OkxTradeFetcher {
	return &OkxTradeFetcher{
		redisClient: redisClient,
		msgChan:     make(chan []byte, 1000),
		shardID:     shardID,
		totalShards: totalShards,
		localState:  make(map[string]map[string]interface{}),
	}
}

func (o *OkxTradeFetcher) Start(ctx context.Context, underlyings []string) {
	o.subscription = underlyings
	o.running = true
	o.wg.Add(1)
	go o.worker(ctx)
	go o.runLoop(ctx)
}

func (o *OkxTradeFetcher) Stop() {
	o.running = false
	o.mu.Lock()
	if o.conn != nil {
		o.conn.Close()
	}
	o.mu.Unlock()
	close(o.msgChan)
	o.wg.Wait()
}

func (o *OkxTradeFetcher) runLoop(ctx context.Context) {
	for o.running {
		select {
		case <-ctx.Done():
			return
		default:
			if err := o.connectAndListen(ctx); err != nil {
				// Quietly reconnect
				time.Sleep(2 * time.Second)
			}
		}
	}
}

func (o *OkxTradeFetcher) connectAndListen(ctx context.Context) error {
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
			// User Instructions: STRICTLY Tickers Only
			args = append(args, map[string]string{
				"channel": "tickers",
				"instId":  u,
			})
		}

		// Batch subscribe logic if needed, but OKX supports large batches usually.
		subMsg := map[string]interface{}{
			"op":   "subscribe",
			"args": args,
		}
		if err := conn.WriteJSON(subMsg); err != nil {
			return err
		}
		fmt.Printf("[Fetcher] [OKX-Trade-%d] Subscribed to %d instruments (tickers only)\n", o.shardID, len(o.subscription))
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

func (o *OkxTradeFetcher) worker(ctx context.Context) {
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

func (o *OkxTradeFetcher) processMessage(ctx context.Context, message []byte) bool {
	var rawMap map[string]interface{}
	if err := json.Unmarshal(message, &rawMap); err != nil {
		return false
	}

	if event, ok := rawMap["event"]; ok {
		if event == "error" {
			fmt.Printf("[Fetcher] [OKX-Trade-%d] Error: %s\n", o.shardID, string(message))
		}
		return false
	}

	arg, _ := rawMap["arg"].(map[string]interface{})
	channel, _ := arg["channel"].(string)

	dataList, ok := rawMap["data"].([]interface{})
	if !ok || len(dataList) == 0 {
		return false
	}

	pipeline := o.redisClient.Pipeline()
	hashKey := rediskeys.QuoteFullChainTrade("okx")

	updatedAny := false

	for _, itemObj := range dataList {
		item, ok := itemObj.(map[string]interface{})
		if !ok {
			continue
		}
		instId, _ := item["instId"].(string)
		if instId == "" {
			// Try finding instId in arg if missing in item
			if argInst, ok := arg["instId"].(string); ok {
				instId = argInst
			}
		}
		if instId == "" {
			continue
		}

		// Get or initialize the merged trade object for this instId from local state
		currentTradeObj, exists := o.localState[instId]
		if !exists {
			currentTradeObj = make(map[string]interface{})
			currentTradeObj["instId"] = instId
			// Initialize with empty strings for all expected fields
			currentTradeObj["lastPx"] = ""
			currentTradeObj["vol24h"] = ""
			// Strictly NO bbo/oi
		}

		// Route based on channel and update specific fields in the local merged object
		if channel == "tickers" {
			// Tickers: Extract Last, Vol24h.
			// OKX OI must come from Risk (opt-summary)
			// OKX BBO must come from Orderbook (books5)
			if last, ok := item["last"].(string); ok {
				currentTradeObj["lastPx"] = last
			}
			if vol24h, ok := item["vol24h"].(string); ok {
				currentTradeObj["vol24h"] = vol24h
			}
			// Strictly no OI here.
		}

		// Store the updated merged object back into local state
		o.localState[instId] = currentTradeObj

		// Marshal the FULL merged object and add to Redis pipeline
		valBytes, err := json.Marshal(currentTradeObj)
		if err != nil {
			fmt.Printf("[Fetcher] [OKX-Trade-%d] Marshal merged trade object error for %s: %v\n", o.shardID, instId, err)
			continue
		}
		pipeline.HSet(ctx, hashKey, instId, valBytes)
		updatedAny = true
	}

	if !updatedAny {
		return false
	}

	_, err := pipeline.Exec(ctx)
	if err != nil {
		fmt.Printf("[Fetcher] [OKX-Trade-%d] HSET error: %v\n", o.shardID, err)
		return false
	}

	return true
}

func (o *OkxTradeFetcher) flushSnapshot(ctx context.Context) {
	// 1. Fetch Full Trade State
	hashKey := rediskeys.QuoteFullChainTrade("okx")
	allData, err := o.redisClient.HGetAll(ctx, hashKey)
	if err != nil {
		fmt.Printf("[Fetcher] [OKX-Trade] HGetAll error: %v\n", err)
		return
	}
	if len(allData) == 0 {
		return
	}

	// 2. Construct Snapshot
	var sb strings.Builder
	sb.WriteString(`{"data":[`)
	first := true
	for _, jsonStr := range allData {
		if !first {
			sb.WriteString(",")
		}
		first = false
		sb.WriteString(jsonStr)
	}
	sb.WriteString(`]}`)

	snapshotBytes := []byte(sb.String())

	// 3. Wrap in RawQuoteData
	finalPayload := map[string]interface{}{
		"exchange": "okx",
		// TARGET TYPE: trade
		"data_type":      "trade",
		"exchange_ts_ms": time.Now().UnixMilli(),
		"data":           json.RawMessage(snapshotBytes),
	}

	finalBytes, err := json.Marshal(finalPayload)
	if err != nil {
		fmt.Printf("[Fetcher] [OKX-Trade] Snapshot Marshal error: %v\n", err)
		return
	}

	// 4. Write Snapshot
	// TARGET KEY: quote:fullchain:snapshot:okx:trade:{shardID}
	snapKey := fmt.Sprintf("%s:%d", rediskeys.QuoteFullChainSnapshotTrade("okx"), o.shardID)
	if err := o.redisClient.Set(ctx, snapKey, finalBytes, 0); err != nil {
		fmt.Printf("[Fetcher] [OKX-Trade] Write Snapshot error: %v\n", err)
		return
	}

	// 5. Notify
	// Notify via KEY instead of "u" to allow Dispatcher to know which snapshot to pull
	if err := o.redisClient.Publish(ctx, rediskeys.InternalRawTickerChannelTrade("okx"), snapKey); err != nil {
		fmt.Printf("[Fetcher] [OKX-Trade] Publish error: %v\n", err)
	}
}
