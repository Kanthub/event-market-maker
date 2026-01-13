package crawler

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/dapplink-labs/event-market-maker/common/rediskeys"
	"github.com/dapplink-labs/event-market-maker/redis"
	"github.com/gorilla/websocket"
)

// OkxTickerFetcher handles OKX Option Summary (Ticker) stream.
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
}

func NewOkxTickerFetcher(redisClient *redis.Client, shardID, totalShards int) *OkxTickerFetcher {
	return &OkxTickerFetcher{
		redisClient: redisClient,
		msgChan:     make(chan []byte, 1000),
		shardID:     shardID,
		totalShards: totalShards,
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
				// Quietly reconnect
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
		for _, u := range o.subscription {
			args = append(args, map[string]string{
				"channel":    "opt-summary",
				"instFamily": u,
			})
		}
		subMsg := map[string]interface{}{
			"op":   "subscribe",
			"args": args,
		}
		if err := conn.WriteJSON(subMsg); err != nil {
			return err
		}
		fmt.Printf("[Fetcher] [OKX-Ticker-%d] Subscribed to %d families\n", o.shardID, len(o.subscription))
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

	// Throttler for "u" signal to avoid Redis spam
	pubTicker := time.NewTicker(200 * time.Millisecond)
	defer pubTicker.Stop()
	shouldPub := false

	// Flush loop
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-pubTicker.C:
				if shouldPub {
					_ = o.redisClient.Publish(ctx, rediskeys.InternalRawTickerChannel("okx"), "u")
					shouldPub = false
				}
			}
		}
	}()

	for msg := range o.msgChan {
		o.processMessage(ctx, msg, &shouldPub)
	}
}

func (o *OkxTickerFetcher) processMessage(ctx context.Context, message []byte, shouldPub *bool) {
	var rawMap map[string]interface{}
	if err := json.Unmarshal(message, &rawMap); err != nil {
		return
	}

	if event, ok := rawMap["event"]; ok {
		if event == "error" {
			fmt.Printf("[Fetcher] [OKX-Ticker-%d] Error: %s\n", o.shardID, string(message))
		}
		return
	}

	dataList, ok := rawMap["data"].([]interface{})
	if !ok {
		return
	}

	// HSET Logic without Marshal of full Cache
	pipeline := o.redisClient.Pipeline()
	hashKey := rediskeys.QuoteFullChainTicker("okx")

	for _, itemObj := range dataList {
		item, ok := itemObj.(map[string]interface{})
		if !ok {
			continue
		}
		instId, _ := item["instId"].(string)
		if instId == "" {
			continue
		}

		valBytes, _ := json.Marshal(item)
		pipeline.HSet(ctx, hashKey, instId, valBytes)
	}

	if len(dataList) > 0 {
		_, err := pipeline.Exec(ctx)
		if err == nil {
			*shouldPub = true
		} else {
			fmt.Printf("[Fetcher] [OKX-Ticker-%d] HSET error: %v\n", o.shardID, err)
		}
	}
}
