package logger

// NoopLogger is a no-operation logger useful for testing
type NoopLogger struct{}

// Debug logs a debug message (no-op)
func (NoopLogger) Debug(msg string) {}

// Info logs an info message (no-op)
func (NoopLogger) Info(msg string) {}

// Warn logs a warning message (no-op)
func (NoopLogger) Warn(msg string) {}

// Error logs an error message (no-op)
func (NoopLogger) Error(msg string) {}

// DebugWithTags logs a debug message with tags (no-op)
func (NoopLogger) DebugWithTags(msg string, tags map[string]string) {}

// InfoWithTags logs an info message with tags (no-op)
func (NoopLogger) InfoWithTags(msg string, tags map[string]string) {}

// WarnWithTags logs a warning message with tags (no-op)
func (NoopLogger) WarnWithTags(msg string, tags map[string]string) {}

// ErrorWithTags logs an error message with tags (no-op)
func (NoopLogger) ErrorWithTags(msg string, tags map[string]string) {}

// NewNoop returns a new NoopLogger instance
func NewNoop() Logger {
	return NoopLogger{}
}
