package client

import (
	"fmt"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/schollz/progressbar/v3"

	"github.com/varun99015/ShardFS/internal/models"
	"github.com/varun99015/ShardFS/pkg/hash"
	"github.com/varun99015/ShardFS/pkg/logger"
)

type Uploader struct {
    apiClient *APIClient
    chunkSize int
}

func NewUploader(apiClient *APIClient, chunkSize int) *Uploader {
    return &Uploader{
        apiClient: apiClient,
        chunkSize: chunkSize,
    }
}

func (u *Uploader) UploadFile(filePath string) (string, error) {
    // Open file
    file, err := os.Open(filePath)
    if err != nil {
        return "", fmt.Errorf("failed to open file: %w", err)
    }
    defer file.Close()
    
    // Get file info
    fileInfo, err := file.Stat()
    if err != nil {
        return "", fmt.Errorf("failed to get file info: %w", err)
    }
    
    // Calculate file hash
    fileHash, err := hash.GenerateFileHash(filePath)
    if err != nil {
        return "", fmt.Errorf("failed to hash file: %w", err)
    }
    
    logger.Log.Info("Starting upload",
        "file", fileInfo.Name(),
        "size", fileInfo.Size(),
        "hash", fileHash[:8]+"...",
    )
    
    // Reset file pointer
    file.Seek(0, 0)
    
    // Request upload initialization
    req := &models.UploadRequest{
        FileName: fileInfo.Name(),
        FileSize: fileInfo.Size(),
        FileHash: fileHash,
    }
    
    uploadPlan, err := u.apiClient.InitUpload(req)
    if err != nil {
        return "", fmt.Errorf("failed to initialize upload: %w", err)
    }
    
    fmt.Printf("\n📤 Uploading %s (%d chunks, %d MB each)\n",
        fileInfo.Name(),
        len(uploadPlan.Chunks),
        uploadPlan.ChunkSize/1024/1024,
    )
    
    // Create progress bar
    bar := progressbar.NewOptions64(
        fileInfo.Size(),
        progressbar.OptionSetDescription("Uploading"),
        progressbar.OptionShowBytes(true),
        progressbar.OptionSetWidth(40),
        progressbar.OptionThrottle(100*time.Millisecond),
        progressbar.OptionShowCount(),
        progressbar.OptionOnCompletion(func() {
            fmt.Fprint(os.Stderr, "\n")
        }),
    )
    
    // Upload chunks in parallel
    var wg sync.WaitGroup
    var uploadErrors int32
    workerCount := 10 // Parallel upload workers
    
    // Create worker pool
    chunkChan := make(chan chunkUploadJob, len(uploadPlan.Chunks))
    
    // Start workers
    for w := 0; w < workerCount; w++ {
        wg.Add(1)
        go func(workerID int) {
            defer wg.Done()
            for job := range chunkChan {
                if err := u.uploadChunkWithReplication(job, bar); err != nil {
                    logger.Log.Error("Failed to upload chunk",
                        "chunk_id", job.assignment.ChunkID,
                        "index", job.assignment.Index,
                        "error", err,
                    )
                    atomic.AddInt32(&uploadErrors, 1)
                }
            }
        }(w)
    }
    
    // Read file and send chunks to workers
    for i, chunkPlan := range uploadPlan.Chunks {
        // Read chunk data
        chunkData := make([]byte, uploadPlan.ChunkSize)
        n, err := file.Read(chunkData)
        if err != nil && err != io.EOF {
            close(chunkChan)
            return "", fmt.Errorf("failed to read chunk %d: %w", i, err)
        }
        
        chunkData = chunkData[:n]
        
        chunkChan <- chunkUploadJob{
            assignment: chunkPlan,
            data:       chunkData,
        }
    }
    
    close(chunkChan)
    wg.Wait()
    
    if uploadErrors > 0 {
        return "", fmt.Errorf("upload failed: %d chunks could not be uploaded", uploadErrors)
    }
    
    // Notify completion
    if err := u.apiClient.NotifyUploadComplete(uploadPlan.FileID); err != nil {
        logger.Log.Warn("Failed to notify upload completion", "error", err)
    }
    
    return uploadPlan.FileID.String(), nil
}

type chunkUploadJob struct {
    assignment models.ChunkAssignment
    data       []byte
}

func (u *Uploader) uploadChunkWithReplication(job chunkUploadJob, bar *progressbar.ProgressBar) error {
    var successCount int
    
    // Upload to each replica node
    for _, nodeURL := range job.assignment.NodeURLs {
        hash, err := u.apiClient.UploadChunkToNode(nodeURL, job.assignment.ChunkID, job.data)
        if err != nil {
            logger.Log.Warn("Failed to upload chunk replica",
                "chunk_id", job.assignment.ChunkID,
                "node", nodeURL,
                "error", err,
            )
            continue
        }
        
        logger.Log.Debug("Chunk replica uploaded",
            "chunk_id", job.assignment.ChunkID,
            "node", nodeURL,
            "hash", hash[:8]+"...",
        )
        successCount++
    }
    
    if successCount == 0 {
        return fmt.Errorf("failed to upload chunk %s to any node", job.assignment.ChunkID)
    }
    
    // Update progress bar
    bar.Add(len(job.data))
    
    logger.Log.Info("Chunk uploaded",
        "chunk_id", job.assignment.ChunkID,
        "replicas", fmt.Sprintf("%d/%d", successCount, len(job.assignment.NodeURLs)),
    )
    
    return nil
}