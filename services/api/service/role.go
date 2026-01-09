package service

import (
	"errors"
	"time"

	"github.com/ethereum/go-ethereum/log"
	"gorm.io/gorm"

	"github.com/dapplink-labs/event-market-maker/database/backend"
	backend2 "github.com/dapplink-labs/event-market-maker/services/api/models/backend"
)

// GetRoleList 获取角色列表
func (h *HandlerSvc) GetRoleList(req backend2.GetRoleListRequest) (*backend2.GetRoleListResponse, error) {
	// 参数校验
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 10
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	// 查询数据
	list, total, err := h.db.BackendRole.GetRoleList(req.Page, req.PageSize, req.Status, req.Keyword)
	if err != nil {
		log.Error("GetRoleList error", "err", err)
		return &backend2.GetRoleListResponse{
			Success: false,
			Message: "get role list failed",
		}, err
	}

	// 转换为响应格式
	roleInfos := make([]*backend2.RoleInfo, 0, len(list))
	for _, role := range list {
		roleInfos = append(roleInfos, &backend2.RoleInfo{
			GUID:     role.GUID,
			RoleName: role.RoleName,
			Detail:   role.Detail,
			Status:   role.Status,
			CreateID: role.CreateID,
			UpdateID: role.UpdateID,
			Created:  role.Created,
			Updated:  role.Updated,
		})
	}

	response := &backend2.GetRoleListResponse{
		Success: true,
		Message: "success",
	}
	response.Data.List = roleInfos
	response.Data.Total = total
	response.Data.Page = req.Page
	response.Data.PageSize = req.PageSize

	return response, nil
}

// CreateRole 创建角色
func (h *HandlerSvc) CreateRole(req backend2.CreateRoleRequest) (*backend2.CreateRoleResponse, error) {
	// 参数校验
	if req.RoleName == "" || len(req.RoleName) < 2 || len(req.RoleName) > 100 {
		return &backend2.CreateRoleResponse{
			Success: false,
			Message: "role name must be between 2 and 100 characters",
		}, nil
	}
	if len(req.Detail) > 255 {
		return &backend2.CreateRoleResponse{
			Success: false,
			Message: "detail must be less than 255 characters",
		}, nil
	}
	if req.Status != 0 && req.Status != 1 {
		return &backend2.CreateRoleResponse{
			Success: false,
			Message: "status must be 0 or 1",
		}, nil
	}

	// 检查角色名称是否已存在
	existRole, err := h.db.BackendRole.GetByRoleName(req.RoleName)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Error("GetByRoleName error", "err", err)
		return &backend2.CreateRoleResponse{
			Success: false,
			Message: "check role name failed",
		}, err
	}
	if existRole != nil {
		return &backend2.CreateRoleResponse{
			Success: false,
			Message: "role name already exists",
		}, nil
	}

	// 创建角色
	now := time.Now().Unix()
	role := &backend.Role{
		RoleName: req.RoleName,
		Detail:   req.Detail,
		Status:   req.Status,
		Created:  now,
		Updated:  now,
	}

	if err := h.db.BackendRole.StoreRole(role); err != nil {
		log.Error("StoreRole error", "err", err)
		return &backend2.CreateRoleResponse{
			Success: false,
			Message: "create role failed",
		}, err
	}

	return &backend2.CreateRoleResponse{
		Success: true,
		Message: "create success",
		Data: &backend2.RoleInfo{
			GUID:     role.GUID,
			RoleName: role.RoleName,
			Detail:   role.Detail,
			Status:   role.Status,
			CreateID: role.CreateID,
			UpdateID: role.UpdateID,
			Created:  role.Created,
			Updated:  role.Updated,
		},
	}, nil
}

// UpdateRole 更新角色
func (h *HandlerSvc) UpdateRole(req backend2.UpdateRoleRequest) (*backend2.UpdateRoleResponse, error) {
	// 参数校验
	if req.GUID == "" {
		return &backend2.UpdateRoleResponse{
			Success: false,
			Message: "guid is required",
		}, nil
	}
	if req.RoleName == "" || len(req.RoleName) < 2 || len(req.RoleName) > 100 {
		return &backend2.UpdateRoleResponse{
			Success: false,
			Message: "role name must be between 2 and 100 characters",
		}, nil
	}
	if len(req.Detail) > 255 {
		return &backend2.UpdateRoleResponse{
			Success: false,
			Message: "detail must be less than 255 characters",
		}, nil
	}
	if req.Status != 0 && req.Status != 1 {
		return &backend2.UpdateRoleResponse{
			Success: false,
			Message: "status must be 0 or 1",
		}, nil
	}

	// 检查角色是否存在
	existRole, err := h.db.BackendRole.GetByGUID(req.GUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &backend2.UpdateRoleResponse{
				Success: false,
				Message: "role not found",
			}, nil
		}
		log.Error("GetByGUID error", "err", err)
		return &backend2.UpdateRoleResponse{
			Success: false,
			Message: "get role failed",
		}, err
	}

	// 检查角色名称是否被其他角色使用
	roleByName, err := h.db.BackendRole.GetByRoleName(req.RoleName)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Error("GetByRoleName error", "err", err)
		return &backend2.UpdateRoleResponse{
			Success: false,
			Message: "check role name failed",
		}, err
	}
	if roleByName != nil && roleByName.GUID != req.GUID {
		return &backend2.UpdateRoleResponse{
			Success: false,
			Message: "role name already exists",
		}, nil
	}

	// 更新角色
	existRole.RoleName = req.RoleName
	existRole.Detail = req.Detail
	existRole.Status = req.Status
	existRole.Updated = time.Now().Unix()

	if err := h.db.BackendRole.UpdateRole(existRole); err != nil {
		log.Error("UpdateRole error", "err", err)
		return &backend2.UpdateRoleResponse{
			Success: false,
			Message: "update role failed",
		}, err
	}

	return &backend2.UpdateRoleResponse{
		Success: true,
		Message: "update success",
		Data: &backend2.RoleInfo{
			GUID:     existRole.GUID,
			RoleName: existRole.RoleName,
			Detail:   existRole.Detail,
			Status:   existRole.Status,
			CreateID: existRole.CreateID,
			UpdateID: existRole.UpdateID,
			Created:  existRole.Created,
			Updated:  existRole.Updated,
		},
	}, nil
}

// DeleteRole 删除角色
func (h *HandlerSvc) DeleteRole(req backend2.DeleteRoleRequest) (*backend2.DeleteRoleResponse, error) {
	// 参数校验
	if req.GUID == "" {
		return &backend2.DeleteRoleResponse{
			Success: false,
			Message: "guid is required",
		}, nil
	}

	// 检查角色是否存在
	_, err := h.db.BackendRole.GetByGUID(req.GUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &backend2.DeleteRoleResponse{
				Success: false,
				Message: "role not found",
			}, nil
		}
		log.Error("GetByGUID error", "err", err)
		return &backend2.DeleteRoleResponse{
			Success: false,
			Message: "get role failed",
		}, err
	}

	// 删除角色
	if err := h.db.BackendRole.DeleteRole(req.GUID); err != nil {
		log.Error("DeleteRole error", "err", err)
		return &backend2.DeleteRoleResponse{
			Success: false,
			Message: "delete role failed",
		}, err
	}

	return &backend2.DeleteRoleResponse{
		Success: true,
		Message: "delete success",
	}, nil
}

// GetRoleInfo 获取角色详情
func (h *HandlerSvc) GetRoleInfo(req backend2.GetRoleInfoRequest) (*backend2.GetRoleInfoResponse, error) {
	// 参数校验
	if req.GUID == "" {
		return &backend2.GetRoleInfoResponse{
			Success: false,
			Message: "guid is required",
		}, nil
	}

	// 查询角色
	role, err := h.db.BackendRole.GetByGUID(req.GUID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &backend2.GetRoleInfoResponse{
				Success: false,
				Message: "role not found",
			}, nil
		}
		log.Error("GetByGUID error", "err", err)
		return &backend2.GetRoleInfoResponse{
			Success: false,
			Message: "get role failed",
		}, err
	}

	return &backend2.GetRoleInfoResponse{
		Success: true,
		Message: "success",
		Data: &backend2.RoleInfo{
			GUID:     role.GUID,
			RoleName: role.RoleName,
			Detail:   role.Detail,
			Status:   role.Status,
			CreateID: role.CreateID,
			UpdateID: role.UpdateID,
			Created:  role.Created,
			Updated:  role.Updated,
		},
	}, nil
}
