package market_maker

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type ProfitSettleRecord struct {
	Guid              string    `gorm:"primaryKey;column:guid" json:"guid"`
	Cycle             string    `gorm:"type:varchar(100);not null;default:''" json:"cycle"`
	OptionGuid        string    `gorm:"type:varchar(500);not null;default:''" json:"option_guid"`
	UserGuid          string    `gorm:"type:varchar(500);not null;default:''" json:"user_guid"`
	ComfirmedIncome   string    `gorm:"type:decimal(32,16);not null;default:0" json:"comfirmed_income"`
	CollectedIncome   string    `gorm:"type:decimal(32,16);not null;default:0" json:"collected_income"`
	CollectableIncome string    `gorm:"type:decimal(32,16);not null;default:0" json:"collectable_income"`
	Status            string    `gorm:"type:varchar(64);not null;default:'confirmed'" json:"status"`
	CreatedAt         time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (ProfitSettleRecord) TableName() string {
	return "profit_settle_record"
}

// BeforeCreate hook to generate UUID
func (p *ProfitSettleRecord) BeforeCreate(tx *gorm.DB) error {
	if p.Guid == "" {
		p.Guid = uuid.New().String()
	}
	return nil
}

type ProfitSettleRecordView interface {
	GetByGUID(guid string) (*ProfitSettleRecord, error)
	GetByCycle(cycle string) ([]*ProfitSettleRecord, error)
	GetByUserGuid(userGuid string) ([]*ProfitSettleRecord, error)
	GetByOptionGuid(optionGuid string) ([]*ProfitSettleRecord, error)
	GetProfitSettleRecordList(page, pageSize int, filters map[string]interface{}) ([]*ProfitSettleRecord, int64, error)
}

type ProfitSettleRecordDB interface {
	ProfitSettleRecordView

	StoreProfitSettleRecord(profitSettleRecord *ProfitSettleRecord) error
	StoreProfitSettleRecords(profitSettleRecords []*ProfitSettleRecord) error
	UpdateProfitSettleRecord(guid string, updates map[string]interface{}) error
	DeleteProfitSettleRecord(guid string) error
}

type profitSettleRecordDB struct {
	gorm *gorm.DB
}

func NewProfitSettleRecordDB(db *gorm.DB) ProfitSettleRecordDB {
	return &profitSettleRecordDB{gorm: db}
}

func (db *profitSettleRecordDB) StoreProfitSettleRecord(profitSettleRecord *ProfitSettleRecord) error {
	if err := db.gorm.Create(profitSettleRecord).Error; err != nil {
		log.Error("StoreProfitSettleRecord error", "err", err)
		return err
	}
	return nil
}

func (db *profitSettleRecordDB) StoreProfitSettleRecords(profitSettleRecords []*ProfitSettleRecord) error {
	if err := db.gorm.CreateInBatches(profitSettleRecords, len(profitSettleRecords)).Error; err != nil {
		log.Error("StoreProfitSettleRecords error", "err", err)
		return err
	}
	return nil
}

func (db *profitSettleRecordDB) GetByGUID(guid string) (*ProfitSettleRecord, error) {
	var profitSettleRecord ProfitSettleRecord
	if err := db.gorm.Where("guid = ?", guid).First(&profitSettleRecord).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &profitSettleRecord, nil
}

func (db *profitSettleRecordDB) GetByCycle(cycle string) ([]*ProfitSettleRecord, error) {
	var list []*ProfitSettleRecord
	if err := db.gorm.Where("cycle = ?", cycle).Find(&list).Error; err != nil {
		log.Error("GetByCycle error", "cycle", cycle, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *profitSettleRecordDB) GetByUserGuid(userGuid string) ([]*ProfitSettleRecord, error) {
	var list []*ProfitSettleRecord
	if err := db.gorm.Where("user_guid = ?", userGuid).Find(&list).Error; err != nil {
		log.Error("GetByUserGuid error", "user_guid", userGuid, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *profitSettleRecordDB) GetByOptionGuid(optionGuid string) ([]*ProfitSettleRecord, error) {
	var list []*ProfitSettleRecord
	if err := db.gorm.Where("option_guid = ?", optionGuid).Find(&list).Error; err != nil {
		log.Error("GetByOptionGuid error", "option_guid", optionGuid, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *profitSettleRecordDB) GetProfitSettleRecordList(page, pageSize int, filters map[string]interface{}) ([]*ProfitSettleRecord, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*ProfitSettleRecord
	query := db.gorm.Model(&ProfitSettleRecord{})

	for key, value := range filters {
		if value == nil || value == "" {
			continue
		}

		query = query.Where(key+" = ?", value)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetProfitSettleRecordList count error", "err", err)
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("GetProfitSettleRecordList error", "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *profitSettleRecordDB) UpdateProfitSettleRecord(guid string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&ProfitSettleRecord{}).Where("guid = ?", guid).Updates(updates).Error; err != nil {
		log.Error("UpdateProfitSettleRecord error", "guid", guid, "err", err)
		return err
	}
	return nil
}

func (db *profitSettleRecordDB) DeleteProfitSettleRecord(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&ProfitSettleRecord{}).Error; err != nil {
		log.Error("DeleteProfitSettleRecord error", "guid", guid, "err", err)
		return err
	}
	return nil
}
