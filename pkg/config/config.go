package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
    // Metadata Service
    MetadataPort string
    DBHost       string
    DBPort       string
    DBUser       string
    DBPassword   string
    DBName       string
    
    // Storage Node
    StoragePort    string
    StorageDataDir string
    
    // Chunk Settings
    ChunkSizeMB      int
    ReplicationFactor int
}

func Load() (*Config, error) {
    _ = godotenv.Load() // Ignore error if .env doesn't exist
    
    chunkSize, _ := strconv.Atoi(getEnv("CHUNK_SIZE_MB", "4"))
    replicationFactor, _ := strconv.Atoi(getEnv("REPLICATION_FACTOR", "3"))
    
    return &Config{
        MetadataPort:     getEnv("METADATA_PORT", "8000"),
        DBHost:          getEnv("DB_HOST", "localhost"),
        DBPort:          getEnv("DB_PORT", "5432"),
        DBUser:          getEnv("DB_USER", "postgres"),
        DBPassword:      getEnv("DB_PASSWORD", "Varun%40%23%249901"),
        DBName:          getEnv("DB_NAME", "dfs_metadata"),
        StoragePort:     getEnv("STORAGE_PORT", "9001"),
        StorageDataDir:  getEnv("STORAGE_DATA_DIR", "./storage-data"),
        ChunkSizeMB:     chunkSize,
        ReplicationFactor: replicationFactor,
    }, nil
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}