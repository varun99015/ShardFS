package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"

	"github.com/varun99015/ShardFS/internal/metadata"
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
    
    // Connect to database
    connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)
    
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        logger.Log.Fatal("Failed to connect to database", "error", err)
    }
    defer db.Close()
    
    // Test connection
    if err := db.Ping(); err != nil {
        logger.Log.Fatal("Database ping failed", "error", err)
    }
    
    logger.Log.Info("Connected to database")
    
    // Initialize repository and create tables
    repo := metadata.NewRepository(db)
    if err := repo.CreateTables(); err != nil {
        logger.Log.Fatal("Failed to create tables", "error", err)
    }
    
    // Initialize service and handler
    service := metadata.NewService(repo, cfg.ChunkSizeMB, cfg.ReplicationFactor)
    handler := metadata.NewHandler(service)
    
    // Start server
    server := metadata.NewServer(cfg.MetadataPort, handler)
    if err := server.Start(); err != nil {
        logger.Log.Fatal("Server error", "error", err)
    }
}