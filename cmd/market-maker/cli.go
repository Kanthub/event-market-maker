package main

import (
	"context"

	"github.com/dapplink-labs/event-market-maker/services/api"

	"github.com/ethereum/go-ethereum/log"
	"github.com/urfave/cli/v2"

	"github.com/dapplink-labs/event-market-maker/common/cliapp"
	"github.com/dapplink-labs/event-market-maker/common/opio"
	"github.com/dapplink-labs/event-market-maker/config"
	"github.com/dapplink-labs/event-market-maker/database"

	"github.com/dapplink-labs/event-market-maker/crawler"
	"github.com/dapplink-labs/event-market-maker/orderbook"
	"github.com/dapplink-labs/event-market-maker/quote_processor"
	"github.com/dapplink-labs/event-market-maker/redis"
)

var (
	ConfigFlag = &cli.StringFlag{
		Name:    "config",
		Value:   "./event-market-maker.local.yaml",
		Aliases: []string{"c"},
		Usage:   "path to config file",
		EnvVars: []string{"MARKET_MAKER_CONFIG"},
	}
	MigrationsFlag = &cli.StringFlag{
		Name:    "migrations-dir",
		Value:   "./migrations",
		Usage:   "path to migrations folder",
		EnvVars: []string{"MARKET_MAKER_MIGRATIONS_DIR"},
	}
)

func runMigrations(ctx *cli.Context) error {
	ctx.Context = opio.CancelOnInterrupt(ctx.Context)
	log.Info("running migrations...")
	cfg, err := config.New(ctx.String(ConfigFlag.Name))
	if err != nil {
		log.Error("failed to load config", "err", err)
		return err
	}
	db, err := database.NewDB(ctx.Context, cfg.MasterDB)
	if err != nil {
		log.Error("failed to connect to database", "err", err)
		return err
	}
	defer func(db *database.DB) {
		err := db.Close()
		if err != nil {
			log.Error("fail to close database", "err", err)
		}
	}(db)
	return db.ExecuteSQLMigration(cfg.Migrations)
}

func runMarketMaker(ctx *cli.Context, shutdown context.CancelCauseFunc) (cliapp.Lifecycle, error) {
	return nil, nil
}

func runApi(ctx *cli.Context, _ context.CancelCauseFunc) (cliapp.Lifecycle, error) {
	log.Info("running api...")
	cfg, err := config.New(ctx.String(ConfigFlag.Name))
	if err != nil {
		log.Error("failed to load config", "err", err)
		return nil, err
	}
	return api.NewApi(ctx.Context, cfg)
}

func runFetcher(ctx *cli.Context, _ context.CancelCauseFunc) (cliapp.Lifecycle, error) {
	log.Info("running option chain fetcher and orderbook aggregator...")

	cfg, err := config.New(ctx.String(ConfigFlag.Name))
	if err != nil {
		log.Error("failed to load config", "err", err)
		return nil, err
	}

	redisClient, err := redis.New(redis.Config(cfg.RedisConfig))
	if err != nil {
		log.Error("failed to connect to redis", "err", err)
		return nil, err
	}

	fetcher := crawler.NewBrokerFetcher(redisClient)

	aggregator := orderbook.NewAggregator(redisClient)

	return &crawler.FetcherWithAggregator{
		Fetcher:    fetcher,
		Aggregator: aggregator,
	}, nil
}

func runProcessor(ctx *cli.Context, _ context.CancelCauseFunc) (cliapp.Lifecycle, error) {
	log.Info("running quote processor...")

	cfg, err := config.New(ctx.String(ConfigFlag.Name))
	if err != nil {
		log.Error("failed to load config", "err", err)
		return nil, err
	}

	redisClient, err := redis.New(redis.Config(cfg.RedisConfig))
	if err != nil {
		log.Error("failed to connect to redis", "err", err)
		return nil, err
	}

	processor := quote_processor.NewQuoteProcessor(redisClient)

	return processor, nil
}

func NewCli() *cli.App {
	flags := []cli.Flag{ConfigFlag}
	migrationFlags := []cli.Flag{MigrationsFlag, ConfigFlag}
	return &cli.App{
		Version:              "0.0.1",
		Description:          "An Services For Market Maker",
		EnableBashCompletion: true,
		Commands: []*cli.Command{
			{
				Name:        "api",
				Flags:       flags,
				Description: "Run market maker http api service",
				Action:      cliapp.LifecycleCmd(runApi),
			},
			{
				Name:        "market",
				Flags:       flags,
				Description: "Run market maker node task",
				Action:      cliapp.LifecycleCmd(runMarketMaker),
			},
			{
				Name:        "migrate",
				Flags:       migrationFlags,
				Description: "Run market maker database migrations",
				Action:      runMigrations,
			},
			{
				Name:        "fetcher",
				Flags:       flags,
				Description: "Run option chain data fetcher (collects full chain ticker from exchanges to Redis)",
				Action:      cliapp.LifecycleCmd(runFetcher),
			},
			{
				Name:        "processor",
				Flags:       flags,
				Description: "Run quote processor (processes raw tickers into structured data for serving)",
				Action:      cliapp.LifecycleCmd(runProcessor),
			},
			{
				Name:        "version",
				Description: "Show market maker services project version",
				Action: func(ctx *cli.Context) error {
					cli.ShowVersion(ctx)
					return nil
				},
			},
		},
	}
}
