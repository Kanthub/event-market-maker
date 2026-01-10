package market_maker

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type Option struct {
	Guid      string     `gorm:"primaryKey;column:guid" json:"guid"`
	Name      string     `gorm:"type:varchar(100);not null;unique" json:"name"`
	Status    string     `gorm:"type:varchar(100);not null;default:'ACTIVE'" json:"status"`
	CloseAt   *time.Time `gorm:"column:close_at" json:"close_at"`
	CreatedAt time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (Option) TableName() string {
	return "option"
}

// BeforeCreate hook to generate UUID
func (o *Option) BeforeCreate(tx *gorm.DB) error {
	if o.Guid == "" {
		o.Guid = uuid.New().String()
	}
	return nil
}

type OptionView interface {
	GetByGUID(guid string) (*Option, error)
	GetByName(name string) (*Option, error)
	GetByStatus(status string) ([]*Option, error)
	GetOptionList(page, pageSize int, filters map[string]interface{}) ([]*Option, int64, error)
}

type OptionDB interface {
	OptionView

	StoreOption(option *Option) error
	StoreOptions(options []*Option) error
	UpdateOption(guid string, updates map[string]interface{}) error
	DeleteOption(guid string) error
}

type optionDB struct {
	gorm *gorm.DB
}

func NewOptionDB(db *gorm.DB) OptionDB {
	return &optionDB{gorm: db}
}

func (db *optionDB) StoreOption(option *Option) error {
	if err := db.gorm.Create(option).Error; err != nil {
		log.Error("StoreOption error", "err", err)
		return err
	}
	return nil
}

func (db *optionDB) StoreOptions(options []*Option) error {
	if err := db.gorm.CreateInBatches(options, len(options)).Error; err != nil {
		log.Error("StoreOptions error", "err", err)
		return err
	}
	return nil
}

func (db *optionDB) GetByGUID(guid string) (*Option, error) {
	var option Option
	if err := db.gorm.Where("guid = ?", guid).First(&option).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &option, nil
}

func (db *optionDB) GetByName(name string) (*Option, error) {
	var option Option
	if err := db.gorm.Where("name = ?", name).First(&option).Error; err != nil {
		log.Error("GetByName error", "name", name, "err", err)
		return nil, err
	}
	return &option, nil
}

func (db *optionDB) GetByStatus(status string) ([]*Option, error) {
	var list []*Option
	if err := db.gorm.Where("status = ?", status).Find(&list).Error; err != nil {
		log.Error("GetByStatus error", "status", status, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *optionDB) GetOptionList(page, pageSize int, filters map[string]interface{}) ([]*Option, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*Option
	query := db.gorm.Model(&Option{})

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
		log.Error("GetOptionList count error", "err", err)
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("GetOptionList error", "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *optionDB) UpdateOption(guid string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&Option{}).Where("guid = ?", guid).Updates(updates).Error; err != nil {
		log.Error("UpdateOption error", "guid", guid, "err", err)
		return err
	}
	return nil
}

func (db *optionDB) DeleteOption(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&Option{}).Error; err != nil {
		log.Error("DeleteOption error", "guid", guid, "err", err)
		return err
	}
	return nil
}
