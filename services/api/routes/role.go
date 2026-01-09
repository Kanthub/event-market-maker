package routes

import (
	"encoding/json"
	"net/http"

	"github.com/ethereum/go-ethereum/log"

	"github.com/dapplink-labs/event-market-maker/services/api/models/backend"
)

// GetRoleListHandler godoc
// @Summary Get role list
// @Description Get paginated list of roles
// @Tags Role
// @Accept json
// @Produce json
// @Param request body backend.GetRoleListRequest true "Role list query parameters"
// @Success 200 {object} backend.GetRoleListResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /role/list [post]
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

// CreateRoleHandler godoc
// @Summary Create role
// @Description Create a new role
// @Tags Role
// @Accept json
// @Produce json
// @Param request body backend.CreateRoleRequest true "Role creation data"
// @Success 200 {object} backend.CreateRoleResponse
// @Failure 400 {object} backend.CreateRoleResponse
// @Failure 500 {object} map[string]string
// @Router /role/create [post]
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

// UpdateRoleHandler godoc
// @Summary Update role
// @Description Update an existing role
// @Tags Role
// @Accept json
// @Produce json
// @Param request body backend.UpdateRoleRequest true "Role update data"
// @Success 200 {object} backend.UpdateRoleResponse
// @Failure 400 {object} backend.UpdateRoleResponse
// @Failure 500 {object} map[string]string
// @Router /role/update [post]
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

// DeleteRoleHandler godoc
// @Summary Delete role
// @Description Delete a role by GUID
// @Tags Role
// @Accept json
// @Produce json
// @Param request body backend.DeleteRoleRequest true "Role GUID to delete"
// @Success 200 {object} backend.DeleteRoleResponse
// @Failure 400 {object} backend.DeleteRoleResponse
// @Failure 500 {object} map[string]string
// @Router /role/delete [post]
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

// GetRoleInfoHandler godoc
// @Summary Get role info
// @Description Get detailed information of a role by GUID
// @Tags Role
// @Accept json
// @Produce json
// @Param request body backend.GetRoleInfoRequest true "Role GUID"
// @Success 200 {object} backend.GetRoleInfoResponse
// @Failure 400 {object} backend.GetRoleInfoResponse
// @Failure 500 {object} map[string]string
// @Router /role/info [post]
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
