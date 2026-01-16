package orderbook

import "sync"

type Orderbook struct {
	Bids         map[float64]float64
	Asks         map[float64]float64
	LastSeq      int64
	Ready        bool
	LastUpdateTs int64
	Mu           sync.RWMutex
}

func NewOrderbook() *Orderbook {
	return &Orderbook{
		Bids: make(map[float64]float64),
		Asks: make(map[float64]float64),
	}
}

func (b *Orderbook) Clear() {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	b.Bids = make(map[float64]float64)
	b.Asks = make(map[float64]float64)
	b.Ready = false
	b.LastSeq = 0
}

func (b *Orderbook) SetSnapshot(bids, asks map[float64]float64, seq int64, ts int64) {
	b.Mu.Lock()
	defer b.Mu.Unlock()
	b.Bids = bids
	b.Asks = asks
	b.LastSeq = seq
	b.LastUpdateTs = ts
	b.Ready = true
}

func (b *Orderbook) Update(bids, asks [][2]float64, seq int64, ts int64) {
	b.Mu.Lock()
	defer b.Mu.Unlock()

	for _, entry := range bids {
		price, size := entry[0], entry[1]
		if size == 0 {
			delete(b.Bids, price)
		} else {
			b.Bids[price] = size
		}
	}

	for _, entry := range asks {
		price, size := entry[0], entry[1]
		if size == 0 {
			delete(b.Asks, price)
		} else {
			b.Asks[price] = size
		}
	}

	b.LastSeq = seq
	b.LastUpdateTs = ts
}
