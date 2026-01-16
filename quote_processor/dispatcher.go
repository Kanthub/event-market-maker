package quote_processor

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/dapplink-labs/event-market-maker/redis"
)

type Dispatcher struct {
	redisClient *redis.Client

	// Processors
	okx   *OkxProcessor
	bybit *BybitProcessor

	// Indexers
	viewBuilder *ViewBuilder
	chainIndex  *ChainIndexer
	rankIndex   *RankingIndexer
}

func NewDispatcher(redisClient *redis.Client) *Dispatcher {
	return &Dispatcher{
		redisClient: redisClient,
		okx:         &OkxProcessor{},
		bybit:       &BybitProcessor{},
		viewBuilder: &ViewBuilder{},
		chainIndex:  &ChainIndexer{},
		rankIndex:   &RankingIndexer{},
	}
}

func (d *Dispatcher) ProcessMessage(ctx context.Context, exchange, dataType, payloadStr string) {
	// 1. Recover Logic
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("[Dispatcher] Panic recovered: %v\n", r)
		}
	}()

	var payloadBytes []byte

	// 2. Handle Payload (Strict Key Protocol)
	// The payload MUST be the snapshot key itself (if it starts with quote:fullchain:snapshot)
	// OR it is raw JSON (legacy/fallback, though fetchers are updated).
	// We explicitly DROP "u" support to prevent ambiguity.

	if strings.HasPrefix(payloadStr, "quote:fullchain:snapshot:") {
		// Payload IS the snapshot key (e.g., okx:risk / okx:trade)
		val, err := d.redisClient.Get(ctx, payloadStr)
		if err != nil || val == "" {
			// fmt.Printf("[Dispatcher] [%s] Warning: Direct snapshot key %s missing or empty (err=%v)\n", exchange, payloadStr, err)
			return
		}
		payloadBytes = []byte(val)

	} else if payloadStr == "u" {
		// STRICT BLOCK: "u" is potentially dangerous/ambiguous now.
		// We log warning and Ignore.
		// fmt.Printf("[Dispatcher] [%s] Warning: Received deprecated 'u' signal. Ignored.\n", exchange)
		return

	} else {
		// Raw JSON Payload
		payloadBytes = []byte(payloadStr)
	}

	// 3. Unmarshal Wrapper
	var rawData RawQuoteData
	if err := json.Unmarshal(payloadBytes, &rawData); err != nil {
		fmt.Printf("[Dispatcher] [%s] Unmarshal error: %v\n", exchange, err)
		return
	}

	// Validation
	if len(rawData.Data) == 0 {
		fmt.Printf("[Dispatcher] [%s] Warning: Received empty data payload\n", exchange)
		return
	}

	// 4. Parse specific exchange data
	var quotes []*QuoteData
	var err error

	switch exchange {
	case "okx":
		quotes, err = d.okx.Parse(rawData.Data, rawData.ExchangeTsMs, rawData.DataType)
	case "bybit":
		quotes, err = d.bybit.Parse(rawData.Data, rawData.ExchangeTsMs, rawData.DataType)
	}

	if err != nil {
		fmt.Printf("[Dispatcher] [%s] Parse Error: %v\n", exchange, err)
		return
	}

	if len(quotes) == 0 {
		// Debug log for zero symbols
		// fmt.Printf("[Dispatcher] [%s] Parsed 0 symbols\n", exchange)
		return
	}

	// 5. Pipeline Write
	d.pipelineWrite(ctx, exchange, quotes, rawData.ExchangeTsMs)
}

func (d *Dispatcher) pipelineWrite(ctx context.Context, exchange string, quotes []*QuoteData, ts int64) {
	// 1. View Builder (Read-Merge-Write 3-Stage Workflow)
	// This ensures QuoteView JSON always reflects the full state of the Hash.
	// Returns the fully merged quotes (including fields not in the original snapshot).
	mergedQuotes := d.viewBuilder.UpdateQuotes(ctx, d.redisClient, quotes)

	if len(mergedQuotes) == 0 {
		return
	}

	// 2. Indexers Pipeline (Write Only)
	// ChainIndex and RankIndex simply consume the Merged Quotes.
	pipeline := d.redisClient.Pipeline()

	count := 0
	for _, q := range mergedQuotes {
		if q == nil {
			continue
		}

		d.chainIndex.PipelineUpdateChain(ctx, pipeline, q)
		d.rankIndex.PipelineUpdateRanking(ctx, pipeline, q)
		count++
	}

	if count > 0 {
		_, err := pipeline.Exec(ctx)
		if err != nil {
			fmt.Printf("[Dispatcher] [%s] Indexer Pipeline Exec Error: %v\n", exchange, err)
		} else {
			// Success log
			latency := time.Now().UnixMilli() - ts
			if count > 10 || latency > 500 {
				fmt.Printf("[Dispatcher] [%s] Processed %d symbols (Latency: %d ms)\n", exchange, len(quotes), latency)
			}
		}
	}
}
