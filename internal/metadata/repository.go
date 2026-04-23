package metadata

import (
    "database/sql"
    "fmt"
    "time"
    
    "github.com/google/uuid"
    _ "github.com/lib/pq"
    
    "github.com/varun99015/ShardFS/internal/models"
    "github.com/varun99015/ShardFS/pkg/logger"
)

type Repository struct {
    db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
    return &Repository{db: db}
}

// CreateTables initializes database schema
func (r *Repository) CreateTables() error {
    queries := []string{
        `CREATE TABLE IF NOT EXISTS files (
            id UUID PRIMARY KEY,
            name VARCHAR(255) NOT NULL,
            size BIGINT NOT NULL,
            hash VARCHAR(64) NOT NULL,
            chunk_count INTEGER NOT NULL,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        )`,
        
        `CREATE TABLE IF NOT EXISTS chunks (
            id UUID PRIMARY KEY,
            file_id UUID REFERENCES files(id) ON DELETE CASCADE,
            index INTEGER NOT NULL,
            size BIGINT NOT NULL,
            hash VARCHAR(64) NOT NULL,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            UNIQUE(file_id, index)
        )`,
        
        `CREATE TABLE IF NOT EXISTS storage_nodes (
            id VARCHAR(255) PRIMARY KEY,
            url VARCHAR(255) NOT NULL,
            status VARCHAR(50) DEFAULT 'inactive',
            last_heartbeat TIMESTAMP,
            total_space BIGINT DEFAULT 0,
            used_space BIGINT DEFAULT 0,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        )`,
        
        `CREATE TABLE IF NOT EXISTS chunk_locations (
            id UUID PRIMARY KEY,
            chunk_id UUID REFERENCES chunks(id) ON DELETE CASCADE,
            node_id VARCHAR(255) REFERENCES storage_nodes(id) ON DELETE CASCADE,
            node_url VARCHAR(255) NOT NULL,
            is_active BOOLEAN DEFAULT TRUE,
            UNIQUE(chunk_id, node_id)
        )`,
    }
    
    for _, query := range queries {
        if _, err := r.db.Exec(query); err != nil {
            return fmt.Errorf("failed to create table: %w", err)
        }
    }
    
    logger.Log.Info("Database tables created successfully")
    return nil
}

// CreateFile inserts a new file record
func (r *Repository) CreateFile(file *models.File) error {
    query := `INSERT INTO files (id, name, size, hash, chunk_count) 
              VALUES ($1, $2, $3, $4, $5)`
    
    _, err := r.db.Exec(query, file.ID, file.Name, file.Size, file.Hash, file.ChunkCount)
    return err
}

// GetFile retrieves a file by ID
func (r *Repository) GetFile(id uuid.UUID) (*models.File, error) {
    query := `SELECT id, name, size, hash, chunk_count, created_at, updated_at 
              FROM files WHERE id = $1`
    
    file := &models.File{}
    err := r.db.QueryRow(query, id).Scan(
        &file.ID, &file.Name, &file.Size, &file.Hash, 
        &file.ChunkCount, &file.CreatedAt, &file.UpdatedAt,
    )
    
    if err == sql.ErrNoRows {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    
    return file, nil
}

// CreateChunk inserts a chunk record
func (r *Repository) CreateChunk(chunk *models.Chunk) error {
    query := `INSERT INTO chunks (id, file_id, index, size, hash) 
              VALUES ($1, $2, $3, $4, $5)`
    
    _, err := r.db.Exec(query, chunk.ID, chunk.FileID, chunk.Index, chunk.Size, chunk.Hash)
    return err
}

// CreateChunkLocation maps chunk to storage node
func (r *Repository) CreateChunkLocation(location *models.ChunkLocation) error {
    query := `INSERT INTO chunk_locations (id, chunk_id, node_id, node_url) 
              VALUES ($1, $2, $3, $4)`
    
    _, err := r.db.Exec(query, location.ID, location.ChunkID, location.NodeID, location.NodeURL)
    return err
}

// GetActiveStorageNodes returns all active nodes
func (r *Repository) GetActiveStorageNodes() ([]*models.StorageNode, error) {
    query := `SELECT id, url, status, last_heartbeat, total_space, used_space, created_at 
              FROM storage_nodes WHERE status = 'active'`
    
    rows, err := r.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var nodes []*models.StorageNode
    for rows.Next() {
        node := &models.StorageNode{}
        err := rows.Scan(&node.ID, &node.URL, &node.Status, &node.LastHeartbeat,
            &node.TotalSpace, &node.UsedSpace, &node.CreatedAt)
        if err != nil {
            return nil, err
        }
        nodes = append(nodes, node)
    }
    
    return nodes, nil
}

// RegisterStorageNode adds or updates a storage node
func (r *Repository) RegisterStorageNode(node *models.StorageNode) error {
    query := `INSERT INTO storage_nodes (id, url, status, last_heartbeat, total_space, used_space) 
              VALUES ($1, $2, $3, $4, $5, $6)
              ON CONFLICT (id) DO UPDATE SET 
              status = $3, last_heartbeat = $4, total_space = $5, used_space = $6`
    
    _, err := r.db.Exec(query, node.ID, node.URL, node.Status, 
        time.Now(), node.TotalSpace, node.UsedSpace)
    return err
}

// GetChunkLocations retrieves all locations for a chunk
func (r *Repository) GetChunkLocations(chunkID uuid.UUID) ([]*models.ChunkLocation, error) {
    query := `SELECT id, chunk_id, node_id, node_url, is_active 
              FROM chunk_locations WHERE chunk_id = $1 AND is_active = TRUE`
    
    rows, err := r.db.Query(query, chunkID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var locations []*models.ChunkLocation
    for rows.Next() {
        loc := &models.ChunkLocation{}
        err := rows.Scan(&loc.ID, &loc.ChunkID, &loc.NodeID, &loc.NodeURL, &loc.IsActive)
        if err != nil {
            return nil, err
        }
        locations = append(locations, loc)
    }
    
    return locations, nil
}

// GetFileChunks retrieves all chunks for a file in order
func (r *Repository) GetFileChunks(fileID uuid.UUID) ([]*models.Chunk, error) {
    query := `SELECT id, file_id, index, size, hash, created_at 
              FROM chunks WHERE file_id = $1 ORDER BY index`
    
    rows, err := r.db.Query(query, fileID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var chunks []*models.Chunk
    for rows.Next() {
        chunk := &models.Chunk{}
        err := rows.Scan(&chunk.ID, &chunk.FileID, &chunk.Index, 
            &chunk.Size, &chunk.Hash, &chunk.CreatedAt)
        if err != nil {
            return nil, err
        }
        chunks = append(chunks, chunk)
    }
    
    return chunks, nil
}