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

type BybitOrderbookFetcher struct {
	redisClient  *redis.Client
	conn         *websocket.Conn
	mu           sync.Mutex
	running      bool
	msgChan      chan []byte
	wg           sync.WaitGroup
	shardID      int
	subscription []string // symbols
}

func NewBybitOrderbookFetcher(redisClient *redis.Client, shardID int) *BybitOrderbookFetcher {
	return &BybitOrderbookFetcher{
		redisClient: redisClient,
		msgChan:     make(chan []byte, 1000),
		shardID:     shardID,
	}
}

func (b *BybitOrderbookFetcher) Start(ctx context.Context, symbols []string) {
	b.subscription = symbols
	b.running = true
	b.wg.Add(1)
	go b.worker(ctx)
	go b.runLoop(ctx)
}

func (b *BybitOrderbookFetcher) Stop() {
	b.running = false
	b.mu.Lock()
	if b.conn != nil {
		b.conn.Close()
	}
	b.mu.Unlock()
	close(b.msgChan)
	b.wg.Wait()
}

func (b *BybitOrderbookFetcher) runLoop(ctx context.Context) {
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

func (b *BybitOrderbookFetcher) connectAndListen(ctx context.Context) error {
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
	// topic: orderbook.25.{symbol}
	batchSize := 20
	for i := 0; i < len(b.subscription); i += batchSize {
		end := i + batchSize
		if end > len(b.subscription) {
			end = len(b.subscription)
		}
		var args []string
		for _, s := range b.subscription[i:end] {
			args = append(args, fmt.Sprintf("orderbook.25.%s", s))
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

	fmt.Printf("[Fetcher] [Bybit-Book-%d] Subscribed to %d symbols\n", b.shardID, len(b.subscription))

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

func (b *BybitOrderbookFetcher) worker(ctx context.Context) {
	defer b.wg.Done()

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
					_ = b.redisClient.Publish(ctx, rediskeys.InternalRawOrderbookChannel("bybit"), "u")
					shouldPub = false
				}
			}
		}
	}()

	for msg := range b.msgChan {
		b.processMessage(ctx, msg, &shouldPub)
	}
}

func (b *BybitOrderbookFetcher) processMessage(ctx context.Context, message []byte, shouldPub *bool) {
	var raw map[string]interface{}
	if err := json.Unmarshal(message, &raw); err != nil {
		return
	}
	if _, ok := raw["success"]; ok {
		return
	}
	if op, ok := raw["op"]; ok && op == "pong" {
		return
	}

	topic, _ := raw["topic"].(string)
	if !strings.HasPrefix(topic, "orderbook") {
		return
	}
	// orderbook.25.BTC-xxx
	parts := strings.Split(topic, ".")
	if len(parts) < 3 {
		return
	}
	symbol := parts[2]

	key := rediskeys.QuoteOrderbook("bybit", symbol)
	if err := b.redisClient.Set(ctx, key, message, 3*time.Second); err == nil {
		*shouldPub = true
	}
}
