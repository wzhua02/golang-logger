package zapadapter

import (
	"fmt"
	"os"
	"strings"

	core "github.com/woozh02/log-lib/logger/core"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ZapLogger is an adapter that implements the Logger interface using go.uber.org/zap
type ZapLogger struct {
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

// GetLogger returns a production-configured zap logger wrapped in the Logger interface,
// or a NoopLogger if initialization fails
func GetLogger() core.Logger {
	return createZapLogger(false)
}

// GetDevLogger returns a development-configured zap logger wrapped in the Logger interface,
// or a NoopLogger if initialization fails
func GetDevLogger() core.Logger {
	return createZapLogger(true)
}

// createZapLogger safely initializes a zap logger and returns a NoopLogger on failure.
// On initialization failure, it gracefully degrades to NoopLogger.
func createZapLogger(isDev bool) (logger core.Logger) {
	defer func() {
		if r := recover(); r != nil {
			logger = core.NewNoop()
			fmt.Fprintf(os.Stderr, "WARNING: Zap logger initialization panicked: %v. Falling back to NoopLogger.\n", r)
		}
	}()

	z := initZapLogger(isDev)
	if z == nil {
		fmt.Fprintf(os.Stderr, "WARNING: Zap logger initialization returned nil. Falling back to NoopLogger.\n")
		return core.NewNoop()
	}
	return &ZapLogger{log: z}
}

// Debug logs a debug message
func (l *ZapLogger) Debug(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Debug(msg)
}

// Info logs an info message
func (l *ZapLogger) Info(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Info(msg)
}

// Warn logs a warning message
func (l *ZapLogger) Warn(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Warn(msg)
}

// Error logs an error message
func (l *ZapLogger) Error(msg string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Error(msg)
}

// DebugWithTags logs a debug message with tags
func (l *ZapLogger) DebugWithTags(msg string, tags map[string]string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Debug(msg, convertTags(tags)...)
}

// InfoWithTags logs an info message with tags
func (l *ZapLogger) InfoWithTags(msg string, tags map[string]string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Info(msg, convertTags(tags)...)
}

// WarnWithTags logs a warning message with tags
func (l *ZapLogger) WarnWithTags(msg string, tags map[string]string) {
	if strings.TrimSpace(msg) == "" {
		return
	}
	l.log.Warn(msg, convertTags(tags)...)
}

// ErrorWithTags logs an error message with tags
func (l *ZapLogger) ErrorWithTags(msg string, tags map[string]string) {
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
