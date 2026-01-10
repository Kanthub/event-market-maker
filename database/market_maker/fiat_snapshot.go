package market_maker

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type FiatSnapshot struct {
	Guid              string    `gorm:"primaryKey;column:guid" json:"guid"`
	Period            string    `gorm:"type:uint256;not null" json:"period"`
	FeeIn             string    `gorm:"type:numeric(32,16);not null;default:0" json:"fee_in"`
	PriceIn           string    `gorm:"type:numeric(32,16);not null;default:0" json:"price_in"`
	SlotPriceIn       string    `gorm:"type:numeric(32,16);not null;default:0" json:"slot_price_in"`
	SlotOrderFeeIn    string    `gorm:"type:numeric(32,16);not null;default:0" json:"slot_order_fee_in"`
	TotalPosRemoveIn  string    `gorm:"type:numeric(32,16);not null;default:0" json:"total_pos_remove_in"`
	FeeInp            string    `gorm:"type:numeric(32,16);not null;default:0" json:"fee_inp"`
	PriceInp          string    `gorm:"type:numeric(32,16);not null;default:0" json:"price_inp"`
	SlotPriceInp      string    `gorm:"type:numeric(32,16);not null;default:0" json:"slot_price_inp"`
	SlotOrderFeeInp   string    `gorm:"type:numeric(32,16);not null;default:0" json:"slot_order_fee_inp"`
	TotalPosRemoveInp string    `gorm:"type:numeric(32,16);not null;default:0" json:"total_pos_remove_inp"`
	CreatedAt         time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (FiatSnapshot) TableName() string {
	return "fiat_snapshot"
}

// BeforeCreate hook to generate UUID
func (f *FiatSnapshot) BeforeCreate(tx *gorm.DB) error {
	if f.Guid == "" {
		f.Guid = uuid.New().String()
	}
	return nil
}

type FiatSnapshotView interface {
	GetByGUID(guid string) (*FiatSnapshot, error)
	GetByPeriod(period string) ([]*FiatSnapshot, error)
	GetFiatSnapshotList(page, pageSize int, filters map[string]interface{}) ([]*FiatSnapshot, int64, error)
}

type FiatSnapshotDB interface {
	FiatSnapshotView

	StoreFiatSnapshot(fiatSnapshot *FiatSnapshot) error
	StoreFiatSnapshots(fiatSnapshots []*FiatSnapshot) error
	UpdateFiatSnapshot(guid string, updates map[string]interface{}) error
	DeleteFiatSnapshot(guid string) error
}

type fiatSnapshotDB struct {
	gorm *gorm.DB
}

func NewFiatSnapshotDB(db *gorm.DB) FiatSnapshotDB {
	return &fiatSnapshotDB{gorm: db}
}

func (db *fiatSnapshotDB) StoreFiatSnapshot(fiatSnapshot *FiatSnapshot) error {
	if err := db.gorm.Create(fiatSnapshot).Error; err != nil {
		log.Error("StoreFiatSnapshot error", "err", err)
		return err
	}
	return nil
}

func (db *fiatSnapshotDB) StoreFiatSnapshots(fiatSnapshots []*FiatSnapshot) error {
	if err := db.gorm.CreateInBatches(fiatSnapshots, len(fiatSnapshots)).Error; err != nil {
		log.Error("StoreFiatSnapshots error", "err", err)
		return err
	}
	return nil
}

func (db *fiatSnapshotDB) GetByGUID(guid string) (*FiatSnapshot, error) {
	var fiatSnapshot FiatSnapshot
	if err := db.gorm.Where("guid = ?", guid).First(&fiatSnapshot).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &fiatSnapshot, nil
}

func (db *fiatSnapshotDB) GetByPeriod(period string) ([]*FiatSnapshot, error) {
	var list []*FiatSnapshot
	if err := db.gorm.Where("period = ?", period).Find(&list).Error; err != nil {
		log.Error("GetByPeriod error", "period", period, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *fiatSnapshotDB) GetFiatSnapshotList(page, pageSize int, filters map[string]interface{}) ([]*FiatSnapshot, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*FiatSnapshot
	query := db.gorm.Model(&FiatSnapshot{})

	for key, value := range filters {
		if value == nil || value == "" {
			continue
		}

		query = query.Where(key+" = ?", value)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetFiatSnapshotList count error", "err", err)
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("GetFiatSnapshotList error", "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *fiatSnapshotDB) UpdateFiatSnapshot(guid string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&FiatSnapshot{}).Where("guid = ?", guid).Updates(updates).Error; err != nil {
		log.Error("UpdateFiatSnapshot error", "guid", guid, "err", err)
		return err
	}
	return nil
}

func (db *fiatSnapshotDB) DeleteFiatSnapshot(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&FiatSnapshot{}).Error; err != nil {
		log.Error("DeleteFiatSnapshot error", "guid", guid, "err", err)
		return err
	}
	return nil
}
