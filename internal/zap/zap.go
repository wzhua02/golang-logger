package zap

import (
	"os"
	"strings"

	"github.com/woozh02/log-lib/internal/core"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// zapLogger is an adapter that implements the Logger interface using go.uber.org/zap
type zapLogger struct {
	log *zap.Logger
}

func getEncoderConfig() zapcore.EncoderConfig {
	config := zapcore.EncoderConfig{
		MessageKey: "message",
		LevelKey:   "level",
		TimeKey:    "time",
		LineEnding: zapcore.DefaultLineEnding,
		EncodeLevel: zapcore.CapitalLevelEncoder,
		EncodeTime:  zapcore.ISO8601TimeEncoder,
	}
	return config
}

func initZapLogger(isDev bool) *zap.Logger {
	encoderConfig := getEncoderConfig()
	var encoder zapcore.Encoder

	if isDev {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	}
	stdout := zapcore.AddSync(os.Stdout)
	level := zap.NewAtomicLevelAt(zap.DebugLevel)
	core := zapcore.NewCore(encoder, stdout, level)
	return zap.New(core)
}

func newZapLogger(zl *zap.Logger) core.Logger {
	return &zapLogger{log: zl}
}

// GetLogger returns a production-configured zap logger wrapped in the Logger interface,
// or a NoopLogger if initialization fails
func GetLogger() core.Logger {
	return newZapLogger(initZapLogger(false))
}

// GetDevLogger returns a development-configured zap logger wrapped in the Logger interface,
// or a NoopLogger if initialization fails
func GetDevLogger() core.Logger {
	return newZapLogger(initZapLogger(true))
}

// Debug logs a debug message
func (l *zapLogger) Debug(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Debug(msg)
}

// Info logs an info message
func (l *zapLogger) Info(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Info(msg)
}

// Warn logs a warning message
func (l *zapLogger) Warn(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Warn(msg)
}

// Error logs an error message
func (l *zapLogger) Error(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Error(msg)
}

// DebugWithTags logs a debug message with tags
func (l *zapLogger) DebugWithTags(msg string, tags map[string]string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Debug(msg, convertTags(tags)...)
}

// InfoWithTags logs an info message with tags
func (l *zapLogger) InfoWithTags(msg string, tags map[string]string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Info(msg, convertTags(tags)...)
}

// WarnWithTags logs a warning message with tags
func (l *zapLogger) WarnWithTags(msg string, tags map[string]string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Warn(msg, convertTags(tags)...)
}

// ErrorWithTags logs an error message with tags
func (l *zapLogger) ErrorWithTags(msg string, tags map[string]string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Error(msg, convertTags(tags)...)
}

// convertTags converts a map[string]string to zap fields
func convertTags(tags map[string]string) []zap.Field {
	fields := make([]zap.Field, 0, len(tags))
	for k, v := range tags {
		fields = append(fields, zap.String(k, v))
	}
	return fields
}
