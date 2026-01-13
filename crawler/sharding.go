package crawler

// ShardSymbols distributes a list of symbols into N slices (shards).
// Used to split subscriptions across multiple WebSocket connections.
func ShardSymbols(symbols []string, shardCount int) [][]string {
	if shardCount <= 0 {
		shardCount = 1
	}
	if len(symbols) == 0 {
		return make([][]string, shardCount) // return empty shards
	}

	shards := make([][]string, shardCount)
	for i, s := range symbols {
		idx := i % shardCount
		shards[idx] = append(shards[idx], s)
	}
	return shards
}
