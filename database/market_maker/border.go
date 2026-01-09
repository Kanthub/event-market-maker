package market_maker

import (
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/log"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Border struct {
	GUID            string         `gorm:"primaryKey;column:guid" json:"guid"`
	Side            string         `gorm:"type:varchar(100);not null;default:BUY" json:"side"`
	OrderType       string         `gorm:"type:varchar(100);not null;default:0" json:"order_type"`
	Price           string         `gorm:"type:decimal(32,16);not null;default:0" json:"price"`
	OrderSize       string         `gorm:"type:decimal(32,16);not null;default:0" json:"order_size"`
	Cost            string         `gorm:"type:decimal(32,16);not null;default:0" json:"cost"`
	Fee             string         `gorm:"type:decimal(32,16);not null;default:0" json:"fee"`
	DealedSize      string         `gorm:"type:decimal(32,16);not null;default:0" json:"dealed_size"`
	DealedPrice     string         `gorm:"type:decimal(32,16);not null;default:0" json:"dealed_price"`
	DealedCost      string         `gorm:"type:decimal(32,16);not null;default:0" json:"dealed_cost"`
	DealedFee       string         `gorm:"type:decimal(32,16);not null;default:0" json:"dealed_fee"`
	DealedAt        *time.Time     `gorm:"type:datetime" json:"dealed_at"`
	Progress        string         `gorm:"type:decimal(32,16);not null;default:0" json:"progress"`
	ReverseProgress *string        `gorm:"type:decimal(32,16)" json:"reverse_progress"`
	Status          string         `gorm:"type:varchar(100);not null;default:wait" json:"status"`
	ErrorReason     string         `gorm:"type:text" json:"error_reason"`
	FeeAssetID      *int64         `gorm:"type:bigint" json:"fee_asset_id"`
	FeeRate         string         `gorm:"type:decimal(32,16);not null;default:0" json:"fee_rate"`
	FeeGap          string         `gorm:"type:decimal(32,16);not null;default:0" json:"fee_gap"`
	PriceGap        string         `gorm:"type:decimal(32,16);not null;default:0" json:"price_gap"`
	Profit          string         `gorm:"type:decimal(32,16);not null;default:0" json:"profit"`
	PolicyClsName   string         `gorm:"type:varchar(128);not null;default:''" json:"policy_cls_name"`
	PolicyStatus    string         `gorm:"type:varchar(64);not null;default:INIT" json:"policy_status"`
	PolicyName      *string        `gorm:"type:varchar(100)" json:"policy_name"`
	PolicySetTime   *time.Time     `gorm:"type:datetime" json:"policy_set_time"`
	RequestID       string         `gorm:"type:varchar(128);not null;uniqueIndex" json:"request_id"`
	Info            datatypes.JSON `gorm:"type:json;not null" json:"info"`
	RetryTimes      *int           `gorm:"type:int;default:0" json:"retry_times"`
	TimePeriod      *int64         `gorm:"type:bigint" json:"time_period"`
	WaitID          *string        `gorm:"type:varchar(128)" json:"wait_id"`
	CreatedAt       time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
}

func (Border) TableName() string {
	return "border"
}

type BorderView interface {
	GetByGUID(guid string) (*Border, error)
	GetByRequestID(requestID string) (*Border, error)
	GetByStatus(status string) ([]*Border, error)
	GetBorderList(page, pageSize int, filters map[string]interface{}) ([]*Border, int64, error)
}

type BorderDB interface {
	BorderView

	StoreBorder(border *Border) error
	StoreBorders(borders []*Border) error
	UpdateBorder(guid string, updates map[string]interface{}) error
}

type borderDB struct {
	gorm *gorm.DB
}

func NewBorderDB(db *gorm.DB) BorderDB {
	return &borderDB{gorm: db}
}

func (db *borderDB) StoreBorder(border *Border) error {
	if err := db.gorm.Create(border).Error; err != nil {
		log.Error("StoreBorder error", "err", err)
		return err
	}
	return nil
}

func (db *borderDB) StoreBorders(borders []*Border) error {
	if len(borders) == 0 {
		return nil
	}
	if err := db.gorm.CreateInBatches(borders, len(borders)).Error; err != nil {
		log.Error("StoreBorders error", "err", err)
		return err
	}
	return nil
}

func (db *borderDB) GetByGUID(guid string) (*Border, error) {
	var border Border
	if err := db.gorm.Where("guid = ?", guid).First(&border).Error; err != nil {
		log.Error("GetByGUID error", "guid", guid, "err", err)
		return nil, err
	}
	return &border, nil
}

func (db *borderDB) GetByRequestID(requestID string) (*Border, error) {
	var border Border
	if err := db.gorm.Where("request_id = ?", requestID).First(&border).Error; err != nil {
		log.Error("GetByRequestID error", "request_id", requestID, "err", err)
		return nil, err
	}
	return &border, nil
}

func (db *borderDB) GetByStatus(status string) ([]*Border, error) {
	var list []*Border
	if err := db.gorm.Where("status = ?", status).Find(&list).Error; err != nil {
		log.Error("GetByStatus error", "status", status, "err", err)
		return nil, err
	}
	return list, nil
}

func (db *borderDB) GetBorderList(
	page, pageSize int,
	filters map[string]interface{},
) ([]*Border, int64, error) {

	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize

	query := db.gorm.Model(&Border{})

	for key, value := range filters {
		if value == nil || value == "" {
			continue
		}
		query = query.Where(key+" = ?", value)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetBorderList count error", "err", err)
		return nil, 0, err
	}

	var list []*Border
	if err := query.
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&list).Error; err != nil {
		log.Error("GetBorderList query error", "err", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *borderDB) UpdateBorder(guid string, updates map[string]interface{}) error {
	if guid == "" {
		return fmt.Errorf("guid is empty")
	}
	if len(updates) == 0 {
		return fmt.Errorf("updates is empty")
	}

	updates["updated_at"] = time.Now().Truncate(time.Second)

	if err := db.gorm.Model(&Border{}).
		Where("guid = ?", guid).
		Updates(updates).Error; err != nil {
		log.Error("UpdateBorder error", "guid", guid, "err", err)
		return err
	}
	return nil
}
