package backend

import (
	"fmt"
	"gorm.io/gorm"
	"time"

	"github.com/ethereum/go-ethereum/log"
)

type Auth struct {
	ID         int    `gorm:"primaryKey;column:id" json:"id"`
	AuthName   string `gorm:"type:varchar(255);default:''" json:"auth_name"` // 权限名称
	AuthUrl    string `gorm:"type:varchar(255);default:''" json:"auth_url"`  // 权限路径/接口地址
	UserID     int    `gorm:"type:int;default:0" json:"user_id"`             // 所属用户/管理员ID
	Pid        int    `gorm:"type:int;default:0" json:"pid"`                 // 父级权限ID
	Sort       int    `gorm:"type:int;default:0" json:"sort"`                // 排序
	Icon       string `gorm:"type:varchar(255);default:''" json:"icon"`      // 图标
	IsShow     int    `gorm:"type:int;default:1" json:"is_show"`             // 是否显示(1显示;0隐藏)
	Status     int    `gorm:"type:int;default:1" json:"status"`              // 状态(1启用;0禁用)
	CreateID   int    `gorm:"type:int;default:0" json:"create_id"`           // 创建人ID
	UpdateID   int    `gorm:"type:int;default:0" json:"update_id"`           // 修改人ID
	CreateTime int64  `gorm:"type:bigint;default:0" json:"create_time"`      // 创建时间(Unix时间戳)
	UpdateTime int64  `gorm:"type:bigint;default:0" json:"update_time"`      // 更新时间(Unix时间戳)
}

func (Auth) TableName() string {
	return "auth"
}

type AuthView interface {
	GetByID(id int) (*Auth, error)
	GetByUserID(userID int) ([]*Auth, error)
	GetByPID(pid int) ([]*Auth, error)
	GetAuthList(page, pageSize int, filters map[string]interface{}) ([]*Auth, int64, error)
}

type AuthDB interface {
	AuthView

	StoreAuth(auth *Auth) error
	StoreAuths(auths []*Auth) error
	UpdateAuth(id int, updates map[string]interface{}) error
	DeleteAuth(id int) error
}

type authDB struct {
	gorm *gorm.DB
}

func NewAuthDB(db *gorm.DB) AuthDB {
	return &authDB{gorm: db}
}

func (db *authDB) StoreAuth(auth *Auth) error {
	if err := db.gorm.Create(auth).Error; err != nil {
		log.Error("StoreAuth error:", err)
		return err
	}
	return nil
}

func (db *authDB) StoreAuths(auths []*Auth) error {
	if err := db.gorm.CreateInBatches(auths, len(auths)).Error; err != nil {
		log.Error("StoreAuths error:", err)
		return err
	}
	return nil
}

func (db *authDB) GetByID(id int) (*Auth, error) {
	var auth Auth
	if err := db.gorm.First(&auth, id).Error; err != nil {
		log.Error("GetByID error:", err)
		return nil, err
	}
	return &auth, nil
}

func (db *authDB) GetByUserID(userID int) ([]*Auth, error) {
	var list []*Auth
	if err := db.gorm.Where("user_id = ?", userID).Find(&list).Error; err != nil {
		log.Error("GetByUserID error:", err)
		return nil, err
	}
	return list, nil
}

func (db *authDB) GetByPID(pid int) ([]*Auth, error) {
	var list []*Auth
	if err := db.gorm.Where("pid = ?", pid).Find(&list).Error; err != nil {
		log.Error("GetByPID error:", err)
		return nil, err
	}
	return list, nil
}

func (db *authDB) GetAuthList(page, pageSize int, filters map[string]interface{}) ([]*Auth, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	var list []*Auth
	query := db.gorm.Model(&Auth{})

	for key, value := range filters {
		if value == nil || value == "" {
			continue
		}

		switch key {
		case "auth_name":
			query = query.Where("auth_name LIKE ?", "%"+value.(string)+"%")
		case "auth_url":
			query = query.Where("auth_url LIKE ?", "%"+value.(string)+"%")
		default:
			query = query.Where(key+" = ?", value)
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetAuthList count error:", err)
		return nil, 0, err
	}

	if err := query.Order("id DESC").Limit(pageSize).Offset(offset).Find(&list).Error; err != nil {
		log.Error("get auth list error:", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *authDB) UpdateAuth(id int, updates map[string]interface{}) error {
	if id <= 0 {
		return fmt.Errorf("invalid id")
	}
	if len(updates) == 0 {
		return fmt.Errorf("updates is empty")
	}

	updates["update_time"] = time.Now().Unix()

	if err := db.gorm.Model(&Auth{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		log.Error("UpdateAuth error:", err)
		return err
	}
	return nil
}

func (db *authDB) DeleteAuth(id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid id")
	}

	if err := db.gorm.Delete(&Auth{}, id).Error; err != nil {
		log.Error("DeleteAuth error:", err)
		return err
	}
	return nil
}
