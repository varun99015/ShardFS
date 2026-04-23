package metadata

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/varun99015/ShardFS/internal/models"
	"github.com/varun99015/ShardFS/pkg/logger"
)

type Handler struct {
    service *Service
}

func NewHandler(service *Service) *Handler {
    return &Handler{service: service}
}

// InitUpload handles POST /api/v1/files/init
func (h *Handler) InitUpload(w http.ResponseWriter, r *http.Request) {
    var req models.UploadRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        h.respondError(w, http.StatusBadRequest, "Invalid request body")
        return
    }
    
    response, err := h.service.InitializeUpload(&req)
    if err != nil {
        logger.Log.Error("Failed to initialize upload", "error", err)
        h.respondError(w, http.StatusInternalServerError, err.Error())
        return
    }
    
    h.respondJSON(w, http.StatusOK, response)
}

// NodeHeartbeat handles POST /api/v1/nodes/heartbeat
func (h *Handler) NodeHeartbeat(w http.ResponseWriter, r *http.Request) {
    var req models.HeartbeatRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        h.respondError(w, http.StatusBadRequest, "Invalid request body")
        return
    }
    
    if err := h.service.RegisterNode(&req); err != nil {
        logger.Log.Error("Failed to register node", "error", err)
        h.respondError(w, http.StatusInternalServerError, err.Error())
        return
    }
    
    h.respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// HealthCheck handles GET /health
func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
    h.respondJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

// GetFile handles GET /api/v1/files/{id}
func (h *Handler) GetFile(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    fileID, err := uuid.Parse(vars["id"])
    if err != nil {
        h.respondError(w, http.StatusBadRequest, "Invalid file ID")
        return
    }
    
    // This would need implementation in service layer
    // For now, return placeholder
    h.respondJSON(w, http.StatusOK, map[string]string{"file_id": fileID.String()})
}

func (h *Handler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func (h *Handler) respondError(w http.ResponseWriter, status int, message string) {
    h.respondJSON(w, status, models.ErrorResponse{
        Error: message,
        Code:  status,
    })
}