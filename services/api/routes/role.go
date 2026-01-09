package routes

import (
	"encoding/json"
	"net/http"

	"github.com/ethereum/go-ethereum/log"

	"github.com/dapplink-labs/event-market-maker/services/api/models/backend"
)

// GetRoleListHandler 获取角色列表
func (rs *Routes) GetRoleListHandler(w http.ResponseWriter, req *http.Request) {
	var request backend.GetRoleListRequest
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		respondError(w, http.StatusBadRequest, "invalid params")
		log.Error("parse params fail", "err", err)
		return
	}

	response, err := rs.svc.GetRoleList(request)
	if err != nil {
		log.Error("get role list fail", "err", err)
		respondError(w, http.StatusInternalServerError, "get role list failed")
		return
	}

	respondJSON(w, http.StatusOK, response)
}

// CreateRoleHandler 创建角色
func (rs *Routes) CreateRoleHandler(w http.ResponseWriter, req *http.Request) {
	var request backend.CreateRoleRequest
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		respondError(w, http.StatusBadRequest, "invalid params")
		log.Error("parse params fail", "err", err)
		return
	}

	response, err := rs.svc.CreateRole(request)
	if err != nil {
		log.Error("create role fail", "err", err)
		respondError(w, http.StatusInternalServerError, "create role failed")
		return
	}

	statusCode := http.StatusOK
	if !response.Success {
		statusCode = http.StatusBadRequest
	}

	respondJSON(w, statusCode, response)
}

// UpdateRoleHandler 更新角色
func (rs *Routes) UpdateRoleHandler(w http.ResponseWriter, req *http.Request) {
	var request backend.UpdateRoleRequest
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		respondError(w, http.StatusBadRequest, "invalid params")
		log.Error("parse params fail", "err", err)
		return
	}

	response, err := rs.svc.UpdateRole(request)
	if err != nil {
		log.Error("update role fail", "err", err)
		respondError(w, http.StatusInternalServerError, "update role failed")
		return
	}

	statusCode := http.StatusOK
	if !response.Success {
		statusCode = http.StatusBadRequest
	}

	respondJSON(w, statusCode, response)
}

// DeleteRoleHandler 删除角色
func (rs *Routes) DeleteRoleHandler(w http.ResponseWriter, req *http.Request) {
	var request backend.DeleteRoleRequest
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		respondError(w, http.StatusBadRequest, "invalid params")
		log.Error("parse params fail", "err", err)
		return
	}

	response, err := rs.svc.DeleteRole(request)
	if err != nil {
		log.Error("delete role fail", "err", err)
		respondError(w, http.StatusInternalServerError, "delete role failed")
		return
	}

	statusCode := http.StatusOK
	if !response.Success {
		statusCode = http.StatusBadRequest
	}

	respondJSON(w, statusCode, response)
}

// GetRoleInfoHandler 获取角色详情
func (rs *Routes) GetRoleInfoHandler(w http.ResponseWriter, req *http.Request) {
	var request backend.GetRoleInfoRequest
	if err := json.NewDecoder(req.Body).Decode(&request); err != nil {
		respondError(w, http.StatusBadRequest, "invalid params")
		log.Error("parse params fail", "err", err)
		return
	}

	response, err := rs.svc.GetRoleInfo(request)
	if err != nil {
		log.Error("get role info fail", "err", err)
		respondError(w, http.StatusInternalServerError, "get role info failed")
		return
	}

	statusCode := http.StatusOK
	if !response.Success {
		statusCode = http.StatusBadRequest
	}

	respondJSON(w, statusCode, response)
}

// 辅助函数
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"message": message,
	})
}
