package storage

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"

	"github.com/varun99015/ShardFS/pkg/logger"
)

type Server struct {
    httpServer *http.Server
    handler    *Handler
}

func NewServer(port string, handler *Handler) *Server {
    router := mux.NewRouter()
    
    // API routes
    api := router.PathPrefix("/api/v1").Subrouter()
    api.HandleFunc("/chunks/{id}", handler.UploadChunk).Methods("POST")
    api.HandleFunc("/chunks/{id}", handler.DownloadChunk).Methods("GET")
    api.HandleFunc("/chunks/{id}", handler.DeleteChunk).Methods("DELETE")
    api.HandleFunc("/node/info", handler.GetNodeInfo).Methods("GET")
    
    // Health check
    router.HandleFunc("/health", handler.HealthCheck).Methods("GET")
    
    // Add logging middleware
    router.Use(loggingMiddleware)
    
    return &Server{
        httpServer: &http.Server{
            Addr:    ":" + port,
            Handler: router,
        },
        handler: handler,
    }
}

func (s *Server) Start() error {
    logger.Log.Info("Starting storage node", "port", s.httpServer.Addr)
    
    // Start server in goroutine
    go func() {
        if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            logger.Log.Fatal("Failed to start server", "error", err)
        }
    }()
    
    // Wait for interrupt signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    
    logger.Log.Info("Shutting down storage node...")
    
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    
    if err := s.httpServer.Shutdown(ctx); err != nil {
        return fmt.Errorf("server forced to shutdown: %w", err)
    }
    
    logger.Log.Info("Storage node stopped")
    return nil
}

func loggingMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
        next.ServeHTTP(wrapped, r)
        
        logger.Log.Info("HTTP request",
            "method", r.Method,
            "path", r.URL.Path,
            "status", wrapped.statusCode,
            "duration_ms", time.Since(start).Milliseconds(),
        )
    })
}

type responseWriter struct {
    http.ResponseWriter
    statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.statusCode = code
    rw.ResponseWriter.WriteHeader(code)
}