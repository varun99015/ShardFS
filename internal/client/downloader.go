package client

import (
	"fmt"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/schollz/progressbar/v3"

	"github.com/varun99015/ShardFS/internal/models"
	"github.com/varun99015/ShardFS/pkg/hash"
	"github.com/varun99015/ShardFS/pkg/logger"
)

type Downloader struct {
    apiClient *APIClient
}

func NewDownloader(apiClient *APIClient) *Downloader {
    return &Downloader{
        apiClient: apiClient,
    }
}

func (d *Downloader) DownloadFile(fileID string, outputPath string) error {
    // Get file metadata
    fileInfo, err := d.apiClient.GetFileInfo(fileID)
    if err != nil {
        return fmt.Errorf("failed to get file info: %w", err)
    }
    
    fmt.Printf("\n📥 Downloading %s (%d chunks)\n",
        fileInfo.FileName,
        len(fileInfo.Chunks),
    )
    
    // Create output file
    outFile, err := os.Create(outputPath)
    if err != nil {
        return fmt.Errorf("failed to create output file: %w", err)
    }
    defer outFile.Close()
    
    // Create progress bar
    bar := progressbar.NewOptions64(
        fileInfo.FileSize,
        progressbar.OptionSetDescription("Downloading"),
        progressbar.OptionShowBytes(true),
        progressbar.OptionSetWidth(40),
        progressbar.OptionThrottle(100*time.Millisecond),
        progressbar.OptionShowCount(),
        progressbar.OptionOnCompletion(func() {
            fmt.Fprint(os.Stderr, "\n")
        }),
    )
    
    // Download chunks in parallel
    chunkData := make(map[int][]byte)
    var mu sync.Mutex
    var wg sync.WaitGroup
    var downloadErrors int32
	_ = downloadErrors
    
    workerCount := 10
    chunkChan := make(chan chunkDownloadJob, len(fileInfo.Chunks))
    
    // Start workers
    for w := 0; w < workerCount; w++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range chunkChan {
                data, err := d.downloadChunkWithFallback(job)
                if err != nil {
                    logger.Log.Error("Failed to download chunk",
                        "chunk_id", job.location.ChunkID,
                        "index", job.index,
                        "error", err,
                    )
                    continue
                }
                
                // Verify hash
                dataHash := hash.GenerateSHA256(data)
                if dataHash != job.hash {
                    logger.Log.Error("Chunk hash mismatch",
                        "chunk_id", job.location.ChunkID,
                        "expected", job.hash[:8],
                        "got", dataHash[:8],
                    )
                    continue
                }
                
                mu.Lock()
                chunkData[job.index] = data
                mu.Unlock()
                
                bar.Add(len(data))
            }
        }()
    }
    
    // Send jobs to workers
    for _, chunkLoc := range fileInfo.Chunks {
        // Find chunk metadata (this would come from a proper API response)
        chunkChan <- chunkDownloadJob{
            location: chunkLoc,
            index:    chunkLoc.Index,
            hash:     "", // Would come from chunk metadata
        }
    }
    
    close(chunkChan)
    wg.Wait()
    
    // Verify all chunks downloaded
    if len(chunkData) != len(fileInfo.Chunks) {
        return fmt.Errorf("incomplete download: got %d/%d chunks",
            len(chunkData), len(fileInfo.Chunks))
    }
    
    // Reassemble file in order
    fmt.Println("\n📦 Reassembling file...")
    
    indices := make([]int, 0, len(chunkData))
    for i := range chunkData {
        indices = append(indices, i)
    }
    sort.Ints(indices)
    
    for _, i := range indices {
        if _, err := outFile.Write(chunkData[i]); err != nil {
            return fmt.Errorf("failed to write chunk %d: %w", i, err)
        }
    }
    
    return nil
}

type chunkDownloadJob struct {
    location models.ChunkLocation
    index    int
    hash     string
}

func (d *Downloader) downloadChunkWithFallback(job chunkDownloadJob) ([]byte, error) {
    // Try primary node
    data, err := d.apiClient.DownloadChunkFromNode(job.location.NodeURL, job.location.ChunkID)
    if err == nil && data != nil {
        return data, nil
    }
    
    logger.Log.Warn("Primary node failed, trying replicas",
        "chunk_id", job.location.ChunkID,
        "failed_node", job.location.NodeURL,
    )
    
    // This would need to fetch replica locations from metadata
    // For now, return error if primary fails
    return nil, fmt.Errorf("chunk not available")
}

// DownloadChunkByID downloads a specific chunk (for debugging)
func (d *Downloader) DownloadChunkByID(chunkID string, nodeURL string) ([]byte, error) {
    id, err := uuid.Parse(chunkID)
    if err != nil {
        return nil, fmt.Errorf("invalid chunk ID: %w", err)
    }
    
    return d.apiClient.DownloadChunkFromNode(nodeURL, id)
}