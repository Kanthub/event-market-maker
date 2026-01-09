package backend

type AuthListRequest struct {
	Page     int    `json:"page"`      // 页码，默认1
	PageSize int    `json:"page_size"` // 每页数量，默认10
	AuthName string `json:"auth_name"` // 权限名称（模糊搜索）
	AuthUrl  string `json:"auth_url"`  // 权限路径（模糊搜索）
	UserID   string `json:"user_id"`   // 所属用户/管理员ID
	Pid      int    `json:"pid"`       // 父级权限ID
	Status   int    `json:"status"`    // 状态(1启用;0禁用)
}

type AuthListResponse struct {
	Success  bool        `json:"success"`
	Message  string      `json:"message"`
	AuthList []*AuthInfo `json:"auth_info,omitempty"`
	Total    int64       `json:"total"`     // 总数
	Page     int         `json:"page"`      // 当前页
	PageSize int         `json:"page_size"` // 每页数量
}

type AuthInfo struct {
	AuthID    string `json:"auth_id"`
	AuthName  string `json:"auth_name"`
	AuthUrl   string `json:"auth_url"`
	UserID    string `json:"user_id"`
	Pid       int    `json:"pid"`
	Sort      int    `json:"sort"`
	Icon      string `json:"icon"`
	IsShow    int    `json:"is_show"`
	Status    int    `json:"status"`
	CreateID  int    `json:"create_id"`
	UpdateID  int    `json:"update_id"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

type AuthCreateRequest struct {
	AuthName string `json:"auth_name" validate:"required"` // 权限名称
	AuthUrl  string `json:"auth_url"`                      // 权限路径/接口地址
	UserID   string `json:"user_id"`                       // 所属用户/管理员ID
	Pid      int    `json:"pid"`                           // 父级权限ID
	Sort     int    `json:"sort"`                          // 排序
	Icon     string `json:"icon"`                          // 图标
	IsShow   int    `json:"is_show"`                       // 是否显示(1显示;0隐藏)
	Status   int    `json:"status"`                        // 状态(1启用;0禁用)
	CreateID int    `json:"create_id"`                     // 创建人ID
}

type AuthCreateResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Auth    *AuthInfo `json:"auth,omitempty"`
}

type AuthUpdateRequest struct {
	AuthID   string `json:"auth_id" validate:"required"` // 权限ID
	AuthName string `json:"auth_name"`                   // 权限名称
	AuthUrl  string `json:"auth_url"`                    // 权限路径/接口地址
	UserID   string `json:"user_id"`                     // 所属用户/管理员ID
	Pid      int    `json:"pid"`                         // 父级权限ID
	Sort     int    `json:"sort"`                        // 排序
	Icon     string `json:"icon"`                        // 图标
	IsShow   int    `json:"is_show"`                     // 是否显示(1显示;0隐藏)
	Status   int    `json:"status"`                      // 状态(1启用;0禁用)
	UpdateID int    `json:"update_id"`                   // 修改人ID
}

type AuthUpdateResponse struct {
	Success bool      `json:"success"`
	Message string    `json:"message"`
	Auth    *AuthInfo `json:"auth,omitempty"`
}

type AuthDeleteRequest struct {
	AuthID string `json:"auth_id" validate:"required"` // 权限ID
}

type AuthDeleteResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
