package storage

import (
    "encoding/json"
    "io"
    "net/http"
    
    "github.com/google/uuid"
    "github.com/gorilla/mux"
    
    "github.com/varun99015/ShardFS/pkg/logger"
)

type Handler struct {
    chunkManager *ChunkManager
    nodeID       string
    nodeURL      string
}

func NewHandler(chunkManager *ChunkManager, nodeID, nodeURL string) *Handler {
    return &Handler{
        chunkManager: chunkManager,
        nodeID:       nodeID,
        nodeURL:      nodeURL,
    }
}

func (h *Handler) UploadChunk(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    chunkID, err := uuid.Parse(vars["id"])
    if err != nil {
        h.respondError(w, http.StatusBadRequest, "Invalid chunk ID")
        return
    }
    
    data, err := io.ReadAll(r.Body)
    if err != nil {
        logger.Log.Errorw("Failed to read chunk data", "error", err)
        h.respondError(w, http.StatusInternalServerError, "Failed to read data")
        return
    }
    
    hash, err := h.chunkManager.SaveChunk(chunkID, data)
    if err != nil {
        logger.Log.Errorw("Failed to save chunk", "chunk_id", chunkID.String(), "error", err)
        h.respondError(w, http.StatusInternalServerError, "Failed to save chunk")
        return
    }
    
    h.respondJSON(w, http.StatusOK, map[string]string{
        "chunk_id": chunkID.String(),
        "hash":     hash,
        "node_id":  h.nodeID,
    })
}

func (h *Handler) DownloadChunk(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    chunkID, err := uuid.Parse(vars["id"])
    if err != nil {
        h.respondError(w, http.StatusBadRequest, "Invalid chunk ID")
        return
    }
    
    data, err := h.chunkManager.GetChunk(chunkID)
    if err != nil {
        logger.Log.Errorw("Failed to get chunk", "chunk_id", chunkID.String(), "error", err)
        h.respondError(w, http.StatusNotFound, "Chunk not found")
        return
    }
    
    w.Header().Set("Content-Type", "application/octet-stream")
    w.WriteHeader(http.StatusOK)
    w.Write(data)
}

func (h *Handler) DeleteChunk(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    chunkID, err := uuid.Parse(vars["id"])
    if err != nil {
        h.respondError(w, http.StatusBadRequest, "Invalid chunk ID")
        return
    }
    
    if err := h.chunkManager.DeleteChunk(chunkID); err != nil {
        logger.Log.Errorw("Failed to delete chunk", "chunk_id", chunkID.String(), "error", err)
        h.respondError(w, http.StatusInternalServerError, "Failed to delete chunk")
        return
    }
    
    h.respondJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
    totalSpace, usedSpace, _ := h.chunkManager.GetStorageStats()
    
    h.respondJSON(w, http.StatusOK, map[string]interface{}{
        "status":      "healthy",
        "node_id":     h.nodeID,
        "total_space": totalSpace,
        "used_space":  usedSpace,
    })
}

func (h *Handler) GetNodeInfo(w http.ResponseWriter, r *http.Request) {
    totalSpace, usedSpace, _ := h.chunkManager.GetStorageStats()
    
    h.respondJSON(w, http.StatusOK, map[string]interface{}{
        "node_id":     h.nodeID,
        "node_url":    h.nodeURL,
        "total_space": totalSpace,
        "used_space":  usedSpace,
    })
}

func (h *Handler) respondJSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func (h *Handler) respondError(w http.ResponseWriter, status int, message string) {
    h.respondJSON(w, status, map[string]string{"error": message})
}