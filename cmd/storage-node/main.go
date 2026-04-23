package main

import (
	"fmt"
	"log"

	"github.com/google/uuid"

	"github.com/varun99015/ShardFS/internal/storage"
	"github.com/varun99015/ShardFS/pkg/config"
	"github.com/varun99015/ShardFS/pkg/logger"
)

func main() {
    // Initialize logger
    if err := logger.Init("info"); err != nil {
        log.Fatalf("Failed to initialize logger: %v", err)
    }
    defer logger.Sync()
    
    // Load configuration
    cfg, err := config.Load()
    if err != nil {
        logger.Log.Fatal("Failed to load config", "error", err)
    }
    
    // Generate node ID (or read from env)
    nodeID := fmt.Sprintf("node-%s", uuid.New().String()[:8])
    nodeURL := fmt.Sprintf("http://localhost:%s", cfg.StoragePort)
    
    logger.Log.Info("Starting storage node", "node_id", nodeID, "port", cfg.StoragePort)
    
    // Initialize chunk manager
    chunkManager, err := storage.NewChunkManager(cfg.StorageDataDir)
    if err != nil {
        logger.Log.Fatal("Failed to initialize chunk manager", "error", err)
    }
    
    // Initialize handler and server
    handler := storage.NewHandler(chunkManager, nodeID, nodeURL)
    server := storage.NewServer(cfg.StoragePort, handler)
    
    if err := server.Start(); err != nil {
        logger.Log.Fatal("Server error", "error", err)
    }
}