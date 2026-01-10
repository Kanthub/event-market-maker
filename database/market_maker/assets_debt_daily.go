package market_maker

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type AssetsDebtDaily struct {
	Guid           string    `gorm:"primaryKey;column:guid" json:"guid"`
	DailyMark      string    `gorm:"type:varchar(128);not null;default:''" json:"daily_mark"`
	OptionGuid     string    `gorm:"type:varchar(100);not null;default:''" json:"option_guid"`
	Uncollected    string    `gorm:"type:numeric(38,18);not null;default:0" json:"uncollected"`
	UncollectedFee string    `gorm:"type:numeric(38,18);not null;default:0" json:"uncollected_fee"`
	Unpaid         string    `gorm:"type:numeric(38,18);not null;default:0" json:"unpaid"`
	TotalAssets    string    `gorm:"type:numeric(38,18);not null;default:0" json:"total_assets"`
	TotalDebts     string    `gorm:"type:numeric(38,18);not null;default:0" json:"total_debts"`
	AssetsDebts    string    `gorm:"type:numeric(38,18);not null;default:0" json:"assets_debts"`
	Status         string    `gorm:"type:varchar(100);not null;default:'unconfirmed'" json:"status"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (AssetsDebtDaily) TableName() string {
	return "assets_debt_daily"
}

// BeforeCreate hook to generate UUID
func (a *AssetsDebtDaily) BeforeCreate(tx *gorm.DB) error {
	if a.Guid == "" {
		a.Guid = uuid.New().String()
	}
	return nil
}

type AssetsDebtDailyView interface {
	GetByGUID(guid string) (*AssetsDebtDaily, error)
	GetByDailyMarkAndOptionGuid(dailyMark, optionGuid string) (*AssetsDebtDaily, error)
	GetByStatus(status string) ([]*AssetsDebtDaily, error)
	GetAssetsDebtDailyList(page, pageSize int, filters map[string]interface{}) ([]*AssetsDebtDaily, int64, error)
}

type AssetsDebtDailyDB interface {
	AssetsDebtDailyView

	StoreAssetsDebtDaily(assetsDebtDaily *AssetsDebtDaily) error
	StoreAssetsDebtDailyBatch(assetsDebtDaily []*AssetsDebtDaily) error
	UpdateAssetsDebtDaily(guid string, updates map[string]interface{}) error
	DeleteAssetsDebtDaily(guid string) error
}

type assetsDebtDailyDB struct {
	gorm *gorm.DB
}

func NewAssetsDebtDailyDB(db *gorm.DB) AssetsDebtDailyDB {
	return &assetsDebtDailyDB{gorm: db}
}

func (db *assetsDebtDailyDB) StoreAssetsDebtDaily(assetsDebtDaily *AssetsDebtDaily) error {
	if err := db.gorm.Create(assetsDebtDaily).Error; err != nil {
		log.Error("StoreAssetsDebtDaily error", "err", err)
		return err
	}
	return nil
}

func (db *assetsDebtDailyDB) StoreAssetsDebtDailyBatch(assetsDebtDaily []*AssetsDebtDaily) error {
	if err := db.gorm.CreateInBatches(assetsDebtDaily, len(assetsDebtDaily)).Error; err != nil {
		log.Error("StoreAssetsDebtDailyBatch error", "err", err)
		return err
	}
	return nil
}

func (db *assetsDebtDailyDB) GetByGUID(guid string) (*AssetsDebtDaily, error) {
	var assetsDebtDaily AssetsDebtDaily
	if err := db.gorm.Where("guid = ?", guid).First(&assetsDebtDaily).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &assetsDebtDaily, nil
}

func (db *assetsDebtDailyDB) GetByDailyMarkAndOptionGuid(dailyMark, optionGuid string) (*AssetsDebtDaily, error) {
	var assetsDebtDaily AssetsDebtDaily
	if err := db.gorm.Where("daily_mark = ? AND option_guid = ?", dailyMark, optionGuid).First(&assetsDebtDaily).Error; err != nil {
		log.Error("GetByDailyMarkAndOptionGuid error", "daily_mark", dailyMark, "option_guid", optionGuid, "err", err)
		return nil, err
	}
	return &assetsDebtDaily, nil
}

func (db *assetsDebtDailyDB) GetByStatus(status string) ([]*AssetsDebtDaily, error) {
	var list []*AssetsDebtDaily
	if err := db.gorm.Where("status = ?", status).Find(&list).Error; err != nil {
		log.Error("GetByStatus error", "status", status, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *assetsDebtDailyDB) GetAssetsDebtDailyList(page, pageSize int, filters map[string]interface{}) ([]*AssetsDebtDaily, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*AssetsDebtDaily
	query := db.gorm.Model(&AssetsDebtDaily{})

	for key, value := range filters {
		if value == nil || value == "" {
			continue
		}
		query = query.Where(key+" = ?", value)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetAssetsDebtDailyList count error", "filters", filters, "err", err)
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("GetAssetsDebtDailyList query error", "page", page, "pageSize", pageSize, "filters", filters, "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *assetsDebtDailyDB) UpdateAssetsDebtDaily(guid string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&AssetsDebtDaily{}).Where("guid = ?", guid).Updates(updates).Error; err != nil {
		log.Error("UpdateAssetsDebtDaily error", "guid", guid, "err", err)
		return err
	}
	return nil
}

func (db *assetsDebtDailyDB) DeleteAssetsDebtDaily(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&AssetsDebtDaily{}).Error; err != nil {
		log.Error("DeleteAssetsDebtDaily error", "guid", guid, "err", err)
		return err
	}
	return nil
}
