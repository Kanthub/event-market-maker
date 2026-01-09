package backend

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/ethereum/go-ethereum/log"
)

type Role struct {
	GUID      string    `gorm:"primaryKey;column:guid" json:"guid"`
	RoleName  string    `gorm:"column:role_name" json:"role_name"`                  // 角色名称
	Detail    string    `gorm:"column:detail" json:"detail"`                        // 角色描述/说明
	Status    int       `gorm:"column:status" json:"status"`                        // 状态(1启用;0禁用)
	CreateID  int       `gorm:"column:create_id" json:"create_id"`                  // 创建人ID
	UpdateID  int       `gorm:"column:update_id" json:"update_id"`                  // 修改人ID
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"` // 创建时间
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"` // 更新时间
}

func (Role) TableName() string {
	return "role"
}

// BeforeCreate hook to generate UUID
func (r *Role) BeforeCreate(tx *gorm.DB) error {
	if r.GUID == "" {
		r.GUID = uuid.New().String()
	}
	return nil
}

type RoleView interface {
	GetByGUID(guid string) (*Role, error)
	GetByStatus(status int) ([]*Role, error)
	GetRoleList(page, pageSize int, status *int, keyword string) ([]*Role, int64, error)
	GetByRoleName(roleName string) (*Role, error)
}

type RoleDB interface {
	RoleView

	StoreRole(role *Role) error
	StoreRoles(roles []*Role) error
	UpdateRole(role *Role) error
	DeleteRole(guid string) error
}

type roleDB struct {
	gorm *gorm.DB
}

func NewRoleDB(db *gorm.DB) RoleDB {
	return &roleDB{gorm: db}
}

func (db *roleDB) StoreRole(role *Role) error {
	if err := db.gorm.Create(role).Error; err != nil {
		log.Error("StoreRole error:", err)
		return err
	}
	return nil
}

func (db *roleDB) StoreRoles(roles []*Role) error {
	if err := db.gorm.CreateInBatches(roles, len(roles)).Error; err != nil {
		log.Error("StoreRoles error:", err)
		return err
	}
	return nil
}

func (db *roleDB) GetByGUID(guid string) (*Role, error) {
	var role Role
	if err := db.gorm.Where("guid = ?", guid).First(&role).Error; err != nil {
		log.Error("GetByGUID error:", err)
		return nil, err
	}
	return &role, nil
}

func (db *roleDB) GetByStatus(status int) ([]*Role, error) {
	var list []*Role
	if err := db.gorm.Where("status = ?", status).Find(&list).Error; err != nil {
		log.Error("GetByStatus error:", err)
		return nil, err
	}
	return list, nil
}

func (db *roleDB) GetRoleList(page, pageSize int, status *int, keyword string) ([]*Role, int64, error) {
	var list []*Role
	var total int64

	query := db.gorm.Model(&Role{})

	// 状态筛选
	if status != nil {
		query = query.Where("status = ?", *status)
	}

	// 关键词搜索
	if keyword != "" {
		query = query.Where("role_name LIKE ?", "%"+keyword+"%")
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		log.Error("GetRoleList count error:", err)
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		log.Error("GetRoleList find error:", err)
		return nil, 0, err
	}

	return list, total, nil
}

func (db *roleDB) GetByRoleName(roleName string) (*Role, error) {
	var role Role
	if err := db.gorm.Where("role_name = ?", roleName).First(&role).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (db *roleDB) UpdateRole(role *Role) error {
	if err := db.gorm.Model(&Role{}).Where("guid = ?", role.GUID).Updates(role).Error; err != nil {
		log.Error("UpdateRole error:", err)
		return err
	}
	return nil
}

func (db *roleDB) DeleteRole(guid string) error {
	if err := db.gorm.Where("guid = ?", guid).Delete(&Role{}).Error; err != nil {
		log.Error("DeleteRole error:", err)
		return err
	}
	return nil
}
