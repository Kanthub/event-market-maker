package database

import (
	"context"
	"fmt"
	"os"

	"github.com/pkg/errors"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"path/filepath"

	"github.com/dapplink-labs/event-market-maker/common/retry"
	"github.com/dapplink-labs/event-market-maker/config"
	"github.com/dapplink-labs/event-market-maker/database/backend"
	"github.com/dapplink-labs/event-market-maker/database/market_maker"
)

type DB struct {
	gorm                       *gorm.DB
	BackendAdmin               backend.AdminDB
	BackendAuth                backend.AuthDB
	BackendRole                backend.RoleDB
	BackendRoleAuth            backend.RoleAuthDB
	BackendSysLog              backend.SysLogDB
	MarketMakerExchange        market_maker.ExchangeDB
	MarketMakerOption          market_maker.OptionDB
	MarketMakerSubOption       market_maker.SubOptionDB
	MarketMakerBorder          market_maker.BorderDB
	MarketMakerDustOrders      market_maker.DustOrdersDB
	MarketMakerTradeOrders     market_maker.TradeOrdersDB
	MarketMakerSubOrders       market_maker.SubOrdersDB
	MarketMakerStatOrder       market_maker.StatOrderDB
	MarketMakerFiatSnapshot    market_maker.FiatSnapshotDB
	MarketMakerAssetsDebtSnap  market_maker.AssetsDebtSnapshotsDB
	MarketMakerAssetsDebtDaily market_maker.AssetsDebtDailyDB
	MarketMakerPeriodProfit    market_maker.PeriodProfitDB
	MarketMakerProfitSettle    market_maker.ProfitSettleRecordDB
}

func NewDB(ctx context.Context, dbConfig config.DBConfig) (*DB, error) {
	dsn := fmt.Sprintf("host=%s dbname=%s sslmode=disable", dbConfig.Host, dbConfig.Name)
	if dbConfig.Port != 0 {
		dsn += fmt.Sprintf(" port=%d", dbConfig.Port)
	}
	if dbConfig.User != "" {
		dsn += fmt.Sprintf(" user=%s", dbConfig.User)
	}
	if dbConfig.Password != "" {
		dsn += fmt.Sprintf(" password=%s", dbConfig.Password)
	}

	gormConfig := gorm.Config{
		SkipDefaultTransaction: true,
		CreateBatchSize:        3_000,
	}
	retryStrategy := &retry.ExponentialStrategy{Min: 1000, Max: 20_000, MaxJitter: 250}
	gorms, err := retry.Do[*gorm.DB](context.Background(), 10, retryStrategy, func() (*gorm.DB, error) {
		gorms, err := gorm.Open(postgres.Open(dsn), &gormConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to database: %w", err)
		}
		return gorms, nil
	})

	if err != nil {
		return nil, err
	}

	db := &DB{
		gorm:                       gorms,
		BackendAdmin:               backend.NewAdminDB(gorms),
		BackendAuth:                backend.NewAuthDB(gorms),
		BackendRole:                backend.NewRoleDB(gorms),
		BackendRoleAuth:            backend.NewRoleAuthDB(gorms),
		BackendSysLog:              backend.NewSysLogDB(gorms),
		MarketMakerExchange:        market_maker.NewExchangeDB(gorms),
		MarketMakerOption:          market_maker.NewOptionDB(gorms),
		MarketMakerSubOption:       market_maker.NewSubOptionDB(gorms),
		MarketMakerBorder:          market_maker.NewBorderDB(gorms),
		MarketMakerDustOrders:      market_maker.NewDustOrdersDB(gorms),
		MarketMakerTradeOrders:     market_maker.NewTradeOrdersDB(gorms),
		MarketMakerSubOrders:       market_maker.NewSubOrdersDB(gorms),
		MarketMakerStatOrder:       market_maker.NewStatOrderDB(gorms),
		MarketMakerFiatSnapshot:    market_maker.NewFiatSnapshotDB(gorms),
		MarketMakerAssetsDebtSnap:  market_maker.NewAssetsDebtSnapshotsDB(gorms),
		MarketMakerAssetsDebtDaily: market_maker.NewAssetsDebtDailyDB(gorms),
		MarketMakerPeriodProfit:    market_maker.NewPeriodProfitDB(gorms),
		MarketMakerProfitSettle:    market_maker.NewProfitSettleRecordDB(gorms),
	}
	return db, nil
}

func (db *DB) Transaction(fn func(db *DB) error) error {
	return db.gorm.Transaction(func(tx *gorm.DB) error {
		txDB := &DB{
			gorm:                       tx,
			BackendAdmin:               backend.NewAdminDB(tx),
			BackendAuth:                backend.NewAuthDB(tx),
			BackendRole:                backend.NewRoleDB(tx),
			BackendRoleAuth:            backend.NewRoleAuthDB(tx),
			BackendSysLog:              backend.NewSysLogDB(tx),
			MarketMakerExchange:        market_maker.NewExchangeDB(tx),
			MarketMakerOption:          market_maker.NewOptionDB(tx),
			MarketMakerSubOption:       market_maker.NewSubOptionDB(tx),
			MarketMakerBorder:          market_maker.NewBorderDB(tx),
			MarketMakerDustOrders:      market_maker.NewDustOrdersDB(tx),
			MarketMakerTradeOrders:     market_maker.NewTradeOrdersDB(tx),
			MarketMakerSubOrders:       market_maker.NewSubOrdersDB(tx),
			MarketMakerStatOrder:       market_maker.NewStatOrderDB(tx),
			MarketMakerFiatSnapshot:    market_maker.NewFiatSnapshotDB(tx),
			MarketMakerAssetsDebtSnap:  market_maker.NewAssetsDebtSnapshotsDB(tx),
			MarketMakerAssetsDebtDaily: market_maker.NewAssetsDebtDailyDB(tx),
			MarketMakerPeriodProfit:    market_maker.NewPeriodProfitDB(tx),
			MarketMakerProfitSettle:    market_maker.NewProfitSettleRecordDB(tx),
		}
		return fn(txDB)
	})
}

func (db *DB) Exec(sql string, values ...interface{}) *gorm.DB {
	return db.gorm.Exec(sql, values...)
}

func (db *DB) Close() error {
	sql, err := db.gorm.DB()
	if err != nil {
		return err
	}
	return sql.Close()
}

func (db *DB) ExecuteSQLMigration(migrationsFolder string) error {
	err := filepath.Walk(migrationsFolder, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return errors.Wrap(err, fmt.Sprintf("Failed to process migration file: %s", path))
		}
		if info.IsDir() {
			return nil
		}
		fileContent, readErr := os.ReadFile(path)
		if readErr != nil {
			return errors.Wrap(readErr, fmt.Sprintf("Error reading SQL file: %s", path))
		}

		execErr := db.gorm.Exec(string(fileContent)).Error
		if execErr != nil {
			return errors.Wrap(execErr, fmt.Sprintf("Error executing SQL script: %s", path))
		}
		return nil
	})
	return err
}
