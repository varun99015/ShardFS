package hash

import (
    "crypto/sha256"
    "encoding/hex"
    "io"
    "os"
)

// GenerateSHA256 generates SHA-256 hash of file content
func GenerateSHA256(data []byte) string {
    hash := sha256.Sum256(data)
    return hex.EncodeToString(hash[:])
}

// GenerateFileHash generates SHA-256 hash of a file
func GenerateFileHash(filePath string) (string, error) {
    file, err := os.Open(filePath)
    if err != nil {
        return "", err
    }
    defer file.Close()
    
    hash := sha256.New()
    if _, err := io.Copy(hash, file); err != nil {
        return "", err
    }
    
    return hex.EncodeToString(hash.Sum(nil)), nil
}