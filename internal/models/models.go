package models

import (
    "time"
    
    "github.com/google/uuid"
)

// File represents a stored file
type File struct {
    ID         uuid.UUID `json:"id"`
    Name       string    `json:"name"`
    Size       int64     `json:"size"`
    Hash       string    `json:"hash"`
    ChunkCount int       `json:"chunk_count"`
    CreatedAt  time.Time `json:"created_at"`
    UpdatedAt  time.Time `json:"updated_at"`
}

// Chunk represents a file chunk
type Chunk struct {
    ID        uuid.UUID `json:"id"`
    FileID    uuid.UUID `json:"file_id"`
    Index     int       `json:"index"`
    Size      int64     `json:"size"`
    Hash      string    `json:"hash"`
    CreatedAt time.Time `json:"created_at"`
}

// ChunkLocation maps chunk to storage node
type ChunkLocation struct {
    ID       uuid.UUID `json:"id"`
    ChunkID  uuid.UUID `json:"chunk_id"`
    NodeID   string    `json:"node_id"`
    NodeURL  string    `json:"node_url"`
    IsActive bool      `json:"is_active"`
    Index    int       `json:"index"` // ADDED: Missing field
}

// StorageNode represents a storage node
type StorageNode struct {
    ID            string    `json:"id"`
    URL           string    `json:"url"`
    Status        string    `json:"status"` // active, inactive, dead
    LastHeartbeat time.Time `json:"last_heartbeat"`
    TotalSpace    int64     `json:"total_space"`
    UsedSpace     int64     `json:"used_space"`
    CreatedAt     time.Time `json:"created_at"`
}

// UploadRequest represents file upload request
type UploadRequest struct {
    FileName string `json:"file_name"`
    FileSize int64  `json:"file_size"`
    FileHash string `json:"file_hash"`
}

// UploadResponse represents upload initialization response
type UploadResponse struct {
    FileID    uuid.UUID         `json:"file_id"`
    ChunkSize int               `json:"chunk_size"`
    Chunks    []ChunkAssignment `json:"chunks"`
}

// ChunkAssignment tells client where to upload a chunk
type ChunkAssignment struct {
    ChunkID  uuid.UUID `json:"chunk_id"`
    Index    int       `json:"index"`
    NodeURLs []string  `json:"node_urls"` // Replica locations
}

// DownloadResponse represents download info
type DownloadResponse struct {
    FileID   uuid.UUID       `json:"file_id"`
    FileName string          `json:"file_name"`
    FileSize int64           `json:"file_size"`
    Chunks   []ChunkLocation `json:"chunks"`
}

// HeartbeatRequest from storage node to metadata
type HeartbeatRequest struct {
    NodeID     string `json:"node_id"`
    NodeURL    string `json:"node_url"`
    TotalSpace int64  `json:"total_space"`
    UsedSpace  int64  `json:"used_space"`
}

// ErrorResponse for API errors
type ErrorResponse struct {
    Error   string `json:"error"`
    Code    int    `json:"code"`
    TraceID string `json:"trace_id,omitempty"`
}