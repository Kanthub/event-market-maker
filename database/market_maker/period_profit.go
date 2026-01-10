package market_maker

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type PeriodProfit struct {
	Guid           string    `gorm:"primaryKey;column:guid" json:"guid"`
	PeriodTimeMark string    `gorm:"type:varchar(128);not null;default:''" json:"period_time_mark"`
	OptionGuid     string    `gorm:"type:varchar(500);not null;default:''" json:"option_guid"`
	GainLoss       string    `gorm:"type:decimal(32,16);not null;default:0" json:"gain_loss"`
	ProfitType     string    `gorm:"type:varchar(64);not null;default:'daily'" json:"profit_type"`
	Status         string    `gorm:"type:varchar(64);not null;default:'unconfirmed'" json:"status"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (PeriodProfit) TableName() string {
	return "period_profit"
}

// BeforeCreate hook to generate UUID
func (p *PeriodProfit) BeforeCreate(tx *gorm.DB) error {
	if p.Guid == "" {
		p.Guid = uuid.New().String()
	}
	return nil
}

type PeriodProfitView interface {
	GetByGUID(guid string) (*PeriodProfit, error)
	GetByPeriodTimeMark(periodTimeMark string) ([]*PeriodProfit, error)
	GetByOptionGuid(optionGuid string) ([]*PeriodProfit, error)
	GetPeriodProfitList(page, pageSize int, filters map[string]interface{}) ([]*PeriodProfit, int64, error)
}

type PeriodProfitDB interface {
	PeriodProfitView

	StorePeriodProfit(periodProfit *PeriodProfit) error
	StorePeriodProfits(periodProfits []*PeriodProfit) error
	UpdatePeriodProfit(guid string, updates map[string]interface{}) error
	DeletePeriodProfit(guid string) error
}

type periodProfitDB struct {
	gorm *gorm.DB
}

func NewPeriodProfitDB(db *gorm.DB) PeriodProfitDB {
	return &periodProfitDB{gorm: db}
}

func (db *periodProfitDB) StorePeriodProfit(periodProfit *PeriodProfit) error {
	if err := db.gorm.Create(periodProfit).Error; err != nil {
		log.Error("StorePeriodProfit error", "err", err)
		return err
	}
	return nil
}

func (db *periodProfitDB) StorePeriodProfits(periodProfits []*PeriodProfit) error {
	if err := db.gorm.CreateInBatches(periodProfits, len(periodProfits)).Error; err != nil {
		log.Error("StorePeriodProfits error", "err", err)
		return err
	}
	return nil
}

func (db *periodProfitDB) GetByGUID(guid string) (*PeriodProfit, error) {
	var periodProfit PeriodProfit
	if err := db.gorm.Where("guid = ?", guid).First(&periodProfit).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &periodProfit, nil
}

func (db *periodProfitDB) GetByPeriodTimeMark(periodTimeMark string) ([]*PeriodProfit, error) {
	var list []*PeriodProfit
	if err := db.gorm.Where("period_time_mark = ?", periodTimeMark).Find(&list).Error; err != nil {
		log.Error("GetByPeriodTimeMark error", "period_time_mark", periodTimeMark, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *periodProfitDB) GetByOptionGuid(optionGuid string) ([]*PeriodProfit, error) {
	var list []*PeriodProfit
	if err := db.gorm.Where("option_guid = ?", optionGuid).Find(&list).Error; err != nil {
		log.Error("GetByOptionGuid error", "option_guid", optionGuid, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *periodProfitDB) GetPeriodProfitList(page, pageSize int, filters map[string]interface{}) ([]*PeriodProfit, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*PeriodProfit
	query := db.gorm.Model(&PeriodProfit{})

	for key, value := range filters {
		if value == nil || value == "" {
			continue
		}

		query = query.Where(key+" = ?", value)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetPeriodProfitList count error", "err", err)
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("GetPeriodProfitList error", "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *periodProfitDB) UpdatePeriodProfit(guid string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&PeriodProfit{}).Where("guid = ?", guid).Updates(updates).Error; err != nil {
		log.Error("UpdatePeriodProfit error", "guid", guid, "err", err)
		return err
	}
	return nil
}

func (db *periodProfitDB) DeletePeriodProfit(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&PeriodProfit{}).Error; err != nil {
		log.Error("DeletePeriodProfit error", "guid", guid, "err", err)
		return err
	}
	return nil
}
