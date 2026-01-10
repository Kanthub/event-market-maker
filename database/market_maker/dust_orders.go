package market_maker

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type DustOrders struct {
	Guid       string         `gorm:"primaryKey;column:guid" json:"guid"`
	BorderGuid string         `gorm:"type:varchar(500);not null;unique" json:"border_guid"`
	OptionGuid string         `gorm:"type:varchar(500);not null;default:'0'" json:"option_guid"`
	Side       string         `gorm:"type:varchar(100);not null;default:'BUY'" json:"side"`
	Size       string         `gorm:"type:numeric(38,18);not null;default:0" json:"size"`
	Status     string         `gorm:"type:varchar(100);not null;default:'PENDING'" json:"status"`
	Info       map[string]any `gorm:"type:jsonb;not null;default:'{}'::jsonb" json:"info"`
	CreatedAt  time.Time      `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time      `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (DustOrders) TableName() string {
	return "dust_orders"
}

// BeforeCreate hook to generate UUID
func (d *DustOrders) BeforeCreate(tx *gorm.DB) error {
	if d.Guid == "" {
		d.Guid = uuid.New().String()
	}
	return nil
}

type DustOrdersView interface {
	GetByGUID(guid string) (*DustOrders, error)
	GetByBorderGuid(borderGuid string) (*DustOrders, error)
	GetByStatus(status string) ([]*DustOrders, error)
	GetDustOrdersList(page, pageSize int, filters map[string]interface{}) ([]*DustOrders, int64, error)
}

type DustOrdersDB interface {
	DustOrdersView

	StoreDustOrders(dustOrders *DustOrders) error
	StoreDustOrdersBatch(dustOrders []*DustOrders) error
	UpdateDustOrders(guid string, updates map[string]interface{}) error
	DeleteDustOrders(guid string) error
}

type dustOrdersDB struct {
	gorm *gorm.DB
}

func NewDustOrdersDB(db *gorm.DB) DustOrdersDB {
	return &dustOrdersDB{gorm: db}
}

func (db *dustOrdersDB) StoreDustOrders(dustOrders *DustOrders) error {
	if err := db.gorm.Create(dustOrders).Error; err != nil {
		log.Error("StoreDustOrders error", "err", err)
		return err
	}
	return nil
}

func (db *dustOrdersDB) StoreDustOrdersBatch(dustOrders []*DustOrders) error {
	if err := db.gorm.CreateInBatches(dustOrders, len(dustOrders)).Error; err != nil {
		log.Error("StoreDustOrdersBatch error", "err", err)
		return err
	}
	return nil
}

func (db *dustOrdersDB) GetByGUID(guid string) (*DustOrders, error) {
	var dustOrders DustOrders
	if err := db.gorm.Where("guid = ?", guid).First(&dustOrders).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &dustOrders, nil
}

func (db *dustOrdersDB) GetByBorderGuid(borderGuid string) (*DustOrders, error) {
	var dustOrders DustOrders
	if err := db.gorm.Where("border_guid = ?", borderGuid).First(&dustOrders).Error; err != nil {
		log.Error("GetByBorderGuid error", "border_guid", borderGuid, "err", err)
		return nil, err
	}
	return &dustOrders, nil
}

func (db *dustOrdersDB) GetByStatus(status string) ([]*DustOrders, error) {
	var list []*DustOrders
	if err := db.gorm.Where("status = ?", status).Find(&list).Error; err != nil {
		log.Error("GetByStatus error", "status", status, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *dustOrdersDB) GetDustOrdersList(page, pageSize int, filters map[string]interface{}) ([]*DustOrders, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*DustOrders
	query := db.gorm.Model(&DustOrders{})

	for key, value := range filters {
		if value == nil || value == "" {
			continue
		}

		query = query.Where(key+" = ?", value)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetDustOrdersList count error", "err", err)
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("GetDustOrdersList error", "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *dustOrdersDB) UpdateDustOrders(guid string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&DustOrders{}).Where("guid = ?", guid).Updates(updates).Error; err != nil {
		log.Error("UpdateDustOrders error", "guid", guid, "err", err)
		return err
	}
	return nil
}

func (db *dustOrdersDB) DeleteDustOrders(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&DustOrders{}).Error; err != nil {
		log.Error("DeleteDustOrders error", "guid", guid, "err", err)
		return err
	}
	return nil
}
