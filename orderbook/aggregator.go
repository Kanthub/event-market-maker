package orderbook

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"sync"
	"time"

	"github.com/dapplink-labs/event-market-maker/common/rediskeys"
	"github.com/dapplink-labs/event-market-maker/redis"
	"github.com/ethereum/go-ethereum/log"
)

type ControlMessage struct {
	Type        string `json:"type"`
	Exchange    string `json:"exchange"`
	Symbol      string `json:"symbol"`
	Reason      string `json:"reason"`
	BookLastSeq int64  `json:"bookLastSeq"`
	MsgPrevSeq  int64  `json:"msgPrevSeq"`
	MsgSeq      int64  `json:"msgSeq"`
	Ts          int64  `json:"ts"`
}

type Aggregator struct {
	redisClient *redis.Client
	books       map[string]map[string]*Orderbook // exchange -> symbol -> book
	mu          sync.RWMutex

	// Sharded Worker Channels for Serial Processing per Symbol
	workerChans []chan updateJob
	numWorkers  uint32
}

type updateJob struct {
	exchange string
	symbol   string
}

func NewAggregator(redisClient *redis.Client) *Aggregator {
	numWorkers := 8
	ag := &Aggregator{
		redisClient: redisClient,
		books:       make(map[string]map[string]*Orderbook),
		numWorkers:  uint32(numWorkers),
		workerChans: make([]chan updateJob, numWorkers),
	}

	// Initialize Worker Channels
	for i := 0; i < numWorkers; i++ {
		ag.workerChans[i] = make(chan updateJob, 2000)
	}

	return ag
}

func (ag *Aggregator) Start(ctx context.Context) {
	// Start Sharded Workers
	for i := 0; i < int(ag.numWorkers); i++ {
		go ag.worker(ctx, i)
	}

	// Subscribe loops
	go ag.subLoop(ctx, "okx")
	go ag.subLoop(ctx, "bybit")

	log.Info("orderbook aggregator started successfully....")

}

func (ag *Aggregator) subLoop(ctx context.Context, exchange string) {
	channel := rediskeys.InternalRawOrderbookChannel(exchange)
	pubsub := ag.redisClient.Subscribe(ctx, channel)
	defer pubsub.Close()
	ch := pubsub.Channel()

	for {
		select {
		case <-ctx.Done():
			return
		case msg := <-ch:
			if msg == nil {
				continue
			}
			symbol := msg.Payload
			if symbol != "" {
				ag.dispatch(exchange, symbol)
			}
		}
	}
}

func (ag *Aggregator) dispatch(exchange, symbol string) {
	// Hash symbol to ensure same symbol goes to same worker
	h := fnv.New32a()
	h.Write([]byte(symbol))
	shard := h.Sum32() % ag.numWorkers

	select {
	case ag.workerChans[shard] <- updateJob{exchange, symbol}:
	default:
		// Drop if full to prevent blocking the sub loop
		// fmt.Printf("[Aggregator] dropped %s\n", symbol)
	}
}

func (ag *Aggregator) worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			return
		case job := <-ag.workerChans[id]:
			ag.process(ctx, job)
		}
	}
}

func (ag *Aggregator) process(ctx context.Context, job updateJob) {
	key := rediskeys.QuoteOrderbook(job.exchange, job.symbol)
	val, err := ag.redisClient.Get(ctx, key)
	if err != nil {
		return // Missing or Expired
	}

	ag.apply(ctx, job.exchange, job.symbol, []byte(val))
}

func (ag *Aggregator) apply(ctx context.Context, exchange, symbol string, raw []byte) {
	// Get/Create Book
	book := ag.GetOrderbook(exchange, symbol)
	if book == nil {
		book = NewOrderbook()
		ag.setOrderbook(exchange, symbol, book)
	}

	// Lock Book
	book.Mu.Lock()
	defer book.Mu.Unlock()

	var event *ParsedEvent
	var parseErr error

	if exchange == "okx" {
		event, parseErr = ParseOKX(raw)
	} else if exchange == "bybit" {
		event, parseErr = ParseBybit(raw)
	}
	if parseErr != nil || event == nil {
		return
	}

	// Deduplication
	if event.Seq == book.LastSeq && book.Ready {
		return
	}

	// Validate
	var result *ValidationResult
	if exchange == "okx" {
		result = ValidateOKXSeq(event, book.LastSeq, book.Ready)
	} else if exchange == "bybit" {
		result = ValidateBybitSeq(event, book.LastSeq, book.Ready)
	}

	// Handle Validation Fail
	if result != nil {
		if result.Reason == "stale_seq" {
			return
		}
		if result.ShouldResubscribe {
			fmt.Printf("[Aggregator] %s %s Resubscribe: %s\n", exchange, symbol, result.Reason)

			// Prepare Control Message
			msg := ControlMessage{
				Type:        "resubscribe",
				Exchange:    exchange,
				Symbol:      symbol,
				Reason:      result.Reason,
				BookLastSeq: book.LastSeq,
				MsgPrevSeq:  result.PrevSeq,
				MsgSeq:      result.MsgSeq,
				Ts:          time.Now().UnixMilli(),
			}

			// Reset Book
			book.Clear()

			// Async Publish (Non-blocking)
			go func() {
				val, _ := json.Marshal(msg)
				ag.redisClient.Publish(context.Background(), rediskeys.OrderbookControlChannel(exchange), val)
			}()
			return
		}
	}

	// Apply
	if event.Action == "snapshot" {
		// fmt.Printf(
		// 	"[Aggregator] SNAPSHOT OK %s %s bids=%d asks=%d seq=%d\n",
		// 	exchange,
		// 	symbol,
		// 	len(event.Bids),
		// 	len(event.Asks),
		// 	event.Seq,
		// )
		// Explicit deep copy/replacement
		book.Bids = make(map[float64]float64, len(event.Bids))
		for k, v := range event.Bids {
			book.Bids[k] = v
		}
		book.Asks = make(map[float64]float64, len(event.Asks))
		for k, v := range event.Asks {
			book.Asks[k] = v
		}
		book.LastSeq = event.Seq
		book.LastUpdateTs = event.Ts
		book.Ready = true
	} else if event.Action == "update" || event.Action == "delta" {
		// Apply Deltas
		for _, entry := range event.BidsDelta {
			px, sz := entry[0], entry[1]
			if sz == 0 {
				delete(book.Bids, px)
			} else {
				book.Bids[px] = sz
			}
		}
		for _, entry := range event.AsksDelta {
			px, sz := entry[0], entry[1]
			if sz == 0 {
				delete(book.Asks, px)
			} else {
				book.Asks[px] = sz
			}
		}
		book.LastSeq = event.Seq
		book.LastUpdateTs = event.Ts
	}
}

func (ag *Aggregator) GetOrderbook(exchange, symbol string) *Orderbook {
	ag.mu.RLock()
	defer ag.mu.RUnlock()
	if exMap, ok := ag.books[exchange]; ok {
		return exMap[symbol]
	}
	return nil
}

func (ag *Aggregator) setOrderbook(exchange, symbol string, book *Orderbook) {
	ag.mu.Lock()
	defer ag.mu.Unlock()
	if _, ok := ag.books[exchange]; !ok {
		ag.books[exchange] = make(map[string]*Orderbook)
	}
	ag.books[exchange][symbol] = book
}

func (ag *Aggregator) GetBestBidAsk(exchange, symbol string) (bidPx, bidSz, askPx, askSz float64, ok bool) {
	book := ag.GetOrderbook(exchange, symbol)
	if book == nil {
		return 0, 0, 0, 0, false
	}

	book.Mu.RLock()
	defer book.Mu.RUnlock()

	if !book.Ready {
		return 0, 0, 0, 0, false
	}

	bestBid := -1.0
	for px := range book.Bids {
		if px > bestBid {
			bestBid = px
		}
	}
	if bestBid == -1.0 {
		return 0, 0, 0, 0, false
	}

	bestAsk := 1e18
	foundAsk := false
	for px := range book.Asks {
		if px < bestAsk {
			bestAsk = px
			foundAsk = true
		}
	}
	if !foundAsk {
		return 0, 0, 0, 0, false
	}

	return bestBid, book.Bids[bestBid], bestAsk, book.Asks[bestAsk], true
}
