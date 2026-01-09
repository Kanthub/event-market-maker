package service

import (
	"errors"

	backend "github.com/dapplink-labs/event-market-maker/database/backend"
	backend2 "github.com/dapplink-labs/event-market-maker/services/api/models/backend"
	"github.com/ethereum/go-ethereum/log"
)

func (h *HandlerSvc) AdminAuthList(req backend2.AuthListRequest) (*backend2.AuthListResponse, error) {
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	filters := make(map[string]interface{})
	if req.AuthName != "" {
		filters["auth_name"] = req.AuthName
	}
	if req.AuthUrl != "" {
		filters["auth_url"] = req.AuthUrl
	}
	if req.UserID != "" {
		filters["user_id"] = req.UserID
	}
	if req.Pid > 0 {
		filters["pid"] = req.Pid
	}
	if req.Status >= 0 {
		filters["status"] = req.Status
	}

	list, total, err := h.backendAuthDB.GetAuthList(page, pageSize, filters)
	if err != nil {
		log.Error("get auth list error", "err", err)
		return &backend2.AuthListResponse{
			Success: false,
			Message: "failed to get auth list",
		}, err
	}

	authList := make([]*backend2.AuthInfo, 0, len(list))
	for _, auth := range list {
		authList = append(authList, &backend2.AuthInfo{
			AuthID:    auth.Guid,
			AuthName:  auth.AuthName,
			AuthUrl:   auth.AuthUrl,
			UserID:    auth.UserID,
			Pid:       auth.Pid,
			Sort:      auth.Sort,
			Icon:      auth.Icon,
			IsShow:    auth.IsShow,
			Status:    auth.Status,
			CreateID:  auth.CreateID,
			UpdateID:  auth.UpdateID,
			CreatedAt: auth.CreatedAt.Unix(),
			UpdatedAt: auth.UpdatedAt.Unix(),
		})
	}

	return &backend2.AuthListResponse{
		Success:  true,
		Message:  "success",
		AuthList: authList,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func (h *HandlerSvc) AdminAuthCreate(req backend2.AuthCreateRequest) (*backend2.AuthCreateResponse, error) {
	if req.AuthName == "" {
		return &backend2.AuthCreateResponse{
			Success: false,
			Message: "auth_name is required",
		}, errors.New("auth_name is required")
	}

	auth := &backend.Auth{
		AuthName: req.AuthName,
		AuthUrl:  req.AuthUrl,
		UserID:   req.UserID,
		Pid:      req.Pid,
		Sort:     req.Sort,
		Icon:     req.Icon,
		IsShow:   req.IsShow,
		Status:   req.Status,
		CreateID: req.CreateID,
	}

	if auth.Status == 0 {
		auth.Status = 1 // 默认启用
	}
	if auth.IsShow == 0 {
		auth.IsShow = 1 // 默认显示
	}

	if err := h.backendAuthDB.StoreAuth(auth); err != nil {
		log.Error("create auth error", "err", err)
		return &backend2.AuthCreateResponse{
			Success: false,
			Message: "failed to create auth",
		}, err
	}

	return &backend2.AuthCreateResponse{
		Success: true,
		Message: "create auth success",
		Auth: &backend2.AuthInfo{
			AuthID:    auth.Guid,
			AuthName:  auth.AuthName,
			AuthUrl:   auth.AuthUrl,
			UserID:    auth.UserID,
			Pid:       auth.Pid,
			Sort:      auth.Sort,
			Icon:      auth.Icon,
			IsShow:    auth.IsShow,
			Status:    auth.Status,
			CreateID:  auth.CreateID,
			UpdateID:  auth.UpdateID,
			CreatedAt: auth.CreatedAt.Unix(),
			UpdatedAt: auth.UpdatedAt.Unix(),
		},
	}, nil
}

func (h *HandlerSvc) AdminAuthUpdate(req backend2.AuthUpdateRequest) (*backend2.AuthUpdateResponse, error) {
	// 检查权限是否存在
	_, err := h.backendAuthDB.GetByGUID(req.AuthID)
	if err != nil {
		log.Error("get auth by id error", "AuthID", req.AuthID, "err", err)
		return &backend2.AuthUpdateResponse{
			Success: false,
			Message: "auth not found",
		}, err
	}

	updates := make(map[string]interface{})
	if req.AuthName != "" {
		updates["auth_name"] = req.AuthName
	}
	if req.AuthUrl != "" {
		updates["auth_url"] = req.AuthUrl
	}
	if req.UserID != "" {
		updates["user_id"] = req.UserID
	}
	if req.Pid >= 0 {
		updates["pid"] = req.Pid
	}
	if req.Sort >= 0 {
		updates["sort"] = req.Sort
	}
	if req.Icon != "" {
		updates["icon"] = req.Icon
	}
	if req.IsShow >= 0 {
		updates["is_show"] = req.IsShow
	}
	if req.Status >= 0 {
		updates["status"] = req.Status
	}
	if req.UpdateID > 0 {
		updates["update_id"] = req.UpdateID
	}

	if len(updates) == 0 {
		return &backend2.AuthUpdateResponse{
			Success: false,
			Message: "no fields to update",
		}, errors.New("no fields to update")
	}

	if err := h.backendAuthDB.UpdateAuth(req.AuthID, updates); err != nil {
		log.Error("update auth error", "id", req.AuthID, "err", err)
		return &backend2.AuthUpdateResponse{
			Success: false,
			Message: "failed to update auth",
		}, err
	}

	// 重新获取更新后的数据
	updatedAuth, err := h.backendAuthDB.GetByGUID(req.AuthID)
	if err != nil {
		log.Error("get updated auth error", "id", req.AuthID, "err", err)
		return &backend2.AuthUpdateResponse{
			Success: false,
			Message: "failed to get updated auth",
		}, err
	}

	return &backend2.AuthUpdateResponse{
		Success: true,
		Message: "update auth success",
		Auth: &backend2.AuthInfo{
			AuthID:    updatedAuth.Guid,
			AuthName:  updatedAuth.AuthName,
			AuthUrl:   updatedAuth.AuthUrl,
			UserID:    updatedAuth.UserID,
			Pid:       updatedAuth.Pid,
			Sort:      updatedAuth.Sort,
			Icon:      updatedAuth.Icon,
			IsShow:    updatedAuth.IsShow,
			Status:    updatedAuth.Status,
			CreateID:  updatedAuth.CreateID,
			UpdateID:  updatedAuth.UpdateID,
			CreatedAt: updatedAuth.CreatedAt.Unix(),
			UpdatedAt: updatedAuth.UpdatedAt.Unix(),
		},
	}, nil
}

func (h *HandlerSvc) AdminAuthDelete(req backend2.AuthDeleteRequest) (*backend2.AuthDeleteResponse, error) {
	// 检查权限是否存在
	_, err := h.backendAuthDB.GetByGUID(req.AuthID)
	if err != nil {
		log.Error("get auth by id error", "id", req.AuthID, "err", err)
		return &backend2.AuthDeleteResponse{
			Success: false,
			Message: "auth not found",
		}, err
	}

	if err := h.backendAuthDB.DeleteAuth(req.AuthID); err != nil {
		log.Error("delete auth error", "id", req.AuthID, "err", err)
		return &backend2.AuthDeleteResponse{
			Success: false,
			Message: "failed to delete auth",
		}, err
	}

	return &backend2.AuthDeleteResponse{
		Success: true,
		Message: "delete auth success",
	}, nil
}
