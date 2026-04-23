package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/varun99015/ShardFS/internal/client"
	"github.com/varun99015/ShardFS/pkg/config"
	"github.com/varun99015/ShardFS/pkg/logger"
)

var (
    metadataURL string
    configFile  string
)

func main() {
    // Initialize logger
    if err := logger.Init("info"); err != nil {
        fmt.Fprintf(os.Stderr, "Failed to initialize logger: %v\n", err)
        os.Exit(1)
    }
    defer logger.Sync()
    
    // Load config
    cfg, _ := config.Load()
    if metadataURL == "" {
        metadataURL = fmt.Sprintf("http://localhost:%s", cfg.MetadataPort)
    }
    
    // Create API client
    apiClient := client.NewAPIClient(metadataURL)
    
    // Root command
    rootCmd := &cobra.Command{
        Use:   "dfs-client",
        Short: "Distributed File Storage Client",
        Long:  `A CLI client for uploading and downloading files from the distributed storage system.`,
    }
    
    // Upload command
    uploadCmd := &cobra.Command{
        Use:   "upload [file_path]",
        Short: "Upload a file to the distributed storage",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            filePath := args[0]
            
            // Check if file exists
            if _, err := os.Stat(filePath); os.IsNotExist(err) {
                return fmt.Errorf("file does not exist: %s", filePath)
            }
            
            uploader := client.NewUploader(apiClient, cfg.ChunkSizeMB*1024*1024)
            
            fileID, err := uploader.UploadFile(filePath)
            if err != nil {
                return fmt.Errorf("upload failed: %w", err)
            }
            
            fmt.Printf("\n✅ Upload successful!\n")
            fmt.Printf("File ID: %s\n", fileID)
            fmt.Printf("Save this ID to download the file later.\n")
            
            return nil
        },
    }
    
    // Download command
    downloadCmd := &cobra.Command{
        Use:   "download [file_id] [output_path]",
        Short: "Download a file from the distributed storage",
        Args:  cobra.ExactArgs(2),
        RunE: func(cmd *cobra.Command, args []string) error {
            fileID := args[0]
            outputPath := args[1]
            
            downloader := client.NewDownloader(apiClient)
            
            if err := downloader.DownloadFile(fileID, outputPath); err != nil {
                return fmt.Errorf("download failed: %w", err)
            }
            
            fmt.Printf("\n✅ Download successful!\n")
            fmt.Printf("File saved to: %s\n", outputPath)
            
            return nil
        },
    }
    
    // List files command
    listCmd := &cobra.Command{
        Use:   "list",
        Short: "List all files in the system",
        RunE: func(cmd *cobra.Command, args []string) error {
            files, err := apiClient.ListFiles()
            if err != nil {
                return fmt.Errorf("failed to list files: %w", err)
            }
            
            if len(files) == 0 {
                fmt.Println("No files found.")
                return nil
            }
            
            fmt.Println("\n📁 Files in storage:")
            fmt.Println("──────────────────────────────────────────────────────────────────")
            fmt.Printf("%-36s %-20s %-15s %s\n", "ID", "Name", "Size", "Chunks")
            fmt.Println("──────────────────────────────────────────────────────────────────")
            
            for _, file := range files {
                sizeStr := formatSize(file.Size)
                fmt.Printf("%-36s %-20s %-15s %d\n", 
                    file.ID, truncateString(file.Name, 20), sizeStr, file.ChunkCount)
            }
            fmt.Println("──────────────────────────────────────────────────────────────────")
            
            return nil
        },
    }
    
    // Delete command
    deleteCmd := &cobra.Command{
        Use:   "delete [file_id]",
        Short: "Delete a file from the distributed storage",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            fileID := args[0]
            
            if err := apiClient.DeleteFile(fileID); err != nil {
                return fmt.Errorf("delete failed: %w", err)
            }
            
            fmt.Printf("✅ File %s deleted successfully.\n", fileID)
            return nil
        },
    }
    
    // Node status command
    nodesCmd := &cobra.Command{
        Use:   "nodes",
        Short: "Show storage node status",
        RunE: func(cmd *cobra.Command, args []string) error {
            nodes, err := apiClient.GetNodes()
            if err != nil {
                return fmt.Errorf("failed to get nodes: %w", err)
            }
            
            if len(nodes) == 0 {
                fmt.Println("No storage nodes registered.")
                return nil
            }
            
            fmt.Println("\n🖥️  Storage Nodes:")
            fmt.Println("──────────────────────────────────────────────────────────────────────────")
            fmt.Printf("%-20s %-25s %-10s %s\n", "Node ID", "URL", "Status", "Last Heartbeat")
            fmt.Println("──────────────────────────────────────────────────────────────────────────")
            
            for _, node := range nodes {
                fmt.Printf("%-20s %-25s %-10s %s\n",
                    truncateString(node.ID, 20),
                    node.URL,
                    node.Status,
                    node.LastHeartbeat.Format("2006-01-02 15:04:05"),
                )
            }
            fmt.Println("──────────────────────────────────────────────────────────────────────────")
            
            return nil
        },
    }
    
    // Add commands
    rootCmd.AddCommand(uploadCmd, downloadCmd, listCmd, deleteCmd, nodesCmd)
    
    // Global flags
    rootCmd.PersistentFlags().StringVar(&metadataURL, "metadata-url", "", "Metadata server URL (default: http://localhost:8000)")
    
    if err := rootCmd.Execute(); err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
}

func formatSize(size int64) string {
    const unit = 1024
    if size < unit {
        return fmt.Sprintf("%d B", size)
    }
    div, exp := int64(unit), 0
    for n := size / unit; n >= unit; n /= unit {
        div *= unit
        exp++
    }
    return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

func truncateString(s string, maxLen int) string {
    if len(s) <= maxLen {
        return s
    }
    return s[:maxLen-3] + "..."
}