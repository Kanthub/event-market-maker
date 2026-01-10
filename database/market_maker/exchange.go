package market_maker

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type Exchange struct {
	Guid       string         `gorm:"primaryKey;column:guid" json:"guid"`
	Name       string         `gorm:"type:varchar(100);not null;unique" json:"name"`
	Config     map[string]any `gorm:"type:jsonb" json:"config"`
	MarketType int            `gorm:"type:int;not null;default:1" json:"market_type"`
	Status     string         `gorm:"type:varchar(100);not null;default:'ACTIVE'" json:"status"`
	CreatedAt  time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Exchange) TableName() string {
	return "exchange"
}

// BeforeCreate hook to generate UUID
func (e *Exchange) BeforeCreate(tx *gorm.DB) error {
	if e.Guid == "" {
		e.Guid = uuid.New().String()
	}
	return nil
}

type ExchangeView interface {
	GetByGUID(guid string) (*Exchange, error)
	GetByName(name string) (*Exchange, error)
	GetByStatus(status string) ([]*Exchange, error)
	GetExchangeList(page, pageSize int, filters map[string]interface{}) ([]*Exchange, int64, error)
}

type ExchangeDB interface {
	ExchangeView

	StoreExchange(exchange *Exchange) error
	StoreExchanges(exchanges []*Exchange) error
	UpdateExchange(guid string, updates map[string]interface{}) error
	DeleteExchange(guid string) error
}

type exchangeDB struct {
	gorm *gorm.DB
}

func NewExchangeDB(db *gorm.DB) ExchangeDB {
	return &exchangeDB{gorm: db}
}

func (db *exchangeDB) StoreExchange(exchange *Exchange) error {
	if err := db.gorm.Create(exchange).Error; err != nil {
		log.Error("StoreExchange error", "err", err)
		return err
	}
	return nil
}

func (db *exchangeDB) StoreExchanges(exchanges []*Exchange) error {
	if err := db.gorm.CreateInBatches(exchanges, len(exchanges)).Error; err != nil {
		log.Error("StoreExchanges error", "err", err)
		return err
	}
	return nil
}

func (db *exchangeDB) GetByGUID(guid string) (*Exchange, error) {
	var exchange Exchange
	if err := db.gorm.Where("guid = ?", guid).First(&exchange).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &exchange, nil
}

func (db *exchangeDB) GetByName(name string) (*Exchange, error) {
	var exchange Exchange
	if err := db.gorm.Where("name = ?", name).First(&exchange).Error; err != nil {
		log.Error("GetByName error", "name", name, "err", err)
		return nil, err
	}
	return &exchange, nil
}

func (db *exchangeDB) GetByStatus(status string) ([]*Exchange, error) {
	var list []*Exchange
	if err := db.gorm.Where("status = ?", status).Find(&list).Error; err != nil {
		log.Error("GetByStatus error", "status", status, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *exchangeDB) GetExchangeList(page, pageSize int, filters map[string]interface{}) ([]*Exchange, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*Exchange
	query := db.gorm.Model(&Exchange{})

	for key, value := range filters {
		if value == nil || value == "" {
			continue
		}

		switch key {
		case "name":
			query = query.Where("name LIKE ?", "%"+value.(string)+"%")
		default:
			query = query.Where(key+" = ?", value)
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetExchangeList count error", "err", err)
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("GetExchangeList error", "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *exchangeDB) UpdateExchange(guid string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&Exchange{}).Where("guid = ?", guid).Updates(updates).Error; err != nil {
		log.Error("UpdateExchange error", "guid", guid, "err", err)
		return err
	}
	return nil
}

func (db *exchangeDB) DeleteExchange(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&Exchange{}).Error; err != nil {
		log.Error("DeleteExchange error", "guid", guid, "err", err)
		return err
	}
	return nil
}
