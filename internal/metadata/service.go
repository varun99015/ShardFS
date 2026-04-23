package metadata

import (
	"fmt"
	"math"

	"github.com/google/uuid"

	"github.com/varun99015/ShardFS/internal/models"
	"github.com/varun99015/ShardFS/pkg/logger"
)

type Service struct {
    repo              *Repository
    chunkSize         int
    replicationFactor int
}

func NewService(repo *Repository, chunkSizeMB, replicationFactor int) *Service {
    return &Service{
        repo:              repo,
        chunkSize:         chunkSizeMB * 1024 * 1024, // Convert to bytes
        replicationFactor: replicationFactor,
    }
}

// InitializeUpload prepares file metadata and chunk assignments
func (s *Service) InitializeUpload(req *models.UploadRequest) (*models.UploadResponse, error) {
    logger.Log.Info("Initializing upload", "file_name", req.FileName, "size", req.FileSize)
    
    // Get active storage nodes
    nodes, err := s.repo.GetActiveStorageNodes()
    if err != nil {
        return nil, fmt.Errorf("failed to get storage nodes: %w", err)
    }
    
    if len(nodes) < s.replicationFactor {
        return nil, fmt.Errorf("not enough storage nodes available (need %d, have %d)", 
            s.replicationFactor, len(nodes))
    }
    
    // Create file record
    fileID := uuid.New()
    chunkCount := int(math.Ceil(float64(req.FileSize) / float64(s.chunkSize)))
    
    file := &models.File{
        ID:         fileID,
        Name:       req.FileName,
        Size:       req.FileSize,
        Hash:       req.FileHash,
        ChunkCount: chunkCount,
    }
    
    if err := s.repo.CreateFile(file); err != nil {
        return nil, fmt.Errorf("failed to create file record: %w", err)
    }
    
    // Prepare chunk assignments
    response := &models.UploadResponse{
        FileID:    fileID,
        ChunkSize: s.chunkSize,
        Chunks:    make([]models.ChunkAssignment, chunkCount),
    }
    
    for i := 0; i < chunkCount; i++ {
        chunkID := uuid.New()
        
        // Create chunk record
        chunkSize := s.chunkSize
        if i == chunkCount-1 {
            chunkSize = int(req.FileSize) - (i * s.chunkSize)
        }
        
        chunk := &models.Chunk{
            ID:     chunkID,
            FileID: fileID,
            Index:  i,
            Size:   int64(chunkSize),
            Hash:   "", // Will be filled after upload
        }
        
        if err := s.repo.CreateChunk(chunk); err != nil {
            return nil, fmt.Errorf("failed to create chunk record: %w", err)
        }
        
        // Select nodes for this chunk (simple round-robin with replication)
        nodeURLs := make([]string, s.replicationFactor)
        for j := 0; j < s.replicationFactor; j++ {
            nodeIndex := (i + j) % len(nodes)
            nodeURLs[j] = nodes[nodeIndex].URL
            
            // Create chunk location record
            location := &models.ChunkLocation{
                ID:      uuid.New(),
                ChunkID: chunkID,
                NodeID:  nodes[nodeIndex].ID,
                NodeURL: nodes[nodeIndex].URL,
            }
            
            if err := s.repo.CreateChunkLocation(location); err != nil {
                logger.Log.Error("Failed to create chunk location", 
                    "chunk_id", chunkID, "node", nodes[nodeIndex].ID, "error", err)
            }
        }
        
        response.Chunks[i] = models.ChunkAssignment{
            ChunkID:  chunkID,
            Index:    i,
            NodeURLs: nodeURLs,
        }
    }
    
    logger.Log.Info("Upload initialized", "file_id", fileID, "chunks", chunkCount)
    return response, nil
}

// RegisterNode registers a new storage node or updates heartbeat
func (s *Service) RegisterNode(req *models.HeartbeatRequest) error {
    node := &models.StorageNode{
        ID:         req.NodeID,
        URL:        req.NodeURL,
        Status:     "active",
        TotalSpace: req.TotalSpace,
        UsedSpace:  req.UsedSpace,
    }
    
    return s.repo.RegisterStorageNode(node)
}