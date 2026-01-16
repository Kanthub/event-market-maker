package quote_processor

import (
	"context"

	"github.com/dapplink-labs/event-market-maker/common/rediskeys"
	goredis "github.com/redis/go-redis/v9"
)

// RankingIndexer maintains Top Lists
type RankingIndexer struct{}

func (ri *RankingIndexer) PipelineUpdateRanking(ctx context.Context, pipe goredis.Pipeliner, q *QuoteData) {
	isTrade := q.DataType == "trade" || q.DataType == "orderbook"

	// OI Top
	// If Trade Data: Allow 0 (Clear State)
	// If Risk Data: Only if > 0 (No Overwrite)
	if isTrade || q.OI > 0 {
		oiKey := rediskeys.QuoteOITop(q.Exchange, q.Underlying)
		pipe.ZAdd(ctx, oiKey, goredis.Z{
			Score:  q.OI,
			Member: q.Symbol,
		})
	}

	// Volume Top
	if isTrade || q.Volume > 0 {
		volKey := rediskeys.QuoteVolumeTop(q.Exchange, q.Underlying)
		pipe.ZAdd(ctx, volKey, goredis.Z{
			Score:  q.Volume,
			Member: q.Symbol,
		})
	}
}
