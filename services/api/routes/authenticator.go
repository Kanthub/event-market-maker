package routes

import (
	"encoding/json"
	"net/http"

	"github.com/ethereum/go-ethereum/log"

	"github.com/dapplink-labs/event-market-maker/services/api/models"
)

// GenerateTOTPHandler godoc
// @Summary Generate TOTP secret
// @Description Generate a TOTP secret with 60-second period
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body models.GenerateTOTPRequest true "Generate TOTP request"
// @Success 200 {object} models.GenerateTOTPResponse "Generation successful"
// @Failure 400 {object} string "Invalid request parameters"
// @Failure 500 {object} string "Internal server error"
// @Router /authenticator/generate [post]
func (rs *Routes) GenerateTOTPHandler(w http.ResponseWriter, r *http.Request) {
	var req models.GenerateTOTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	resp, err := rs.svc.GenerateTOTP(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = jsonResponse(w, resp, http.StatusOK)
	if err != nil {
		log.Error("Error writing response", "err", err.Error())
	}
}

// VerifyTOTPHandler godoc
// @Summary Verify TOTP code
// @Description Verify a TOTP code with 60-second period
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body models.VerifyTOTPRequest true "Verify TOTP request"
// @Success 200 {object} models.VerifyTOTPResponse "Verification successful"
// @Failure 400 {object} string "Invalid request parameters"
// @Failure 500 {object} string "Internal server error"
// @Router /authenticator/verify [post]
func (rs *Routes) VerifyTOTPHandler(w http.ResponseWriter, r *http.Request) {
	var req models.VerifyTOTPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	resp, err := rs.svc.VerifyTOTP(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	err = jsonResponse(w, resp, http.StatusOK)
	if err != nil {
		log.Error("Error writing response", "err", err.Error())
	}
}
