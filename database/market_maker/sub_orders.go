package market_maker

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type SubOrders struct {
	Guid            string         `gorm:"primaryKey;column:guid" json:"guid"`
	ParentOrderGuid string         `gorm:"type:varchar(500);not null" json:"parent_order_guid"`
	OptionGuid      string         `gorm:"type:uint256;not null;default:0" json:"option_guid"`
	ExchangeGuid    string         `gorm:"type:varchar(500);not null;default:'0'" json:"exchange_guid"`
	Side            string         `gorm:"type:varchar(100);not null;default:'BUY'" json:"side"`
	OrderType       string         `gorm:"type:varchar(50);not null;default:'0'" json:"order_type"`
	Price           string         `gorm:"type:numeric(38,18);not null;default:0" json:"price"`
	Size            string         `gorm:"type:numeric(38,18);not null;default:0" json:"size"`
	Cost            string         `gorm:"type:numeric(38,18);not null;default:0" json:"cost"`
	Fee             string         `gorm:"type:numeric(38,18);not null;default:0" json:"fee"`
	TradePrice      string         `gorm:"type:numeric(38,18);not null;default:0" json:"trade_price"`
	TradeSize       string         `gorm:"type:numeric(38,18);not null;default:0" json:"trade_size"`
	DealedSize      string         `gorm:"type:numeric(38,18);not null;default:0" json:"dealed_size"`
	DealedPrice     string         `gorm:"type:numeric(38,18);not null;default:0" json:"dealed_price"`
	DealedCost      string         `gorm:"type:numeric(38,18);not null;default:0" json:"dealed_cost"`
	DealedFee       string         `gorm:"type:numeric(38,18);not null;default:0" json:"dealed_fee"`
	Status          string         `gorm:"type:varchar(100);not null;default:'created'" json:"status"`
	ErrorReason     string         `gorm:"type:text;not null;default:''" json:"error_reason"`
	RequestId       string         `gorm:"type:varchar(128);not null;default:''" json:"request_id"`
	RebalanceId     string         `gorm:"type:varchar(128);not null;default:''" json:"rebalance_id"`
	Info            map[string]any `gorm:"type:jsonb;not null;default:'{}'::jsonb" json:"info"`
	RetryTimes      string         `gorm:"type:uint256;not null;default:0" json:"retry_times"`
	Step            string         `gorm:"type:uint256;not null" json:"step"`
	TradeType       *string        `gorm:"type:varchar(64)" json:"trade_type"`
	TradeAmount     *string        `gorm:"type:numeric(38,18)" json:"trade_amount"`
	PolicyClsName   string         `gorm:"type:varchar(128);not null;default:''" json:"policy_cls_name"`
	CreatedAt       time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (SubOrders) TableName() string {
	return "sub_orders"
}

// BeforeCreate hook to generate UUID
func (s *SubOrders) BeforeCreate(tx *gorm.DB) error {
	if s.Guid == "" {
		s.Guid = uuid.New().String()
	}
	return nil
}

type SubOrdersView interface {
	GetByGUID(guid string) (*SubOrders, error)
	GetByParentOrderGuid(parentOrderGuid string) ([]*SubOrders, error)
	GetByStatus(status string) ([]*SubOrders, error)
	GetByStep(step string) ([]*SubOrders, error)
	GetByTradeType(tradeType string) ([]*SubOrders, error)
	GetByExchangeGuidAndStatus(exchangeGuid, status string) ([]*SubOrders, error)
	GetSubOrdersList(page, pageSize int, filters map[string]interface{}) ([]*SubOrders, int64, error)
}

type SubOrdersDB interface {
	SubOrdersView

	StoreSubOrders(subOrders *SubOrders) error
	StoreSubOrdersBatch(subOrders []*SubOrders) error
	UpdateSubOrders(guid string, updates map[string]interface{}) error
	DeleteSubOrders(guid string) error
}

type subOrdersDB struct {
	gorm *gorm.DB
}

func NewSubOrdersDB(db *gorm.DB) SubOrdersDB {
	return &subOrdersDB{gorm: db}
}

func (db *subOrdersDB) StoreSubOrders(subOrders *SubOrders) error {
	if err := db.gorm.Create(subOrders).Error; err != nil {
		log.Error("StoreSubOrders error", "err", err)
		return err
	}
	return nil
}

func (db *subOrdersDB) StoreSubOrdersBatch(subOrders []*SubOrders) error {
	if err := db.gorm.CreateInBatches(subOrders, len(subOrders)).Error; err != nil {
		log.Error("StoreSubOrdersBatch error", "err", err)
		return err
	}
	return nil
}

func (db *subOrdersDB) GetByGUID(guid string) (*SubOrders, error) {
	var subOrders SubOrders
	if err := db.gorm.Where("guid = ?", guid).First(&subOrders).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &subOrders, nil
}

func (db *subOrdersDB) GetByParentOrderGuid(parentOrderGuid string) ([]*SubOrders, error) {
	var list []*SubOrders
	if err := db.gorm.Where("parent_order_guid = ?", parentOrderGuid).Find(&list).Error; err != nil {
		log.Error("GetByParentOrderGuid error", "parent_order_guid", parentOrderGuid, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *subOrdersDB) GetByStatus(status string) ([]*SubOrders, error) {
	var list []*SubOrders
	if err := db.gorm.Where("status = ?", status).Find(&list).Error; err != nil {
		log.Error("GetByStatus error", "status", status, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *subOrdersDB) GetByStep(step string) ([]*SubOrders, error) {
	var list []*SubOrders
	if err := db.gorm.Where("step = ?", step).Find(&list).Error; err != nil {
		log.Error("GetByStep error", "step", step, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *subOrdersDB) GetByTradeType(tradeType string) ([]*SubOrders, error) {
	var list []*SubOrders
	if err := db.gorm.Where("trade_type = ?", tradeType).Find(&list).Error; err != nil {
		log.Error("GetByTradeType error", "trade_type", tradeType, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *subOrdersDB) GetByExchangeGuidAndStatus(exchangeGuid, status string) ([]*SubOrders, error) {
	var list []*SubOrders
	if err := db.gorm.Where("exchange_guid = ? AND status = ?", exchangeGuid, status).Find(&list).Error; err != nil {
		log.Error("GetByExchangeGuidAndStatus error", "exchange_guid", exchangeGuid, "status", status, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *subOrdersDB) GetSubOrdersList(page, pageSize int, filters map[string]interface{}) ([]*SubOrders, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*SubOrders
	query := db.gorm.Model(&SubOrders{})

	for key, value := range filters {
		if value == nil || value == "" {
			continue
		}

		query = query.Where(key+" = ?", value)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetSubOrdersList count error", "err", err)
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("GetSubOrdersList error", "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *subOrdersDB) UpdateSubOrders(guid string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&SubOrders{}).Where("guid = ?", guid).Updates(updates).Error; err != nil {
		log.Error("UpdateSubOrders error", "guid", guid, "err", err)
		return err
	}
	return nil
}

func (db *subOrdersDB) DeleteSubOrders(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&SubOrders{}).Error; err != nil {
		log.Error("DeleteSubOrders error", "guid", guid, "err", err)
		return err
	}
	return nil
}
