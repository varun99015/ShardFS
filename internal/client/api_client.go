package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/varun99015/ShardFS/internal/models"
	"github.com/varun99015/ShardFS/pkg/logger"
)

type APIClient struct {
    metadataURL string
    httpClient  *http.Client
}

func NewAPIClient(metadataURL string) *APIClient {
    return &APIClient{
        metadataURL: metadataURL,
        httpClient: &http.Client{
            Timeout: 30 * time.Second,
        },
    }
}

// InitUpload requests upload initialization from metadata server
func (c *APIClient) InitUpload(req *models.UploadRequest) (*models.UploadResponse, error) {
    url := fmt.Sprintf("%s/api/v1/files/init", c.metadataURL)
    
    body, err := json.Marshal(req)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal request: %w", err)
    }
    
    resp, err := c.httpClient.Post(url, "application/json", bytes.NewReader(body))
    if err != nil {
        return nil, fmt.Errorf("failed to call metadata server: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("metadata server error (status %d): %s", resp.StatusCode, string(body))
    }
    
    var uploadResp models.UploadResponse
    if err := json.NewDecoder(resp.Body).Decode(&uploadResp); err != nil {
        return nil, fmt.Errorf("failed to decode response: %w", err)
    }
    
    return &uploadResp, nil
}

// UploadChunkToNode uploads a single chunk to a storage node
func (c *APIClient) UploadChunkToNode(nodeURL string, chunkID uuid.UUID, data []byte) (string, error) {
    url := fmt.Sprintf("%s/api/v1/chunks/%s", nodeURL, chunkID)
    
    resp, err := c.httpClient.Post(url, "application/octet-stream", bytes.NewReader(data))
    if err != nil {
        return "", fmt.Errorf("failed to upload to node %s: %w", nodeURL, err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        return "", fmt.Errorf("node error (status %d): %s", resp.StatusCode, string(body))
    }
    
    var result map[string]string
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return "", fmt.Errorf("failed to decode node response: %w", err)
    }
    
    return result["hash"], nil
}

// DownloadChunkFromNode downloads a chunk from a storage node
func (c *APIClient) DownloadChunkFromNode(nodeURL string, chunkID uuid.UUID) ([]byte, error) {
    url := fmt.Sprintf("%s/api/v1/chunks/%s", nodeURL, chunkID)
    
    resp, err := c.httpClient.Get(url)
    if err != nil {
        return nil, fmt.Errorf("failed to download from node %s: %w", nodeURL, err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode == http.StatusNotFound {
        return nil, nil // Chunk not found on this node
    }
    
    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("node error (status %d): %s", resp.StatusCode, string(body))
    }
    
    return io.ReadAll(resp.Body)
}

// GetFileInfo retrieves file metadata
func (c *APIClient) GetFileInfo(fileID string) (*models.DownloadResponse, error) {
    url := fmt.Sprintf("%s/api/v1/files/%s", c.metadataURL, fileID)
    
    resp, err := c.httpClient.Get(url)
    if err != nil {
        return nil, fmt.Errorf("failed to get file info: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("file not found (status %d)", resp.StatusCode)
    }
    
    var fileInfo models.DownloadResponse
    if err := json.NewDecoder(resp.Body).Decode(&fileInfo); err != nil {
        return nil, fmt.Errorf("failed to decode file info: %w", err)
    }
    
    return &fileInfo, nil
}

// ListFiles retrieves all files
func (c *APIClient) ListFiles() ([]models.File, error) {
    url := fmt.Sprintf("%s/api/v1/files", c.metadataURL)
    
    resp, err := c.httpClient.Get(url)
    if err != nil {
        return nil, fmt.Errorf("failed to list files: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("server error (status %d)", resp.StatusCode)
    }
    
    var files []models.File
    if err := json.NewDecoder(resp.Body).Decode(&files); err != nil {
        return nil, fmt.Errorf("failed to decode response: %w", err)
    }
    
    return files, nil
}

// DeleteFile deletes a file
func (c *APIClient) DeleteFile(fileID string) error {
    url := fmt.Sprintf("%s/api/v1/files/%s", c.metadataURL, fileID)
    
    req, err := http.NewRequest("DELETE", url, nil)
    if err != nil {
        return err
    }
    
    resp, err := c.httpClient.Do(req)
    if err != nil {
        return fmt.Errorf("failed to delete file: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("delete failed (status %d)", resp.StatusCode)
    }
    
    return nil
}

// GetNodes retrieves storage node status
func (c *APIClient) GetNodes() ([]models.StorageNode, error) {
    url := fmt.Sprintf("%s/api/v1/nodes", c.metadataURL)
    
    resp, err := c.httpClient.Get(url)
    if err != nil {
        return nil, fmt.Errorf("failed to get nodes: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("server error (status %d)", resp.StatusCode)
    }
    
    var nodes []models.StorageNode
    if err := json.NewDecoder(resp.Body).Decode(&nodes); err != nil {
        return nil, fmt.Errorf("failed to decode response: %w", err)
    }
    
    return nodes, nil
}

// NotifyUploadComplete tells metadata server that upload is done
func (c *APIClient) NotifyUploadComplete(fileID uuid.UUID) error {
    url := fmt.Sprintf("%s/api/v1/files/%s/complete", c.metadataURL, fileID)
    
    req, err := http.NewRequest("POST", url, nil)
    if err != nil {
        return err
    }
    
    resp, err := c.httpClient.Do(req)
    if err != nil {
        return fmt.Errorf("failed to notify completion: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("notification failed (status %d)", resp.StatusCode)
    }
    
    return nil
}

// HealthCheck checks if metadata server is reachable
func (c *APIClient) HealthCheck() bool {
    url := fmt.Sprintf("%s/health", c.metadataURL)
    
    resp, err := c.httpClient.Get(url)
    if err != nil {
        logger.Log.Error("Health check failed", "error", err)
        return false
    }
    defer resp.Body.Close()
    
    return resp.StatusCode == http.StatusOK
}