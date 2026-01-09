package backend

// RoleInfo 角色信息
type RoleInfo struct {
	RoleID    string `json:"role_id"`
	RoleName  string `json:"role_name"`
	Detail    string `json:"detail"`
	Status    int    `json:"status"`
	CreateID  int    `json:"create_id"`
	UpdateID  int    `json:"update_id"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

// GetRoleListRequest 获取角色列表请求
type GetRoleListRequest struct {
	Page     int    `json:"page"`      // 页码，从1开始
	PageSize int    `json:"page_size"` // 每页数量
	Status   *int   `json:"status"`    // 状态筛选（可选）0禁用 1启用
	Keyword  string `json:"keyword"`   // 关键词搜索（角色名称）
}

// GetRoleListResponse 获取角色列表响应
type GetRoleListResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    struct {
		List     []*RoleInfo `json:"list"`
		Total    int64       `json:"total"`
		Page     int         `json:"page"`
		PageSize int         `json:"page_size"`
	} `json:"data"`
}

// CreateRoleRequest 创建角色请求
type CreateRoleRequest struct {
	RoleName string `json:"role_name" validate:"required,min=2,max=100"`
	Detail   string `json:"detail" validate:"max=255"`
	Status   int    `json:"status" validate:"oneof=0 1"` // 0禁用 1启用
}

// CreateRoleResponse 创建角色响应
type CreateRoleResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Data    *RoleInfo `json:"data,omitempty"`
}

// UpdateRoleRequest 更新角色请求
type UpdateRoleRequest struct {
	GUID     string `json:"guid" validate:"required"`
	RoleName string `json:"role_name" validate:"required,min=2,max=100"`
	Detail   string `json:"detail" validate:"max=255"`
	Status   int    `json:"status" validate:"oneof=0 1"`
}

// UpdateRoleResponse 更新角色响应
type UpdateRoleResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Data    *RoleInfo `json:"data,omitempty"`
}

// DeleteRoleRequest 删除角色请求
type DeleteRoleRequest struct {
	RoleID string `json:"role_id" validate:"required"`
}

// DeleteRoleResponse 删除角色响应
type DeleteRoleResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// GetRoleInfoRequest 获取角色详情请求
type GetRoleInfoRequest struct {
	RoleID string `json:"role_id" validate:"required"`
}

// GetRoleInfoResponse 获取角色详情响应
type GetRoleInfoResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Data    *RoleInfo `json:"data,omitempty"`
}
