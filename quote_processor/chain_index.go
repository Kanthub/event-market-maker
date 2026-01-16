package quote_processor

import (
	"context"

	"github.com/dapplink-labs/event-market-maker/common/rediskeys"
	goredis "github.com/redis/go-redis/v9"
)

// ChainIndexer maintains the ZSETs for Option Chains
type ChainIndexer struct{}

func (ci *ChainIndexer) PipelineUpdateChain(ctx context.Context, pipe goredis.Pipeliner, q *QuoteData) {
	// Key: quote:chain:call:<exchange>:<underlying>:<expiry>
	// Score: Strike
	// Member: Symbol

	var key string
	switch q.Type {
	case "call":
		key = rediskeys.QuoteChainCall(q.Exchange, q.Underlying, q.Expiry)
	case "put":
		key = rediskeys.QuoteChainPut(q.Exchange, q.Underlying, q.Expiry)
	default:
		return
	}

	pipe.ZAdd(ctx, key, goredis.Z{
		Score:  q.Strike,
		Member: q.Symbol,
	})
}
