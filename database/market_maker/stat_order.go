package market_maker

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type StatOrder struct {
	Guid                string    `gorm:"primaryKey;column:guid" json:"guid"`
	OptionGuid          string    `gorm:"type:uint256;not null;default:0" json:"option_guid"`
	OrderType           string    `gorm:"type:varchar(100);not null;default:'0'" json:"order_type"`
	BuyPrice            string    `gorm:"type:numeric(32,16);not null;default:0" json:"buy_price"`
	SellPrice           string    `gorm:"type:numeric(32,16);not null;default:0" json:"sell_price"`
	BuySize             string    `gorm:"type:numeric(32,16);not null;default:0" json:"buy_size"`
	SellSize            string    `gorm:"type:numeric(32,16);not null;default:0" json:"sell_size"`
	NetSize             string    `gorm:"type:numeric(32,16);not null;default:0" json:"net_size"`
	DealedNormalSize    string    `gorm:"type:numeric(32,16);not null;default:0" json:"dealed_normal_size"`
	DealedAbnormalSize  string    `gorm:"type:numeric(32,16);not null;default:0" json:"dealed_abnormal_size"`
	DealedTotalSize     string    `gorm:"type:numeric(32,16);not null;default:0" json:"dealed_total_size"`
	DealedNormalPrice   string    `gorm:"type:numeric(32,16);not null;default:0" json:"dealed_normal_price"`
	DealedAbnormalPrice string    `gorm:"type:numeric(32,16);not null;default:0" json:"dealed_abnormal_price"`
	DealedTotalPrice    string    `gorm:"type:numeric(32,16);not null;default:0" json:"dealed_total_price"`
	DealedFee           string    `gorm:"type:numeric(32,16);not null;default:0" json:"dealed_fee"`
	CalculatedProfit    string    `gorm:"type:varchar(100);not null;default:'uncalculate'" json:"calculated_profit"`
	CalculatedEffect    string    `gorm:"type:varchar(100);not null;default:'uncalculate'" json:"calculated_effect"`
	CalculatedRisk      string    `gorm:"type:varchar(100);not null;default:'uncalculate'" json:"calculated_risk"`
	FinishedAt          time.Time `gorm:"column:finished_at;not null;default:CURRENT_TIMESTAMP" json:"finished_at"`
	NormalAt            time.Time `gorm:"column:normal_at;not null;default:CURRENT_TIMESTAMP" json:"normal_at"`
	CreatedAt           time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (StatOrder) TableName() string {
	return "stat_order"
}

// BeforeCreate hook to generate UUID
func (s *StatOrder) BeforeCreate(tx *gorm.DB) error {
	if s.Guid == "" {
		s.Guid = uuid.New().String()
	}
	return nil
}

type StatOrderView interface {
	GetByGUID(guid string) (*StatOrder, error)
	GetByOptionGuid(optionGuid string) ([]*StatOrder, error)
	GetByFinishedAtRange(startTime, endTime time.Time) ([]*StatOrder, error)
	GetStatOrderList(page, pageSize int, filters map[string]interface{}) ([]*StatOrder, int64, error)
}

type StatOrderDB interface {
	StatOrderView

	StoreStatOrder(statOrder *StatOrder) error
	StoreStatOrders(statOrders []*StatOrder) error
	UpdateStatOrder(guid string, updates map[string]interface{}) error
	DeleteStatOrder(guid string) error
}

type statOrderDB struct {
	gorm *gorm.DB
}

func NewStatOrderDB(db *gorm.DB) StatOrderDB {
	return &statOrderDB{gorm: db}
}

func (db *statOrderDB) StoreStatOrder(statOrder *StatOrder) error {
	if err := db.gorm.Create(statOrder).Error; err != nil {
		log.Error("StoreStatOrder error", "err", err)
		return err
	}
	return nil
}

func (db *statOrderDB) StoreStatOrders(statOrders []*StatOrder) error {
	if err := db.gorm.CreateInBatches(statOrders, len(statOrders)).Error; err != nil {
		log.Error("StoreStatOrders error", "err", err)
		return err
	}
	return nil
}

func (db *statOrderDB) GetByGUID(guid string) (*StatOrder, error) {
	var statOrder StatOrder
	if err := db.gorm.Where("guid = ?", guid).First(&statOrder).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &statOrder, nil
}

func (db *statOrderDB) GetByOptionGuid(optionGuid string) ([]*StatOrder, error) {
	var list []*StatOrder
	if err := db.gorm.Where("option_guid = ?", optionGuid).Find(&list).Error; err != nil {
		log.Error("GetByOptionGuid error", "option_guid", optionGuid, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *statOrderDB) GetByFinishedAtRange(startTime, endTime time.Time) ([]*StatOrder, error) {
	var list []*StatOrder
	if err := db.gorm.Where("finished_at >= ? AND finished_at <= ?", startTime, endTime).Find(&list).Error; err != nil {
		log.Error("GetByFinishedAtRange error", "start_time", startTime, "end_time", endTime, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *statOrderDB) GetStatOrderList(page, pageSize int, filters map[string]interface{}) ([]*StatOrder, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*StatOrder
	query := db.gorm.Model(&StatOrder{})

	for key, value := range filters {
		if value == nil || value == "" {
			continue
		}

		query = query.Where(key+" = ?", value)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetStatOrderList count error", "err", err)
		return nil, 0, err
	}

	if err := query.Order("finished_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("GetStatOrderList error", "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *statOrderDB) UpdateStatOrder(guid string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&StatOrder{}).Where("guid = ?", guid).Updates(updates).Error; err != nil {
		log.Error("UpdateStatOrder error", "guid", guid, "err", err)
		return err
	}
	return nil
}

func (db *statOrderDB) DeleteStatOrder(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&StatOrder{}).Error; err != nil {
		log.Error("DeleteStatOrder error", "guid", guid, "err", err)
		return err
	}
	return nil
}
