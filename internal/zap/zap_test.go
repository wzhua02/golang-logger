package zap

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	core "github.com/woozh02/log-lib/internal/core"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func TestGetLogger(t *testing.T) {
	tests := []struct {
		name      string
		validate  func(t *testing.T, logger core.Logger)
		expectErr bool
	}{
		{
			name: "returns non-nil logger",
			validate: func(t *testing.T, logger core.Logger) {
				if logger == nil {
					t.Error("expected non-nil logger")
				}
			},
			expectErr: false,
		},
		{
			name: "returns zapLogger type",
			validate: func(t *testing.T, logger core.Logger) {
				_, ok := logger.(*zapLogger)
				if !ok {
					t.Errorf("expected *zapLogger, got %T", logger)
				}
			},
			expectErr: false,
		},
		{
			name: "implements core.Logger interface",
			validate: func(t *testing.T, logger core.Logger) {
				var _ core.Logger = logger
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := GetLogger()
			tt.validate(t, logger)
		})
	}
}

func TestGetDevLogger(t *testing.T) {
	tests := []struct {
		name      string
		validate  func(t *testing.T, logger core.Logger)
		expectErr bool
	}{
		{
			name: "returns non-nil logger",
			validate: func(t *testing.T, logger core.Logger) {
				if logger == nil {
					t.Error("expected non-nil logger")
				}
			},
			expectErr: false,
		},
		{
			name: "returns zapLogger type",
			validate: func(t *testing.T, logger core.Logger) {
				_, ok := logger.(*zapLogger)
				if !ok {
					t.Errorf("expected *zapLogger, got %T", logger)
				}
			},
			expectErr: false,
		},
		{
			name: "implements core.Logger interface",
			validate: func(t *testing.T, logger core.Logger) {
				var _ core.Logger = logger
			},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := GetDevLogger()
			tt.validate(t, logger)
		})
	}
}

// fixedClock implements zapcore.Clock with a fixed time
type fixedClock struct {
	t time.Time
}

func (c fixedClock) Now() time.Time {
	return c.t
}

func (c fixedClock) NewTicker(d time.Duration) *time.Ticker {
	return &time.Ticker{}
}

// newTestLogger creates a test logger with a buffer and fixed clock
func newTestLogger() (core.Logger, *bytes.Buffer) {
	buf := &bytes.Buffer{}
	encoderConfig := getEncoderConfig()
	encoder := zapcore.NewJSONEncoder(encoderConfig)
	writerSync := zapcore.AddSync(buf)
	level := zap.NewAtomicLevelAt(zap.DebugLevel)
	fixedTime := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	core := zapcore.NewCore(encoder, writerSync, level)
	logger := zap.New(core, zap.WithClock(fixedClock{t: fixedTime}))
	return newZapLogger(logger), buf
}

// matchTimeFormat validates that a timestamp string matches ISO8601 format
func matchTimeFormat(t *testing.T, timeStr string) {
	layout := "2006-01-02T15:04:05.000Z"
	_, err := time.Parse(layout, timeStr)
	if err != nil {
		t.Logf("Timestamp should match ISO8601, got: %s", timeStr)
		t.Fail()
	}
}

// parseLogOutput parses JSON log output into a map
func parseLogOutput(t *testing.T, buf *bytes.Buffer) map[string]interface{} {
	var logEntry map[string]interface{}
	err := json.Unmarshal(buf.Bytes(), &logEntry)
	if err != nil {
		t.Fatalf("Failed to parse JSON log output: %v", err)
	}
	return logEntry
}

func TestDebug(t *testing.T) {
	testcases := []struct {
		name    string
		message string
		expectedOut string
		expectedLevel string
	}{
		{
			name:    "simple debug message",
			message: "test debug",
			expectedOut: "test debug",
			expectedLevel: "DEBUG",
		},
		{
			name:    "debug message with special characters",
			message: "debug: error occurred!",
			expectedOut: "debug: error occurred!",
			expectedLevel: "DEBUG",
		},
		{
			name:    "empty message",
			message: "",
			expectedOut: "",
			expectedLevel: "DEBUG",
		},
		{
			name:    "whitespace-only message",
			message: "   \t\n  ",
			expectedOut: "",
			expectedLevel: "DEBUG",
		},
	}

	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			logger, buf := newTestLogger()
			logger.Debug(tt.message)

			// Empty messages should not generate any logs
			if strings.TrimSpace(tt.message) == "" {
				require.Empty(t, buf.String(), "Expected no log output for empty message")
				return
			}

			logEntry := parseLogOutput(t, buf)

			if msg, ok := logEntry["message"]; !ok || msg != tt.expectedOut {
				t.Errorf("Expected message %q, got %v", tt.expectedOut, msg)
			}

			if level, ok := logEntry["level"]; !ok || level != tt.expectedLevel {
				t.Errorf("Expected level %q, got %v", tt.expectedLevel, level)
			}

			if ts, ok := logEntry["timestamp"]; ok {
				tsStr, _ := ts.(string)
				matchTimeFormat(t, tsStr)
			}
		})
	}
}

func TestInfo(t *testing.T) {
	testcases := []struct {
		name    string
		message string
		expectedOut string
		expectedLevel string
	}{
		{
			name:    "simple info message",
			message: "test info",
			expectedOut: "test info",
			expectedLevel: "INFO",
		},
		{
			name:    "info message with special characters",
			message: "info: operation completed",
			expectedOut: "info: operation completed",
			expectedLevel: "INFO",
		},
		{
			name:    "empty message",
			message: "",
			expectedOut: "",
			expectedLevel: "INFO",
		},
		{
			name:    "whitespace-only message",
			message: "   \t\n  ",
			expectedOut: "",
			expectedLevel: "INFO",
		},
	}

	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			logger, buf := newTestLogger()
			logger.Info(tt.message)

			// Empty messages should not generate any logs
			if strings.TrimSpace(tt.message) == "" {
				require.Empty(t, buf.String(), "Expected no log output for empty message")
				return
			}

			logEntry := parseLogOutput(t, buf)

			if msg, ok := logEntry["message"]; !ok || msg != tt.expectedOut {
				t.Errorf("Expected message %q, got %v", tt.expectedOut, msg)
			}

			if level, ok := logEntry["level"]; !ok || level != tt.expectedLevel {
				t.Errorf("Expected level %q, got %v", tt.expectedLevel, level)
			}

			if ts, ok := logEntry["timestamp"]; ok {
				tsStr, _ := ts.(string)
				matchTimeFormat(t, tsStr)
			}
		})
	}
}

func TestWarn(t *testing.T) {
	testcases := []struct {
		name    string
		message string
		expectedOut string
		expectedLevel string
	}{
		{
			name:    "simple warn message",
			message: "test warning",
			expectedOut: "test warning",
			expectedLevel: "WARN",

		},
		{
			name:    "warn message with special characters",
			message: "warn: potential issue detected",
			expectedOut: "warn: potential issue detected",
			expectedLevel: "WARN",
		},
		{
			name:    "empty message",
			message: "",
			expectedOut: "",
			expectedLevel: "WARN",
		},
		{
			name:    "whitespace-only message",
			message: "   \t\n  ",
			expectedOut: "",
			expectedLevel: "WARN",
		},
	}

	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			logger, buf := newTestLogger()
			logger.Warn(tt.message)

			// Empty messages should not generate any logs
			if strings.TrimSpace(tt.message) == "" {
				require.Empty(t, buf.String(), "Expected no log output for empty message")
				return
			}

			logEntry := parseLogOutput(t, buf)

			if msg, ok := logEntry["message"]; !ok || msg != tt.expectedOut {
				t.Errorf("Expected message %q, got %v", tt.expectedOut, msg)
			}

			if level, ok := logEntry["level"]; !ok || level != tt.expectedLevel {
				t.Errorf("Expected level %q, got %v", tt.expectedLevel, level)
			}

			if ts, ok := logEntry["timestamp"]; ok {
				tsStr, _ := ts.(string)
				matchTimeFormat(t, tsStr)
			}
		})
	}
}

func TestError(t *testing.T) {
	testcases := []struct {
		name    string
		message string
		expectedOut string
		expectedLevel string
	}{
		{
			name:    "simple error message",
			message: "test error",
			expectedOut: "test error",
			expectedLevel: "ERROR",
		},
		{
			name:    "error message with details",
			message: "error: connection failed",
			expectedOut: "error: connection failed",
			expectedLevel: "ERROR",
		},
		{
			name:    "empty message",
			message: "",
			expectedOut: "",
			expectedLevel: "ERROR",
		},
		{
			name:    "whitespace-only message",
			message: "   \t\n  ",
			expectedOut: "",
			expectedLevel: "ERROR",
		},
	}

	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			logger, buf := newTestLogger()
			logger.Error(tt.message)

			// Empty messages should not generate any logs
			if strings.TrimSpace(tt.message) == "" {
				require.Empty(t, buf.String(), "Expected no log output for empty message")
				return
			}

			logEntry := parseLogOutput(t, buf)

			if msg, ok := logEntry["message"]; !ok || msg != tt.expectedOut {
				t.Errorf("Expected message %q, got %v", tt.expectedOut, msg)
			}

			if level, ok := logEntry["level"]; !ok || level != tt.expectedLevel {
				t.Errorf("Expected level %q, got %v", tt.expectedLevel, level)
			}

			if ts, ok := logEntry["timestamp"]; ok {
				tsStr, _ := ts.(string)
				matchTimeFormat(t, tsStr)
			}
		})
	}
}

func TestDebugWithTags(t *testing.T) {
	testcases := []struct {
		name    string
		message string
		tags    map[string]string
		expectedOut string
		expectedLevel string
	}{
		{
			name:    "debug with single tag",
			message: "test debug",
			tags: map[string]string{
				"user_id": "123",
			},
			expectedOut: "test debug",
			expectedLevel: "DEBUG",

		},
		{
			name:    "debug with multiple tags",
			message: "test debug",
			tags: map[string]string{
				"user_id": "456",
				"action":  "login",
				"status":  "success",
			},
			expectedOut: "test debug",
			expectedLevel: "DEBUG",
		},
		{
			name:    "debug with empty tags",
			message: "test debug",
			tags:    map[string]string{},
			expectedOut: "test debug",
			expectedLevel: "DEBUG",
		},
		{
			name:    "debug with empty message",
			message: "",
			tags: map[string]string{
				"user_id": "789",
			},
			expectedOut: "",
			expectedLevel: "DEBUG",
		},
		{
			name:    "debug with whitespace-only message",
			message: "   \t\n  ",
			tags: map[string]string{
				"user_id": "999",
			},
			expectedOut: "",
			expectedLevel: "DEBUG",
		},
	}

	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			logger, buf := newTestLogger()
			logger.DebugWithTags(tt.message, tt.tags)

			// Empty messages should not generate any logs
			if strings.TrimSpace(tt.message) == "" {
				require.Empty(t, buf.String(), "Expected no log output for empty message")
				return
			}

			logEntry := parseLogOutput(t, buf)

			if msg, ok := logEntry["message"]; !ok || msg != tt.expectedOut {
				t.Errorf("Expected message %q, got %v", tt.expectedOut, msg)
			}

			if level, ok := logEntry["level"]; !ok || level != tt.expectedLevel {
				t.Errorf("Expected level %q, got %v", tt.expectedLevel, level)
			}

			if ts, ok := logEntry["timestamp"]; ok {
				tsStr, _ := ts.(string)
				matchTimeFormat(t, tsStr)
			}

			// Validate tags are present
			for key, value := range tt.tags {
				if tagValue, ok := logEntry[key]; !ok || tagValue != value {
					t.Errorf("Expected tag %q: %q, got %v", key, value, tagValue)
				}
			}
		})
	}
}

func TestInfoWithTags(t *testing.T) {
	testcases := []struct {
		name    string
		message string
		tags    map[string]string
		expectedOut string
		expectedLevel string
	}{
		{
			name:    "info with single tag",
			message: "test info",
			tags: map[string]string{
				"request_id": "789",
			},
			expectedOut: "test info",
			expectedLevel: "INFO",
		},
		{
			name:    "info with multiple tags",
			message: "test info",
			tags: map[string]string{
				"user_id":    "456",
				"action":     "login",
				"status":     "success",
			},
			expectedOut: "test info",
			expectedLevel: "INFO",
		},
		{
			name:    "info with empty tags",
			message: "test info",
			tags:    map[string]string{},
			expectedOut: "test info",
			expectedLevel: "INFO",
		},
		{
			name:    "info with empty message",
			message: "",
			tags: map[string]string{
				"request_id": "999",
			},
			expectedOut: "",
			expectedLevel: "INFO",
		},
		{
			name:    "info with whitespace-only message",
			message: "   \t\n  ",
			tags: map[string]string{
				"request_id": "888",
			},
			expectedOut: "",
			expectedLevel: "INFO",
		},
	}

	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			logger, buf := newTestLogger()
			logger.InfoWithTags(tt.message, tt.tags)

			// Empty messages should not generate any logs
			if strings.TrimSpace(tt.message) == "" {
				require.Empty(t, buf.String(), "Expected no log output for empty message")
				return
			}

			logEntry := parseLogOutput(t, buf)

			if msg, ok := logEntry["message"]; !ok || msg != tt.expectedOut {
				t.Errorf("Expected message %q, got %v", tt.expectedOut, msg)
			}

			if level, ok := logEntry["level"]; !ok || level != tt.expectedLevel {
				t.Errorf("Expected level %q, got %v", tt.expectedLevel, level)
			}

			if ts, ok := logEntry["timestamp"]; ok {
				tsStr, _ := ts.(string)
				matchTimeFormat(t, tsStr)
			}

			// Validate tags are present
			for key, value := range tt.tags {
				if tagValue, ok := logEntry[key]; !ok || tagValue != value {
					t.Errorf("Expected tag %q: %q, got %v", key, value, tagValue)
				}
			}
		})
	}
}

func TestWarnWithTags(t *testing.T) {
	testcases := []struct {
		name    string
		message string
		tags    map[string]string
		expectedOut string
		expectedLevel string
	}{
		{
			name:    "warn with single tag",
			message: "test warning",
			tags: map[string]string{
				"severity": "high",
			},
			expectedOut: "test warning",
			expectedLevel: "WARN",
		},
		{
			name:    "warn with multiple tags",
			message: "test warning",
			tags: map[string]string{
				"user_id": "456",
				"action":  "login",
				"status":  "success",
			},
			expectedOut: "test warning",
			expectedLevel: "WARN",
		},
		{
			name:    "warn with empty tags",
			message: "test warning",
			tags:    map[string]string{},
			expectedOut: "test warning",
			expectedLevel: "WARN",
		},
		{
			name:    "warn with empty message",
			message: "",
			tags: map[string]string{
				"severity": "medium",
			},
			expectedOut: "",
			expectedLevel: "WARN",
		},
		{
			name:    "warn with whitespace-only message",
			message: "   \t\n  ",
			tags: map[string]string{
				"severity": "low",
			},
			expectedOut: "",
			expectedLevel: "WARN",
		},
	}

	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			logger, buf := newTestLogger()
			logger.WarnWithTags(tt.message, tt.tags)

			// Empty messages should not generate any logs
			if strings.TrimSpace(tt.message) == "" {
				require.Empty(t, buf.String(), "Expected no log output for empty message")
				return
			}

			logEntry := parseLogOutput(t, buf)

			if msg, ok := logEntry["message"]; !ok || msg != tt.expectedOut {
				t.Errorf("Expected message %q, got %v", tt.expectedOut, msg)
			}

			if level, ok := logEntry["level"]; !ok || level != tt.expectedLevel {
				t.Errorf("Expected level %q, got %v", tt.expectedLevel, level)
			}

			if ts, ok := logEntry["timestamp"]; ok {
				tsStr, _ := ts.(string)
				matchTimeFormat(t, tsStr)
			}

			// Validate tags are present
			for key, value := range tt.tags {
				if tagValue, ok := logEntry[key]; !ok || tagValue != value {
					t.Errorf("Expected tag %q: %q, got %v", key, value, tagValue)
				}
			}
		})
	}
}

func TestErrorWithTags(t *testing.T) {
	testcases := []struct {
		name    string
		message string
		tags    map[string]string
		expectedOut string
		expectedLevel string
	}{
		{
			name:    "error with single tag",
			message: "test error",
			tags: map[string]string{
				"error_code": "500",
			},
			expectedOut: "test error",
			expectedLevel: "ERROR",

		},
		{
			name:    "error with multiple tags",
			message: "test error",
			tags: map[string]string{
				"user_id": "456",
				"action":  "login",
				"status":  "success",
			},
			expectedOut: "test error",
			expectedLevel: "ERROR",
		},
		{
			name:    "error with empty tags",
			message: "test error",
			tags:    map[string]string{},
			expectedOut: "test error",
			expectedLevel: "ERROR",
		},
		{
			name:    "error with empty message",
			message: "",
			tags: map[string]string{
				"error_code": "400",
			},
			expectedOut: "",
			expectedLevel: "ERROR",
		},
		{
			name:    "error with whitespace-only message",
			message: "   \t\n  ",
			tags: map[string]string{
				"error_code": "500",
			},
			expectedOut: "",
			expectedLevel: "ERROR",
		},
	}

	for _, tt := range testcases {
		t.Run(tt.name, func(t *testing.T) {
			logger, buf := newTestLogger()
			logger.ErrorWithTags(tt.message, tt.tags)

			// Empty messages should not generate any logs
			if strings.TrimSpace(tt.message) == "" {
				require.Empty(t, buf.String(), "Expected no log output for empty message")
				return
			}

			logEntry := parseLogOutput(t, buf)

			if msg, ok := logEntry["message"]; !ok || msg != tt.expectedOut {
				t.Errorf("Expected message %q, got %v", tt.expectedOut, msg)
			}

			if level, ok := logEntry["level"]; !ok || level != tt.expectedLevel {
				t.Errorf("Expected level %q, got %v", tt.expectedLevel, level)
			}

			if ts, ok := logEntry["timestamp"]; ok {
				tsStr, _ := ts.(string)
				matchTimeFormat(t, tsStr)
			}

			// Validate tags are present
			for key, value := range tt.tags {
				if tagValue, ok := logEntry[key]; !ok || tagValue != value {
					t.Errorf("Expected tag %q: %q, got %v", key, value, tagValue)
				}
			}
		})
	}
}
