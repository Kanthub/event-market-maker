package policies

import (
	"context"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/log"

	"github.com/dapplink-labs/event-market-maker/common/tasks"
	"github.com/dapplink-labs/event-market-maker/database"
	"github.com/dapplink-labs/event-market-maker/metrics"
	"github.com/dapplink-labs/event-market-maker/services/websocket"
)

type MarketMakerPolicies struct {
	LoopInterval        time.Duration
	db                  *database.DB
	MarketMarketMetrics *metrics.MarketMakerMetrics
	resourceCtx         context.Context
	resourceCancel      context.CancelFunc
	tasks               tasks.Group
	wsHub               *websocket.Hub
}

func NewMarketMakerPolicies(db *database.DB, MarketMarketMetrics *metrics.MarketMakerMetrics, shutdown context.CancelCauseFunc) (*MarketMakerPolicies, error) {
	resCtx, resCancel := context.WithCancel(context.Background())
	return &MarketMakerPolicies{
		db:                  db,
		resourceCtx:         resCtx,
		resourceCancel:      resCancel,
		MarketMarketMetrics: MarketMarketMetrics,
		tasks: tasks.Group{HandleCrit: func(err error) {
			shutdown(fmt.Errorf("critical error in worker handle processor: %w", err))
		}},
	}, nil
}

func (sh *MarketMakerPolicies) Close() error {
	sh.resourceCancel()
	return sh.tasks.Wait()
}

func (sh *MarketMakerPolicies) Start() error {
	workerTicker := time.NewTicker(time.Second * 5)
	sh.tasks.Go(func() error {
		for range workerTicker.C {
			log.Info("==========start handle==========")
		}
		return nil
	})

	sh.tasks.Go(func() error {
		for range workerTicker.C {
			log.Info("==========start handle==========")
		}
		return nil
	})
	return nil
}
