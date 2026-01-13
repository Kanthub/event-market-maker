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

type OkxOrderbookFetcher struct {
	redisClient  *redis.Client
	conn         *websocket.Conn
	mu           sync.Mutex
	running      bool
	msgChan      chan []byte
	wg           sync.WaitGroup
	shardID      int
	subscription []string // instIds
}

func NewOkxOrderbookFetcher(redisClient *redis.Client, shardID int) *OkxOrderbookFetcher {
	return &OkxOrderbookFetcher{
		redisClient: redisClient,
		msgChan:     make(chan []byte, 1000),
		shardID:     shardID,
	}
}

func (o *OkxOrderbookFetcher) Start(ctx context.Context, symbols []string) {
	o.subscription = symbols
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

	// Batch Subscribe (books channel, per instId)
	if len(o.subscription) > 0 {
		batchSize := 20
		for i := 0; i < len(o.subscription); i += batchSize {
			end := i + batchSize
			if end > len(o.subscription) {
				end = len(o.subscription)
			}

			var args []map[string]string
			for _, s := range o.subscription[i:end] {
				args = append(args, map[string]string{
					"channel": "books",
					"instId":  s,
				})
			}

			subMsg := map[string]interface{}{
				"op":   "subscribe",
				"args": args,
			}
			if err := conn.WriteJSON(subMsg); err != nil {
				return err
			}
			time.Sleep(50 * time.Millisecond)
		}
		fmt.Printf("[Fetcher] [OKX-Book-%d] Subscribed to %d instruments\n", o.shardID, len(o.subscription))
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

	pubTicker := time.NewTicker(200 * time.Millisecond)
	defer pubTicker.Stop()
	shouldPub := false

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-pubTicker.C:
				if shouldPub {
					_ = o.redisClient.Publish(ctx, rediskeys.InternalRawOrderbookChannel("okx"), "u")
					shouldPub = false
				}
			}
		}
	}()

	for msg := range o.msgChan {
		o.processMessage(ctx, msg, &shouldPub)
	}
}

func (o *OkxOrderbookFetcher) processMessage(ctx context.Context, message []byte, shouldPub *bool) {
	var raw map[string]interface{}
	if err := json.Unmarshal(message, &raw); err != nil {
		return
	}
	if event, _ := raw["event"].(string); event == "error" || event == "subscribe" {
		return
	}

	arg, _ := raw["arg"].(map[string]interface{})
	instId, _ := arg["instId"].(string)

	if instId == "" {
		return
	}

	// OKX books data usually in "data" list.
	// We want to store the raw message for that instId.
	// quote:{exchange}:{instId}:orderbook
	// TTL 3s

	key := rediskeys.QuoteOrderbook("okx", instId)
	if err := o.redisClient.Set(ctx, key, message, 3*time.Second); err == nil {
		*shouldPub = true
	}
}
