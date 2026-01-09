package routes

import (
	"encoding/json"
	"net/http"

	"github.com/ethereum/go-ethereum/log"

	"github.com/dapplink-labs/event-market-maker/services/api/models/backend"
)

// AdminLoginHandler godoc
// @Summary Admin login
// @Description Admin user login with username and password
// @Tags Admin
// @Accept json
// @Produce json
// @Param request body backend.AdminLoginRequest true "Login credentials"
// @Success 200 {object} backend.AdminLoginResponse
// @Failure 400 {object} backend.AdminLoginResponse
// @Failure 500 {object} backend.AdminLoginResponse
// @Router /admin/login [post]
func (rs *Routes) AdminLoginHandler(w http.ResponseWriter, req *http.Request) {
	var loginReq backend.AdminLoginRequest
	if err := json.NewDecoder(req.Body).Decode(&loginReq); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(backend.AdminLoginResponse{
			Success: false,
			Message: "invalid params",
		})
		log.Error("parse params fail", "err", err)
		return
	}

	response, err := rs.svc.AdminUserLogin(loginReq)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(backend.AdminLoginResponse{
			Success: false,
			Message: "login fail, try again later",
		})
		log.Error("admin user login fail", "err", err)
		return
	}

	statusCode := http.StatusOK
	if !response.Success {
		statusCode = http.StatusBadRequest
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

// AdminLogoutHandler godoc
// @Summary Admin logout
// @Description Admin user logout
// @Tags Admin
// @Accept json
// @Produce json
// @Param request body backend.AdminLogoutRequest true "Logout request"
// @Success 200 {object} backend.AdminLogoutResponse
// @Failure 400 {object} backend.AdminLogoutResponse
// @Router /admin/logout [post]
func (r *Routes) AdminLogoutHandler(w http.ResponseWriter, req *http.Request) {
	var logoutReq backend.AdminLogoutRequest
	if err := json.NewDecoder(req.Body).Decode(&logoutReq); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(backend.AdminLoginResponse{
			Success: false,
			Message: "invalid request body",
		})
		return
	}

	response, _ := r.svc.AdminLogout(logoutReq)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
