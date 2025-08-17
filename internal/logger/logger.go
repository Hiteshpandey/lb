package logger

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type Logger struct {
	Logger *zap.Logger
	Name   string
}

func InitLogger(name, path string) *Logger {
	lg := Logger{
		Logger: createCustomLogger(name, path),
		Name:   name,
	}
	return &lg
}

func createCustomLogger(name, logPath string) *zap.Logger {
	// Set zap encoder configuration for a structured JSON output
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",                        // Timestamp field key
		LevelKey:       "level",                       // Log level field key
		MessageKey:     "message",                     // Message field key
		EncodeTime:     zapcore.ISO8601TimeEncoder,    // Time format
		EncodeLevel:    zapcore.CapitalLevelEncoder,   // Capitalize the log level
		EncodeDuration: zapcore.MillisDurationEncoder, // Duration in milliseconds
	}

	logFile := logPath + name + ".log"
	fmt.Printf("Creating log file: %s \n", logFile)
	// Configure lumberjack for log rotation and compression
	w := zapcore.AddSync(&lumberjack.Logger{
		Filename: logFile, // Log file path
		MaxSize:  5,       // Maximum size in megabytes before rotation
		Compress: true,    // Enable compression of rotated files
	})

	// Create core with JSON encoder and lumberjack writer
	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		w,
		zap.InfoLevel,
	)

	// Create and return a logger
	return zap.New(core)
}
