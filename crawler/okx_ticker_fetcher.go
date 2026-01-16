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

// OkxTickerFetcher handles OKX Option Summary (Ticker) and Open Interest streams.
// Merge opt-summary (Greeks) + open-interest (OI) into a single Risk Snapshot.
type OkxTickerFetcher struct {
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

	// localState stores the merged risk data for each instrument headers.
	localState map[string]map[string]interface{}
}

func NewOkxTickerFetcher(redisClient *redis.Client, shardID, totalShards int) *OkxTickerFetcher {
	return &OkxTickerFetcher{
		redisClient: redisClient,
		msgChan:     make(chan []byte, 1000),
		shardID:     shardID,
		totalShards: totalShards,
		localState:  make(map[string]map[string]interface{}),
	}
}

func (o *OkxTickerFetcher) Start(ctx context.Context, underlyings []string) {
	o.subscription = underlyings
	o.running = true
	o.wg.Add(1)
	go o.worker(ctx)
	go o.runLoop(ctx)
}

func (o *OkxTickerFetcher) Stop() {
	o.running = false
	o.mu.Lock()
	if o.conn != nil {
		o.conn.Close()
	}
	o.mu.Unlock()
	close(o.msgChan)
	o.wg.Wait()
}

func (o *OkxTickerFetcher) runLoop(ctx context.Context) {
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

func (o *OkxTickerFetcher) connectAndListen(ctx context.Context) error {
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
		families := make(map[string]struct{})

		for _, u := range o.subscription {
			// Extract Family (BTC-USD from BTC-USD-240329-C)
			parts := strings.Split(u, "-")
			if len(parts) >= 2 {
				fam := parts[0] + "-" + parts[1]
				if _, exists := families[fam]; !exists {
					families[fam] = struct{}{}
					// Subscribe Summary per Family
					args = append(args, map[string]string{
						"channel":    "opt-summary",
						"instFamily": fam,
					})
				}
			}

			// Subscribe OI per Instrument
			args = append(args, map[string]string{
				"channel": "open-interest",
				"instId":  u,
			})
		}

		// Batching: OKX might reject massive single frame.
		// Safe Split: 100 args per frame.
		batchSize := 100
		for i := 0; i < len(args); i += batchSize {
			end := i + batchSize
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
			time.Sleep(10 * time.Millisecond) // Throttle
		}
		fmt.Printf("[Fetcher] [OKX-Ticker-%d] Subscribed to %d symbols (OI) and unique families (Summary)\n", o.shardID, len(o.subscription))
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

func (o *OkxTickerFetcher) worker(ctx context.Context) {
	defer o.wg.Done()

	// Snapshot Flush Throttler (Relaxed to 800ms)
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

func (o *OkxTickerFetcher) processMessage(ctx context.Context, message []byte) bool {
	var rawMap map[string]interface{}
	if err := json.Unmarshal(message, &rawMap); err != nil {
		return false
	}

	if event, ok := rawMap["event"]; ok {
		if event == "error" {
			fmt.Printf("[Fetcher] [OKX-Ticker-%d] Error: %s\n", o.shardID, string(message))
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
	hashKey := rediskeys.QuoteFullChainRisk("okx")

	updatedAny := false

	for _, itemObj := range dataList {
		item, ok := itemObj.(map[string]interface{})
		if !ok {
			continue
		}
		instId, _ := item["instId"].(string)
		if instId == "" {
			continue
		}

		// Get or initialize local state
		currentRisk, exists := o.localState[instId]
		if !exists {
			currentRisk = make(map[string]interface{})
			currentRisk["instId"] = instId
		}

		// Merge based on channel
		if channel == "opt-summary" {
			// Extract Greeks, Mark, IV
			// Note: opt-summary items are rich. Merge known fields.
			fields := []string{"delta", "gamma", "vega", "theta", "markVol", "markPx", "askVol", "bidVol", "realVol"}
			for _, f := range fields {
				if v, ok := item[f]; ok {
					currentRisk[f] = v
				}
			}
			// If summary has "oi" (unexpectedly), take it?
			if v, ok := item["oi"]; ok {
				currentRisk["oi"] = v
			}
			if v, ok := item["openInterest"]; ok {
				currentRisk["oi"] = v
			}
		} else if channel == "open-interest" {
			// Extract OI
			// Format: {"instId":..., "oi": "100", "oiCcy": "..."}
			if v, ok := item["oi"]; ok {
				currentRisk["oi"] = v
			}
			if v, ok := item["ts"]; ok {
				currentRisk["ts_oi"] = v
			}
		}

		o.localState[instId] = currentRisk

		// Write merged JSON to Redis
		valBytes, _ := json.Marshal(currentRisk)
		pipeline.HSet(ctx, hashKey, instId, valBytes)
		updatedAny = true
	}

	if !updatedAny {
		return false
	}

	_, err := pipeline.Exec(ctx)
	if err != nil {
		fmt.Printf("[Fetcher] [OKX-Risk-%d] HSET error: %v\n", o.shardID, err)
		return false
	}

	return true
}

func (o *OkxTickerFetcher) flushSnapshot(ctx context.Context) {
	// 1. Fetch Full Risk State
	hashKey := rediskeys.QuoteFullChainRisk("okx")
	allData, err := o.redisClient.HGetAll(ctx, hashKey)
	if err != nil {
		fmt.Printf("[Fetcher] [OKX-Risk] HGetAll error: %v\n", err)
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
		"exchange":       "okx",
		"data_type":      "risk", // Explicit Risk Type
		"exchange_ts_ms": time.Now().UnixMilli(),
		"data":           json.RawMessage(snapshotBytes),
	}

	finalBytes, err := json.Marshal(finalPayload)
	if err != nil {
		fmt.Printf("[Fetcher] [OKX-Risk] Snapshot Marshal error: %v\n", err)
		return
	}

	// 4. Write Snapshot (0 = No Expiry, for stability)
	// TARGET KEY: quote:fullchain:snapshot:okx:risk:{shardID}
	snapKey := fmt.Sprintf("%s:%d", rediskeys.QuoteFullChainSnapshotRisk("okx"), o.shardID)
	if err := o.redisClient.Set(ctx, snapKey, finalBytes, 0); err != nil {
		fmt.Printf("[Fetcher] [OKX-Risk] Write Snapshot error: %v\n", err)
		return
	}

	// 5. Notify
	// Notify via KEY instead of "u"
	if err := o.redisClient.Publish(ctx, rediskeys.InternalRawTickerChannelRisk("okx"), snapKey); err != nil {
		fmt.Printf("[Fetcher] [OKX-Risk] Publish error: %v\n", err)
	}
}
