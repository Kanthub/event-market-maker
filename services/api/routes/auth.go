package routes

import (
	"encoding/json"
	"net/http"

	"github.com/ethereum/go-ethereum/log"

	"github.com/dapplink-labs/event-market-maker/services/api/models/backend"
)

func (rs *Routes) AdminAuthListHandler(w http.ResponseWriter, req *http.Request) {
	var authListReq backend.AuthListRequest
	if err := json.NewDecoder(req.Body).Decode(&authListReq); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(backend.AuthListResponse{
			Success: false,
			Message: "invalid request body",
		})
		log.Error("parse params fail", "err", err)
		return
	}

	response, err := rs.svc.AdminAuthList(authListReq)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(backend.AuthListResponse{
			Success: false,
			Message: "failed to get auth list",
		})
		log.Error("admin auth list fail", "err", err)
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

func (rs *Routes) AdminAuthCreateHandler(w http.ResponseWriter, req *http.Request) {
	var createReq backend.AuthCreateRequest
	if err := json.NewDecoder(req.Body).Decode(&createReq); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(backend.AuthCreateResponse{
			Success: false,
			Message: "invalid request body",
		})
		log.Error("parse params fail", "err", err)
		return
	}

	response, err := rs.svc.AdminAuthCreate(createReq)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(backend.AuthCreateResponse{
			Success: false,
			Message: "failed to create auth",
		})
		log.Error("admin auth create fail", "err", err)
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

func (rs *Routes) AdminAuthUpdateHandler(w http.ResponseWriter, req *http.Request) {
	var updateReq backend.AuthUpdateRequest
	if err := json.NewDecoder(req.Body).Decode(&updateReq); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(backend.AuthUpdateResponse{
			Success: false,
			Message: "invalid request body",
		})
		log.Error("parse params fail", "err", err)
		return
	}

	response, err := rs.svc.AdminAuthUpdate(updateReq)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(backend.AuthUpdateResponse{
			Success: false,
			Message: "failed to update auth",
		})
		log.Error("admin auth update fail", "err", err)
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

func (rs *Routes) AdminAuthDeleteHandler(w http.ResponseWriter, req *http.Request) {
	var deleteReq backend.AuthDeleteRequest
	if err := json.NewDecoder(req.Body).Decode(&deleteReq); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(backend.AuthDeleteResponse{
			Success: false,
			Message: "invalid request body",
		})
		log.Error("parse params fail", "err", err)
		return
	}

	response, err := rs.svc.AdminAuthDelete(deleteReq)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(backend.AuthDeleteResponse{
			Success: false,
			Message: "failed to delete auth",
		})
		log.Error("admin auth delete fail", "err", err)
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
