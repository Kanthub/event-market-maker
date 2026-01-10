package market_maker

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type AssetsDebtSnapshots struct {
	Guid                string    `gorm:"primaryKey;column:guid" json:"guid"`
	BlockMark           string    `gorm:"type:varchar(128);not null;default:''" json:"block_mark"`
	OptionGuid          string    `gorm:"type:varchar(500);not null;default:''" json:"option_guid"`
	TotalUncollected    string    `gorm:"type:numeric(38,18);not null;default:0" json:"total_uncollected"`
	Uncollected         string    `gorm:"type:numeric(38,18);not null;default:0" json:"uncollected"`
	UncollectedMm       string    `gorm:"type:numeric(38,18);not null;default:0" json:"uncollected_mm"`
	Collected           string    `gorm:"type:numeric(38,18);not null;default:0" json:"collected"`
	UncollectedFee      string    `gorm:"type:numeric(38,18);not null;default:0" json:"uncollected_fee"`
	TotalUncollectedFee string    `gorm:"type:numeric(38,18);not null;default:0" json:"total_uncollected_fee"`
	CollectedFee        string    `gorm:"type:numeric(38,18);not null;default:0" json:"collected_fee"`
	Unpaid              string    `gorm:"type:numeric(38,18);not null;default:0" json:"unpaid"`
	UnpaidMm            string    `gorm:"type:numeric(38,18);not null;default:0" json:"unpaid_mm"`
	TotalUnpaid         string    `gorm:"type:numeric(38,18);not null;default:0" json:"total_unpaid"`
	Paid                string    `gorm:"type:numeric(38,18);not null;default:0" json:"paid"`
	TotalAssets         string    `gorm:"type:numeric(38,18);not null;default:0" json:"total_assets"`
	TotalDebts          string    `gorm:"type:numeric(38,18);not null;default:0" json:"total_debts"`
	AssetsDebts         string    `gorm:"type:numeric(38,18);not null;default:0" json:"assets_debts"`
	CreatedAt           time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`
}

func (AssetsDebtSnapshots) TableName() string {
	return "assets_debt_snapshots"
}

// BeforeCreate hook to generate UUID
func (a *AssetsDebtSnapshots) BeforeCreate(tx *gorm.DB) error {
	if a.Guid == "" {
		a.Guid = uuid.New().String()
	}
	return nil
}

type AssetsDebtSnapshotsView interface {
	GetByGUID(guid string) (*AssetsDebtSnapshots, error)
	GetByBlockMark(blockMark string) ([]*AssetsDebtSnapshots, error)
	GetByOptionGuid(optionGuid string) ([]*AssetsDebtSnapshots, error)
	GetByBlockMarkAndOptionGuid(blockMark, optionGuid string) ([]*AssetsDebtSnapshots, error)
	GetAssetsDebtSnapshotsList(page, pageSize int, filters map[string]interface{}) ([]*AssetsDebtSnapshots, int64, error)
}

type AssetsDebtSnapshotsDB interface {
	AssetsDebtSnapshotsView

	StoreAssetsDebtSnapshots(assetsDebtSnapshots *AssetsDebtSnapshots) error
	StoreAssetsDebtSnapshotsBatch(assetsDebtSnapshots []*AssetsDebtSnapshots) error
	UpdateAssetsDebtSnapshots(guid string, updates map[string]interface{}) error
	DeleteAssetsDebtSnapshots(guid string) error
}

type assetsDebtSnapshotsDB struct {
	gorm *gorm.DB
}

func NewAssetsDebtSnapshotsDB(db *gorm.DB) AssetsDebtSnapshotsDB {
	return &assetsDebtSnapshotsDB{gorm: db}
}

func (db *assetsDebtSnapshotsDB) StoreAssetsDebtSnapshots(assetsDebtSnapshots *AssetsDebtSnapshots) error {
	if err := db.gorm.Create(assetsDebtSnapshots).Error; err != nil {
		log.Error("StoreAssetsDebtSnapshots error", "err", err)
		return err
	}
	return nil
}

func (db *assetsDebtSnapshotsDB) StoreAssetsDebtSnapshotsBatch(assetsDebtSnapshots []*AssetsDebtSnapshots) error {
	if err := db.gorm.CreateInBatches(assetsDebtSnapshots, len(assetsDebtSnapshots)).Error; err != nil {
		log.Error("StoreAssetsDebtSnapshotsBatch error", "err", err)
		return err
	}
	return nil
}

func (db *assetsDebtSnapshotsDB) GetByGUID(guid string) (*AssetsDebtSnapshots, error) {
	var assetsDebtSnapshots AssetsDebtSnapshots
	if err := db.gorm.Where("guid = ?", guid).First(&assetsDebtSnapshots).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &assetsDebtSnapshots, nil
}

func (db *assetsDebtSnapshotsDB) GetByBlockMark(blockMark string) ([]*AssetsDebtSnapshots, error) {
	var list []*AssetsDebtSnapshots
	if err := db.gorm.Where("block_mark = ?", blockMark).Find(&list).Error; err != nil {
		log.Error("GetByBlockMark error", "block_mark", blockMark, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *assetsDebtSnapshotsDB) GetByOptionGuid(optionGuid string) ([]*AssetsDebtSnapshots, error) {
	var list []*AssetsDebtSnapshots
	if err := db.gorm.Where("option_guid = ?", optionGuid).Find(&list).Error; err != nil {
		log.Error("GetByOptionGuid error", "option_guid", optionGuid, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *assetsDebtSnapshotsDB) GetByBlockMarkAndOptionGuid(blockMark, optionGuid string) ([]*AssetsDebtSnapshots, error) {
	var list []*AssetsDebtSnapshots
	if err := db.gorm.Where("block_mark = ? AND option_guid = ?", blockMark, optionGuid).Find(&list).Error; err != nil {
		log.Error("GetByBlockMarkAndOptionGuid error", "block_mark", blockMark, "option_guid", optionGuid, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *assetsDebtSnapshotsDB) GetAssetsDebtSnapshotsList(page, pageSize int, filters map[string]interface{}) ([]*AssetsDebtSnapshots, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*AssetsDebtSnapshots
	query := db.gorm.Model(&AssetsDebtSnapshots{})

	for key, value := range filters {
		if value == nil || value == "" {
			continue
		}

		query = query.Where(key+" = ?", value)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetAssetsDebtSnapshotsList count error", "err", err)
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("GetAssetsDebtSnapshotsList error", "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *assetsDebtSnapshotsDB) UpdateAssetsDebtSnapshots(guid string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&AssetsDebtSnapshots{}).Where("guid = ?", guid).Updates(updates).Error; err != nil {
		log.Error("UpdateAssetsDebtSnapshots error", "guid", guid, "err", err)
		return err
	}
	return nil
}

func (db *assetsDebtSnapshotsDB) DeleteAssetsDebtSnapshots(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&AssetsDebtSnapshots{}).Error; err != nil {
		log.Error("DeleteAssetsDebtSnapshots error", "guid", guid, "err", err)
		return err
	}
	return nil
}
