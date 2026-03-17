package zapadapter

import (
	core "github.com/woozh02/log-lib/logger/core"
	"go.uber.org/zap"
)

// ZapLogger is an adapter that implements the Logger interface using go.uber.org/zap
type ZapLogger struct {
	log *zap.Logger
}

// GetLogger returns a production-configured zap logger wrapped in the Logger interface
func GetLogger() core.Logger {
	z, _ := zap.NewProduction()
	return &ZapLogger{log: z}
}

// GetDevLogger returns a development-configured zap logger wrapped in the Logger interface
func GetDevLogger() core.Logger {
	z, _ := zap.NewDevelopment()
	return &ZapLogger{log: z}
}

// Debug logs a debug message
func (l *ZapLogger) Debug(msg string) {
	l.log.Debug(msg)
}

// Info logs an info message
func (l *ZapLogger) Info(msg string) {
	l.log.Info(msg)
}

// Warn logs a warning message
func (l *ZapLogger) Warn(msg string) {
	l.log.Warn(msg)
}

// Error logs an error message
func (l *ZapLogger) Error(msg string) {
	l.log.Error(msg)
}

// DebugWithTags logs a debug message with tags
func (l *ZapLogger) DebugWithTags(msg string, tags map[string]string) {
	l.log.Debug(msg, convertTags(tags)...)
}

// InfoWithTags logs an info message with tags
func (l *ZapLogger) InfoWithTags(msg string, tags map[string]string) {
	l.log.Info(msg, convertTags(tags)...)
}

// WarnWithTags logs a warning message with tags
func (l *ZapLogger) WarnWithTags(msg string, tags map[string]string) {
	l.log.Warn(msg, convertTags(tags)...)
}

// ErrorWithTags logs an error message with tags
func (l *ZapLogger) ErrorWithTags(msg string, tags map[string]string) {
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
