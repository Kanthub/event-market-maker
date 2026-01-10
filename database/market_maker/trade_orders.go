package market_maker

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type TradeOrders struct {
	Guid            string         `gorm:"primaryKey;column:guid" json:"guid"`
	ParentOrderGuid string         `gorm:"type:varchar(500);not null;unique" json:"parent_order_guid"`
	OptionGuid      string         `gorm:"type:varchar(500);not null;default:'0'" json:"option_guid"`
	Side            string         `gorm:"type:varchar(100);not null;default:'BUY'" json:"side"`
	OrderType       string         `gorm:"type:varchar(50);not null;default:'0'" json:"order_type"`
	Price           string         `gorm:"type:numeric(38,18);not null;default:0" json:"price"`
	Size            string         `gorm:"type:numeric(38,18);not null;default:0" json:"size"`
	Cost            string         `gorm:"type:numeric(38,18);not null;default:0" json:"cost"`
	Fee             string         `gorm:"type:numeric(38,18);not null;default:0" json:"fee"`
	DealedSize      string         `gorm:"type:numeric(38,18);not null;default:0" json:"dealed_size"`
	DealedPrice     string         `gorm:"type:numeric(38,18);not null;default:0" json:"dealed_price"`
	DealedCost      string         `gorm:"type:numeric(38,18);not null;default:0" json:"dealed_cost"`
	DealedFee       string         `gorm:"type:numeric(38,18);not null;default:0" json:"dealed_fee"`
	FeeGap          string         `gorm:"type:numeric(38,18);not null;default:0" json:"fee_gap"`
	PriceGap        string         `gorm:"type:numeric(38,18);not null;default:0" json:"price_gap"`
	Profit          string         `gorm:"type:numeric(38,18);not null;default:0" json:"profit"`
	Status          string         `gorm:"type:varchar(100);not null;default:'created'" json:"status"`
	RequestId       string         `gorm:"type:varchar(128);not null;unique" json:"request_id"`
	Info            map[string]any `gorm:"type:jsonb;not null;default:'{}'::jsonb" json:"info"`
	CreatedAt       time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (TradeOrders) TableName() string {
	return "trade_orders"
}

// BeforeCreate hook to generate UUID
func (t *TradeOrders) BeforeCreate(tx *gorm.DB) error {
	if t.Guid == "" {
		t.Guid = uuid.New().String()
	}
	return nil
}

type TradeOrdersView interface {
	GetByGUID(guid string) (*TradeOrders, error)
	GetByParentOrderGuid(parentOrderGuid string) (*TradeOrders, error)
	GetByRequestId(requestId string) (*TradeOrders, error)
	GetByStatus(status string) ([]*TradeOrders, error)
	GetByOptionGuidAndStatus(optionGuid, status string) ([]*TradeOrders, error)
	GetTradeOrdersList(page, pageSize int, filters map[string]interface{}) ([]*TradeOrders, int64, error)
}

type TradeOrdersDB interface {
	TradeOrdersView

	StoreTradeOrders(tradeOrders *TradeOrders) error
	StoreTradeOrdersBatch(tradeOrders []*TradeOrders) error
	UpdateTradeOrders(guid string, updates map[string]interface{}) error
	DeleteTradeOrders(guid string) error
}

type tradeOrdersDB struct {
	gorm *gorm.DB
}

func NewTradeOrdersDB(db *gorm.DB) TradeOrdersDB {
	return &tradeOrdersDB{gorm: db}
}

func (db *tradeOrdersDB) StoreTradeOrders(tradeOrders *TradeOrders) error {
	if err := db.gorm.Create(tradeOrders).Error; err != nil {
		log.Error("StoreTradeOrders error", "err", err)
		return err
	}
	return nil
}

func (db *tradeOrdersDB) StoreTradeOrdersBatch(tradeOrders []*TradeOrders) error {
	if err := db.gorm.CreateInBatches(tradeOrders, len(tradeOrders)).Error; err != nil {
		log.Error("StoreTradeOrdersBatch error", "err", err)
		return err
	}
	return nil
}

func (db *tradeOrdersDB) GetByGUID(guid string) (*TradeOrders, error) {
	var tradeOrders TradeOrders
	if err := db.gorm.Where("guid = ?", guid).First(&tradeOrders).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &tradeOrders, nil
}

func (db *tradeOrdersDB) GetByParentOrderGuid(parentOrderGuid string) (*TradeOrders, error) {
	var tradeOrders TradeOrders
	if err := db.gorm.Where("parent_order_guid = ?", parentOrderGuid).First(&tradeOrders).Error; err != nil {
		log.Error("GetByParentOrderGuid error", "parent_order_guid", parentOrderGuid, "err", err)
		return nil, err
	}
	return &tradeOrders, nil
}

func (db *tradeOrdersDB) GetByRequestId(requestId string) (*TradeOrders, error) {
	var tradeOrders TradeOrders
	if err := db.gorm.Where("request_id = ?", requestId).First(&tradeOrders).Error; err != nil {
		log.Error("GetByRequestId error", "request_id", requestId, "err", err)
		return nil, err
	}
	return &tradeOrders, nil
}

func (db *tradeOrdersDB) GetByStatus(status string) ([]*TradeOrders, error) {
	var list []*TradeOrders
	if err := db.gorm.Where("status = ?", status).Find(&list).Error; err != nil {
		log.Error("GetByStatus error", "status", status, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *tradeOrdersDB) GetByOptionGuidAndStatus(optionGuid, status string) ([]*TradeOrders, error) {
	var list []*TradeOrders
	if err := db.gorm.Where("option_guid = ? AND status = ?", optionGuid, status).Find(&list).Error; err != nil {
		log.Error("GetByOptionGuidAndStatus error", "option_guid", optionGuid, "status", status, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *tradeOrdersDB) GetTradeOrdersList(page, pageSize int, filters map[string]interface{}) ([]*TradeOrders, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*TradeOrders
	query := db.gorm.Model(&TradeOrders{})

	for key, value := range filters {
		if value == nil || value == "" {
			continue
		}

		query = query.Where(key+" = ?", value)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetTradeOrdersList count error", "err", err)
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("GetTradeOrdersList error", "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *tradeOrdersDB) UpdateTradeOrders(guid string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&TradeOrders{}).Where("guid = ?", guid).Updates(updates).Error; err != nil {
		log.Error("UpdateTradeOrders error", "guid", guid, "err", err)
		return err
	}
	return nil
}

func (db *tradeOrdersDB) DeleteTradeOrders(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&TradeOrders{}).Error; err != nil {
		log.Error("DeleteTradeOrders error", "guid", guid, "err", err)
		return err
	}
	return nil
}
