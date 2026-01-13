package event_market_maker

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/ethereum/go-ethereum/log"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/dapplink-labs/event-market-maker/common/httputil"
	"github.com/dapplink-labs/event-market-maker/config"
	"github.com/dapplink-labs/event-market-maker/database"
	"github.com/dapplink-labs/event-market-maker/metrics"
	"github.com/dapplink-labs/event-market-maker/policies"
	"github.com/dapplink-labs/event-market-maker/redis"
)

type MarkerMaker struct {
	DB                  *database.DB
	Redis               *redis.Client
	metricsServer       *httputil.HTTPServer
	metricsRegistry     *prometheus.Registry
	marketMakerMetrics  *metrics.MarketMakerMetrics
	marketMakerPolicies *policies.MarketMakerPolicies
	shutdown            context.CancelCauseFunc
	stopped             atomic.Bool
	chainIdList         []uint64
}

func NewMarkerMaker(ctx context.Context, cfg *config.Config, shutdown context.CancelCauseFunc) (*MarkerMaker, error) {
	log.Info("New event market maker services start️ 🕖")

	metricsRegistry := metrics.NewRegistry()

	marketMakerMetrics := metrics.NewMarketMakerMetrics(metricsRegistry, "market-maker")

	out := &MarkerMaker{
		metricsRegistry:    metricsRegistry,
		marketMakerMetrics: marketMakerMetrics,
		shutdown:           shutdown,
	}
	if err := out.initFromConfig(ctx, cfg); err != nil {
		return nil, errors.Join(err, out.Stop(ctx))
	}

	log.Info("New market maker services success🏅️")
	return out, nil
}

func (as *MarkerMaker) Start(ctx context.Context) error {
	err := as.marketMakerPolicies.Start()
	if err != nil {
		log.Error("start market maker fail", "err", err)
		return err
	}
	return nil
}

func (as *MarkerMaker) Stop(ctx context.Context) error {
	var result error
	if as.DB != nil {
		if err := as.DB.Close(); err != nil {
			result = errors.Join(result, fmt.Errorf("failed to close DB: %w", err))
		}
	}

	if as.metricsServer != nil {
		if err := as.metricsServer.Close(); err != nil {
			result = errors.Join(result, fmt.Errorf("failed to close metrics server: %w", err))
		}
	}
	as.stopped.Store(true)

	log.Info("event market maker services stopped")

	return result
}

func (as *MarkerMaker) Stopped() bool {
	return as.stopped.Load()
}

func (as *MarkerMaker) initFromConfig(ctx context.Context, cfg *config.Config) error {
	if err := as.initDB(ctx, cfg.MasterDB); err != nil {
		return fmt.Errorf("failed to init DB: %w", err)
	}

	if err := as.initMarketMakerPolicies(cfg); err != nil {
		return fmt.Errorf("failed to init relayer processor: %w", err)
	}

	err := as.startMetricsServer(cfg.MetricsServer)
	if err != nil {
		log.Error("start metrics server fail", "err", err)
		return err
	}

	if err := as.initRedis(ctx, cfg.RedisConfig); err != nil {
		return fmt.Errorf("failed to init redis: %w", err)
	}
	return nil
}

func (as *MarkerMaker) initDB(ctx context.Context, cfg config.DBConfig) error {
	db, err := database.NewDB(ctx, cfg)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	as.DB = db
	log.Info("Init database success")
	return nil
}

func (as *MarkerMaker) startMetricsServer(cfg config.ServerConfig) error {
	srv, err := metrics.StartServer(as.metricsRegistry, cfg.Host, cfg.Port)
	if err != nil {
		return fmt.Errorf("metrics server failed to start: %w", err)
	}
	as.metricsServer = srv
	log.Info("metrics server started", "port", cfg.Port, "addr", srv.Addr())
	return nil
}

func (as *MarkerMaker) initRedis(ctx context.Context, cfg config.RedisConfig) error {
	redisClient, err := redis.New(redis.Config{
		Address:  cfg.Address,
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to redis: %w", err)
	}
	as.Redis = redisClient
	log.Info("Init redis success")
	return nil
}

func (as *MarkerMaker) initMarketMakerPolicies(config *config.Config) error {
	marketMakerPolicies, err := policies.NewMarketMakerPolicies(as.DB, as.marketMakerMetrics, as.shutdown)
	if err != nil {
		log.Error("new Market Maker fail", "err", err)
		return err
	}
	as.marketMakerPolicies = marketMakerPolicies
	return nil
}
