package logger

import (
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

var Log *zap.SugaredLogger
var underlying *zap.Logger

func Init(level string) error {
    config := zap.NewProductionConfig()
    
    // Human-readable timestamps
    config.EncoderConfig.TimeKey = "timestamp"
    config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
    
    // Set log level
    var logLevel zapcore.Level
    switch level {
    case "debug":
        logLevel = zapcore.DebugLevel
    case "info":
        logLevel = zapcore.InfoLevel
    case "warn":
        logLevel = zapcore.WarnLevel
    case "error":
        logLevel = zapcore.ErrorLevel
    default:
        logLevel = zapcore.InfoLevel
    }
    config.Level = zap.NewAtomicLevelAt(logLevel)
    
    var err error
    underlying, err = config.Build()
    if err != nil {
        return err
    }
    
    Log = underlying.Sugar()
    return nil
}

func Sync() {
    if Log != nil {
        _ = Log.Sync()
    }
}