package logger

// Logger defines the interface for logging with and without tags
type Logger interface {
	Debug(msg string)
	Info(msg string)
	Warn(msg string)
	Error(msg string)

	DebugWithTags(msg string, tags map[string]string)
	InfoWithTags(msg string, tags map[string]string)
	WarnWithTags(msg string, tags map[string]string)
	ErrorWithTags(msg string, tags map[string]string)
}
