package market_maker

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type SubOption struct {
	Guid              string     `gorm:"primaryKey;column:guid" json:"guid"`
	ParentOptionGuid  string     `gorm:"type:varchar(500);not null" json:"parent_option_guid"`
	Name              string     `gorm:"type:varchar(100);not null;unique" json:"name"`
	FeeRate           float64    `gorm:"type:numeric(16,8);not null;default:0" json:"fee_rate"`
	MinOrderAmount    float64    `gorm:"type:numeric(16,8);not null;default:0" json:"min_order_amount"`
	MiddleOrderAmount *float64   `gorm:"type:numeric(16,8)" json:"middle_order_amount"`
	MaxOrderAmount    float64    `gorm:"type:numeric(16,8);not null;default:100000" json:"max_order_amount"`
	Status            string     `gorm:"type:varchar(100);not null;default:'ACTIVE'" json:"status"`
	CloseAt           *time.Time `gorm:"column:close_at" json:"close_at"`
	Category          int        `gorm:"type:int;not null;default:1" json:"category"`
	CreatedAt         time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (SubOption) TableName() string {
	return "sub_option"
}

// BeforeCreate hook to generate UUID
func (s *SubOption) BeforeCreate(tx *gorm.DB) error {
	if s.Guid == "" {
		s.Guid = uuid.New().String()
	}
	return nil
}

type SubOptionView interface {
	GetByGUID(guid string) (*SubOption, error)
	GetByName(name string) (*SubOption, error)
	GetByParentOptionGuid(parentOptionGuid string) ([]*SubOption, error)
	GetByStatus(status string) ([]*SubOption, error)
	GetSubOptionList(page, pageSize int, filters map[string]interface{}) ([]*SubOption, int64, error)
}

type SubOptionDB interface {
	SubOptionView

	StoreSubOption(subOption *SubOption) error
	StoreSubOptions(subOptions []*SubOption) error
	UpdateSubOption(guid string, updates map[string]interface{}) error
	DeleteSubOption(guid string) error
}

type subOptionDB struct {
	gorm *gorm.DB
}

func NewSubOptionDB(db *gorm.DB) SubOptionDB {
	return &subOptionDB{gorm: db}
}

func (db *subOptionDB) StoreSubOption(subOption *SubOption) error {
	if err := db.gorm.Create(subOption).Error; err != nil {
		log.Error("StoreSubOption error", "err", err)
		return err
	}
	return nil
}

func (db *subOptionDB) StoreSubOptions(subOptions []*SubOption) error {
	if err := db.gorm.CreateInBatches(subOptions, len(subOptions)).Error; err != nil {
		log.Error("StoreSubOptions error", "err", err)
		return err
	}
	return nil
}

func (db *subOptionDB) GetByGUID(guid string) (*SubOption, error) {
	var subOption SubOption
	if err := db.gorm.Where("guid = ?", guid).First(&subOption).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &subOption, nil
}

func (db *subOptionDB) GetByName(name string) (*SubOption, error) {
	var subOption SubOption
	if err := db.gorm.Where("name = ?", name).First(&subOption).Error; err != nil {
		log.Error("GetByName error", "name", name, "err", err)
		return nil, err
	}
	return &subOption, nil
}

func (db *subOptionDB) GetByParentOptionGuid(parentOptionGuid string) ([]*SubOption, error) {
	var list []*SubOption
	if err := db.gorm.Where("parent_option_guid = ?", parentOptionGuid).Find(&list).Error; err != nil {
		log.Error("GetByParentOptionGuid error", "parent_option_guid", parentOptionGuid, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *subOptionDB) GetByStatus(status string) ([]*SubOption, error) {
	var list []*SubOption
	if err := db.gorm.Where("status = ?", status).Find(&list).Error; err != nil {
		log.Error("GetByStatus error", "status", status, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *subOptionDB) GetSubOptionList(page, pageSize int, filters map[string]interface{}) ([]*SubOption, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*SubOption
	query := db.gorm.Model(&SubOption{})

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
		log.Error("GetSubOptionList count error", "err", err)
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("GetSubOptionList error", "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *subOptionDB) UpdateSubOption(guid string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&SubOption{}).Where("guid = ?", guid).Updates(updates).Error; err != nil {
		log.Error("UpdateSubOption error", "guid", guid, "err", err)
		return err
	}
	return nil
}

func (db *subOptionDB) DeleteSubOption(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&SubOption{}).Error; err != nil {
		log.Error("DeleteSubOption error", "guid", guid, "err", err)
		return err
	}
	return nil
}
