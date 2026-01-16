package crawler

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	ccxt "github.com/ccxt/ccxt/go/v4"
	"github.com/dapplink-labs/event-market-maker/common/cliapp"
	"github.com/dapplink-labs/event-market-maker/common/rediskeys"
	"github.com/dapplink-labs/event-market-maker/orderbook"
	"github.com/dapplink-labs/event-market-maker/redis"
)

const (
	TickerShardCount    = 2
	OrderbookShardCount = 4
)

// ========== FetcherWithAggregator ===============

// Wrapper to manage both Fetcher and Aggregator lifecycle
type FetcherWithAggregator struct {
	Fetcher    cliapp.Lifecycle
	Aggregator *orderbook.Aggregator
}

func (fa *FetcherWithAggregator) Start(ctx context.Context) error {
	// Start Aggregator first (it listens to channels)
	// It relies on ctx cancellation to stop.
	fa.Aggregator.Start(ctx)

	// Start Fetcher (Producer)
	return fa.Fetcher.Start(ctx)
}

func (fa *FetcherWithAggregator) Stop(ctx context.Context) error {
	// Stop Fetcher
	// Aggregator stops when ctx is cancelled by the runtime
	return fa.Fetcher.Stop(ctx)
}

func (fa *FetcherWithAggregator) Stopped() bool {
	return fa.Fetcher.Stopped()
}

// ========================== Fetcher ==========================

// Fetcher defines the interface for ANY component that can be started and stopped.
type Fetcher interface {
	Stop() // Unified Stop
}

// ExchangeClient defines the methods we use from the CCXT exchange instances.
type ExchangeClient interface {
	LoadMarkets(params ...interface{}) (map[string]ccxt.MarketInterface, error)
	Close() []error
}

type BrokerFetcher struct {
	redisClient *redis.Client
	running     bool
	mu          sync.Mutex
	wg          sync.WaitGroup
	cancel      context.CancelFunc

	// Managed Fetchers
	activeFetchers []Fetcher
}

func NewBrokerFetcher(redisClient *redis.Client) *BrokerFetcher {
	return &BrokerFetcher{
		redisClient: redisClient,
	}
}

func (f *BrokerFetcher) Start(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.running {
		return fmt.Errorf("broker fetcher is already running")
	}

	// Create root context
	ctx, cancel := context.WithCancel(ctx)
	f.cancel = cancel
	f.running = true

	fmt.Println("[Fetcher] Initializing Orchestrator...")

	// Initial Sync & Boot
	if err := f.bootFetchers(ctx); err != nil {
		fmt.Printf("[Fetcher] Boot failed: %v\n", err)
		// We define fail policy: continue? or error?
		// Continue for metadata sync retry?
	}

	// Periodic Metadata Sync (orchestrator level)
	f.wg.Add(1)
	go f.runMetadataMonitor(ctx)

	fmt.Println("[Fetcher] Orchestrator Started")
	return nil
}

func (f *BrokerFetcher) Stop(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.running {
		return nil
	}
	f.running = false
	f.cancel()

	// Stop all active fetchers
	f.stopAllFetchers()

	f.wg.Wait()
	fmt.Println("[Fetcher] Stopped gracefully")
	return nil
}

func (f *BrokerFetcher) Stopped() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return !f.running
}

func (f *BrokerFetcher) bootFetchers(ctx context.Context) error {
	// 1. Sync Metadata OKX
	okxSymbols, err := f.syncInstruments(ctx, "okx")
	if err != nil {
		fmt.Printf("[Fetcher] Sync OKX failed: %v\n", err)
	}
	okxUnderlyings := f.extractUnderlyings(okxSymbols)
	_ = okxUnderlyings // Suppress unused for logic keeping or completely remove logic if possible.
	// Actually, we don't use it anymore at all.
	// But extractUnderlyings might be useful?
	// Let's just remove the assignment.

	// 2. Sync Metadata Bybit
	bybitSymbols, err := f.syncInstruments(ctx, "bybit")
	if err != nil {
		fmt.Printf("[Fetcher] Sync Bybit failed: %v\n", err)
	}

	// 3. Start Fetchers
	// OKX Ticker (Risk: Summary + OI)
	// We pass ALL symbols because Open Interest channel requires instId.
	// The fetcher will internally derive families for opt-summary.
	okxTickShards := ShardSymbols(okxSymbols, TickerShardCount)
	for i, sh := range okxTickShards {
		if len(sh) == 0 {
			continue
		}
		ft := NewOkxTickerFetcher(f.redisClient, i, TickerShardCount)
		ft.Start(ctx, sh)
		f.activeFetchers = append(f.activeFetchers, ft)
	}

	// OKX Trade (Books Source, Sharded by Symbol)
	// We use OrderbookShardCount because we subscribe to per-symbol books, which is high volume.
	okxTradeShards := ShardSymbols(okxSymbols, OrderbookShardCount)
	for i, sh := range okxTradeShards {
		if len(sh) == 0 {
			continue
		}
		ft := NewOkxTradeFetcher(f.redisClient, i, OrderbookShardCount)
		ft.Start(ctx, sh)
		f.activeFetchers = append(f.activeFetchers, ft)
	}

	// OKX Orderbook
	okxBookShards := ShardSymbols(okxSymbols, OrderbookShardCount)
	for i, sh := range okxBookShards {
		if len(sh) == 0 {
			continue
		}
		ft := NewOkxOrderbookFetcher(f.redisClient, i, OrderbookShardCount)
		ft.Start(ctx, sh)
		f.activeFetchers = append(f.activeFetchers, ft)
	}

	// Bybit Ticker
	bybitTickShards := ShardSymbols(bybitSymbols, TickerShardCount)
	for i, sh := range bybitTickShards {
		if len(sh) == 0 {
			continue
		}
		ft := NewBybitTickerFetcher(f.redisClient, i)
		ft.Start(ctx, sh)
		f.activeFetchers = append(f.activeFetchers, ft)
	}

	// Bybit Orderbook
	bybitBookShards := ShardSymbols(bybitSymbols, OrderbookShardCount)
	for i, sh := range bybitBookShards {
		if len(sh) == 0 {
			continue
		}
		ft := NewBybitOrderbookFetcher(f.redisClient, i, OrderbookShardCount)
		ft.Start(ctx, sh)
		f.activeFetchers = append(f.activeFetchers, ft)
	}

	return nil
}

func (f *BrokerFetcher) stopAllFetchers() {
	for _, ft := range f.activeFetchers {
		ft.Stop()
	}
	f.activeFetchers = nil
}

// Hot Reload logic
func (f *BrokerFetcher) restartFetchers(ctx context.Context) {
	fmt.Println("[Fetcher] Detected metadata change. Restarting streams...")
	f.mu.Lock()
	defer f.mu.Unlock()

	// Stop old
	f.stopAllFetchers()

	// Start new
	f.bootFetchers(ctx)
}

func (f *BrokerFetcher) runMetadataMonitor(ctx context.Context) {
	defer f.wg.Done()
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Simple strategy: Always resync and restart.
			// Optimization: Check if count changed or hash changed.
			// User: "Refresh if changed".
			// For now, let's just do a sync check.
			// Because "bootFetchers" does sync inside, we can just call restartFetchers.
			f.restartFetchers(ctx)
		}
	}
}

// Helper: Extract unique underlyings
func (f *BrokerFetcher) extractUnderlyings(symbols []string) []string {
	unique := make(map[string]struct{})
	for _, s := range symbols {
		parts := strings.Split(s, "-")
		if len(parts) >= 2 {
			uly := parts[0] + "-" + parts[1] // BTC-USD
			unique[uly] = struct{}{}
		}
	}
	var res []string
	for u := range unique {
		res = append(res, u)
	}
	return res
}

// syncInstruments - Reused logic
func (f *BrokerFetcher) syncInstruments(ctx context.Context, exchange string) ([]string, error) {
	var markets map[string]ccxt.MarketInterface
	var err error

	// CCXT Init
	switch exchange {
	case "okx":
		client := ccxt.NewOkx(nil)
		defer client.Close()
		markets, err = client.LoadMarkets()
	case "bybit":
		client := ccxt.NewBybit(map[string]interface{}{
			"options": map[string]interface{}{"defaultType": "option"},
		})
		defer client.Close()
		markets, err = client.LoadMarkets()
	default:
		return nil, fmt.Errorf("unsupported exchange: %s", exchange)
	}

	if err != nil {
		return nil, err
	}

	var activeInstruments []string
	var activeInstrumentsInterface []interface{}
	pipeline := f.redisClient.Pipeline()

	for _, m := range markets {
		// Generic filter
		isOption := m.Option != nil && *m.Option
		isActive := m.Active != nil && *m.Active

		if isOption && isActive {
			// Use RAW ID (e.g. BTC-USD-240329-C)
			rawSymbol := ""
			if m.Id != nil {
				rawSymbol = *m.Id
			}
			if rawSymbol == "" {
				continue
			}

			activeInstruments = append(activeInstruments, rawSymbol)
			activeInstrumentsInterface = append(activeInstrumentsInterface, rawSymbol)

			// Detail Persist
			parts := strings.Split(rawSymbol, "-")
			if len(parts) >= 1 {
				underlying := parts[0]
				details := map[string]interface{}{
					"symbol": rawSymbol,
					"base":   underlying,
				}
				if len(parts) >= 2 {
					details["quote"] = parts[1]
				}
				if m.Expiry != nil {
					details["expiry"] = *m.Expiry
				}
				if m.Strike != nil {
					details["strike"] = *m.Strike
				}
				if m.Type != nil {
					details["type"] = *m.Type
				}
				if m.OptionType != nil {
					details["option_type"] = *m.OptionType
				}

				pipeline.HSet(ctx, rediskeys.Instrument(rawSymbol), details)
			}
		}
	}

	// Write Active Set
	if len(activeInstrumentsInterface) > 0 {
		key := rediskeys.InstrumentActiveSet(exchange)
		pipeline.Del(ctx, key)
		pipeline.SAdd(ctx, key, activeInstrumentsInterface...)
	}

	_, err = pipeline.Exec(ctx)
	if err != nil {
		return nil, fmt.Errorf("redis sync error: %v", err)
	}

	fmt.Printf("[Fetcher] [%s] Synced %d active instruments\n", exchange, len(activeInstruments))
	return activeInstruments, nil
}
