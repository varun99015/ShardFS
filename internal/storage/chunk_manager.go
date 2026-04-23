package storage

import (
    "fmt"
    "os"
    "path/filepath"
    
    "github.com/google/uuid"
    
    "github.com/varun99015/ShardFS/pkg/hash"
    "github.com/varun99015/ShardFS/pkg/logger"
)

type ChunkManager struct {
    dataDir string
}

func NewChunkManager(dataDir string) (*ChunkManager, error) {
    if err := os.MkdirAll(dataDir, 0755); err != nil {
        return nil, fmt.Errorf("failed to create data directory: %w", err)
    }
    
    return &ChunkManager{dataDir: dataDir}, nil
}

func (cm *ChunkManager) SaveChunk(chunkID uuid.UUID, data []byte) (string, error) {
    dataHash := hash.GenerateSHA256(data)
    chunkPath := cm.getChunkPath(chunkID)
    
    if err := os.MkdirAll(filepath.Dir(chunkPath), 0755); err != nil {
        return "", fmt.Errorf("failed to create chunk directory: %w", err)
    }
    
    if err := os.WriteFile(chunkPath, data, 0644); err != nil {
        return "", fmt.Errorf("failed to write chunk: %w", err)
    }
    
    logger.Log.Infow("Chunk saved",
        "chunk_id", chunkID.String(),
        "path", chunkPath,
        "size_bytes", len(data),
        "hash", dataHash[:8]+"...",
    )
    
    return dataHash, nil
}

func (cm *ChunkManager) GetChunk(chunkID uuid.UUID) ([]byte, error) {
    chunkPath := cm.getChunkPath(chunkID)
    
    data, err := os.ReadFile(chunkPath)
    if err != nil {
        if os.IsNotExist(err) {
            return nil, fmt.Errorf("chunk not found: %s", chunkID)
        }
        return nil, fmt.Errorf("failed to read chunk: %w", err)
    }
    
    expectedHash := hash.GenerateSHA256(data)
    
    logger.Log.Infow("Chunk retrieved",
        "chunk_id", chunkID.String(),
        "size_bytes", len(data),
        "hash", expectedHash[:8]+"...",
    )
    
    return data, nil
}

func (cm *ChunkManager) DeleteChunk(chunkID uuid.UUID) error {
    chunkPath := cm.getChunkPath(chunkID)
    
    if err := os.Remove(chunkPath); err != nil && !os.IsNotExist(err) {
        return fmt.Errorf("failed to delete chunk: %w", err)
    }
    
    logger.Log.Infow("Chunk deleted", "chunk_id", chunkID.String())
    return nil
}

func (cm *ChunkManager) ChunkExists(chunkID uuid.UUID) bool {
    chunkPath := cm.getChunkPath(chunkID)
    _, err := os.Stat(chunkPath)
    return err == nil
}

func (cm *ChunkManager) GetStorageStats() (totalSpace int64, usedSpace int64, err error) {
    var total int64
    err = filepath.Walk(cm.dataDir, func(_ string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        if !info.IsDir() {
            total += info.Size()
        }
        return nil
    })
    
    return 1024 * 1024 * 1024 * 10, total, err
}

func (cm *ChunkManager) getChunkPath(chunkID uuid.UUID) string {
    idStr := chunkID.String()
    prefix := idStr[:2]
    return filepath.Join(cm.dataDir, prefix, idStr)
}