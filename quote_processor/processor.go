package quote_processor

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/dapplink-labs/event-market-maker/common/rediskeys"
	"github.com/dapplink-labs/event-market-maker/redis"
)

type QuoteProcessor struct {
	redisClient *redis.Client
	dispatcher  *Dispatcher

	running bool
	mu      sync.Mutex
	wg      sync.WaitGroup
	cancel  context.CancelFunc
}

func NewQuoteProcessor(redisClient *redis.Client) *QuoteProcessor {
	return &QuoteProcessor{
		redisClient: redisClient,
		dispatcher:  NewDispatcher(redisClient),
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

	// Add a periodic heartbeat log?
	p.wg.Add(1)
	go p.runHeartbeat(ctx)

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
		rediskeys.InternalRawTickerChannelRisk("okx"),
		rediskeys.InternalRawTickerChannelTrade("okx"),
		rediskeys.InternalRawTickerChannelBBO("okx"),
		rediskeys.InternalRawTickerChannelRisk("bybit"),
		rediskeys.InternalRawTickerChannelTrade("bybit"),
		rediskeys.InternalRawTickerChannelBBO("bybit"),
	}

	// Retry loop for connection logic could be here, but redis client handles reconnection mostly.
	// But Subscriber might need recreating if connection lost?
	// Our redis wrapper might handle it, but standard go-redis pubsub needs handling.

	for p.running {
		pubsub := p.redisClient.Subscribe(ctx, channels...)
		ch := pubsub.Channel()

		// If subscription fails immediately?
		if ch == nil {
			time.Sleep(time.Second)
			continue
		}

		// Inner loop
	Loop:
		for {
			select {
			case <-ctx.Done():
				pubsub.Close()
				return
			case msg, ok := <-ch:
				if !ok {
					// Channel closed, connection lost?
					pubsub.Close()
					break Loop
				}
				if msg == nil {
					continue
				}

				// Determine exchange
				var exchange string
				if strings.Contains(msg.Channel, "okx") {
					exchange = "okx"
				} else if strings.Contains(msg.Channel, "bybit") {
					exchange = "bybit"
				}

				// Determine DataType
				var dataType string
				if strings.Contains(msg.Channel, ":risk") {
					dataType = "risk"
				} else if strings.Contains(msg.Channel, ":trade") {
					dataType = "trade"
				} else if strings.Contains(msg.Channel, ":bbo") {
					dataType = "bbo"
				} else {
					continue // Unknown channel type, skip
				}

				// Dispatch
				p.dispatcher.ProcessMessage(ctx, exchange, dataType, msg.Payload)
			}
		}

		// Reconnect delay
		time.Sleep(1 * time.Second)
	}
}

func (p *QuoteProcessor) runHeartbeat(ctx context.Context) {
	defer p.wg.Done()
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fmt.Println("[QuoteProcessor] Heartbeat: Running...")
		}
	}
}
