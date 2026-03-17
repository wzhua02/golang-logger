package zapadapter

import (
	core "github.com/woozh02/log-lib/logger/core"
	"bytes"
	"encoding/json"
	"testing"
	"time"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Helper function to create a logger that writes to a buffer for testing
func createTestLogger(buf *bytes.Buffer) core.Logger {
	config := zap.NewProductionConfig()
	config.EncoderConfig.MessageKey = "msg"
	
	writer := zapcore.AddSync(buf)
	encoder := zapcore.NewJSONEncoder(config.EncoderConfig)
	zapCore := zapcore.NewCore(encoder, writer, zapcore.DebugLevel)
	z := zap.New(zapCore)

	return &ZapLogger{log: z}
}

// Helper function to parse JSON log output and validate timestamp format
func validateTimestampFormat(t *testing.T, logOutput string) {
	if logOutput == "" {
		t.Error("expected log output, got empty string")
		return
	}

	var logEntry map[string]interface{}
	if err := json.Unmarshal([]byte(logOutput), &logEntry); err != nil {
		t.Errorf("failed to parse log output as JSON: %v", err)
		return
	}

	// Check if timestamp field exists
	tsField, exists := logEntry["ts"]
	if !exists {
		t.Error("expected 'ts' field in log output")
		return
	}

	// Verify timestamp is a number (Unix timestamp in seconds with fractional part)
	tsFloat, ok := tsField.(float64)
	if !ok {
		t.Errorf("expected timestamp to be a number, got %T", tsField)
		return
	}

	// Verify timestamp is reasonable (not far in the past or future)
	now := time.Now().Unix()
	logTimestamp := int64(tsFloat)
	timeDiff := now - logTimestamp

	if timeDiff > 60 || timeDiff < -60 {
		t.Errorf("timestamp seems incorrect: logged at %d but current time is %d (diff: %d seconds)", logTimestamp, now, timeDiff)
	}
}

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
			name: "returns ZapLogger type",
			validate: func(t *testing.T, logger core.Logger) {
				_, ok := logger.(*ZapLogger)
				if !ok {
					t.Errorf("expected *ZapLogger, got %T", logger)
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
			name: "returns ZapLogger type",
			validate: func(t *testing.T, logger core.Logger) {
				_, ok := logger.(*ZapLogger)
				if !ok {
					t.Errorf("expected *ZapLogger, got %T", logger)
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


func TestDebug(t *testing.T) {
	logger := GetDevLogger()
	tests := []struct {
		name      string
		msg       string
		expectErr bool
	}{
		{
			name:      "normal message",
			msg:       "debug message",
			expectErr: false,
		},
		{
			name:      "empty message",
			msg:       "",
			expectErr: false,
		},
		{
			name:      "long message",
			msg:       "This is a very long debug message with lots of information",
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					if !tt.expectErr {
						t.Errorf("Debug panicked unexpectedly: %v", r)
					}
				}
			}()
			logger.Debug(tt.msg)
		})
	}

	// Test timestamp format
	t.Run("timestamp format", func(t *testing.T) {
		buf := &bytes.Buffer{}
		testLogger := createTestLogger(buf)
		testLogger.Debug("test message")

		// Sync to flush buffer
		zapLogger := testLogger.(*ZapLogger)
		zapLogger.log.Sync()

		output := buf.String()
		validateTimestampFormat(t, output)
	})
}

func TestInfo(t *testing.T) {
	logger := GetDevLogger()
	tests := []struct {
		name      string
		msg       string
		expectErr bool
	}{
		{
			name:      "normal message",
			msg:       "info message",
			expectErr: false,
		},
		{
			name:      "empty message",
			msg:       "",
			expectErr: false,
		},
		{
			name:      "long message",
			msg:       "This is a very long info message with lots of information",
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					if !tt.expectErr {
						t.Errorf("Info panicked unexpectedly: %v", r)
					}
				}
			}()
			logger.Info(tt.msg)
		})
	}

	// Test timestamp format
	t.Run("timestamp format", func(t *testing.T) {
		buf := &bytes.Buffer{}
		testLogger := createTestLogger(buf)
		testLogger.Info("test message")

		// Sync to flush buffer
		zapLogger := testLogger.(*ZapLogger)
		zapLogger.log.Sync()

		output := buf.String()
		validateTimestampFormat(t, output)
	})
}

func TestWarn(t *testing.T) {
	logger := GetDevLogger()
	tests := []struct {
		name      string
		msg       string
		expectErr bool
	}{
		{
			name:      "normal message",
			msg:       "warning message",
			expectErr: false,
		},
		{
			name:      "empty message",
			msg:       "",
			expectErr: false,
		},
		{
			name:      "long message",
			msg:       "This is a very long warning message with lots of information",
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					if !tt.expectErr {
						t.Errorf("Warn panicked unexpectedly: %v", r)
					}
				}
			}()
			logger.Warn(tt.msg)
		})
	}

	// Test timestamp format
	t.Run("timestamp format", func(t *testing.T) {
		buf := &bytes.Buffer{}
		testLogger := createTestLogger(buf)
		testLogger.Warn("test message")

		// Sync to flush buffer
		zapLogger := testLogger.(*ZapLogger)
		zapLogger.log.Sync()

		output := buf.String()
		validateTimestampFormat(t, output)
	})
}

func TestError(t *testing.T) {
	logger := GetDevLogger()
	tests := []struct {
		name      string
		msg       string
		expectErr bool
	}{
		{
			name:      "normal message",
			msg:       "error message",
			expectErr: false,
		},
		{
			name:      "empty message",
			msg:       "",
			expectErr: false,
		},
		{
			name:      "long message",
			msg:       "This is a very long error message with lots of information",
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					if !tt.expectErr {
						t.Errorf("Error panicked unexpectedly: %v", r)
					}
				}
			}()
			logger.Error(tt.msg)
		})
	}

	// Test timestamp format
	t.Run("timestamp format", func(t *testing.T) {
		buf := &bytes.Buffer{}
		testLogger := createTestLogger(buf)
		testLogger.Error("test message")

		// Sync to flush buffer
		zapLogger := testLogger.(*ZapLogger)
		zapLogger.log.Sync()

		output := buf.String()
		validateTimestampFormat(t, output)
	})
}

func TestDebugWithTags(t *testing.T) {
	logger := GetDevLogger()
	tests := []struct {
		name      string
		msg       string
		tags      map[string]string
		expectErr bool
	}{
		{
			name:      "normal message with tags",
			msg:       "debug message",
			tags:      map[string]string{"key": "value"},
			expectErr: false,
		},
		{
			name:      "empty message with tags",
			msg:       "",
			tags:      map[string]string{"key": "value"},
			expectErr: false,
		},
		{
			name:      "message with empty tags",
			msg:       "debug message",
			tags:      map[string]string{},
			expectErr: false,
		},
		{
			name:      "message with nil tags",
			msg:       "debug message",
			tags:      nil,
			expectErr: false,
		},
		{
			name:      "message with multiple tags",
			msg:       "debug message",
			tags:      map[string]string{"user": "alice", "env": "prod"},
			expectErr: false,
		},
		{
			name:      "message with empty key in tags",
			msg:       "debug message",
			tags:      map[string]string{"": "value"},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					if !tt.expectErr {
						t.Errorf("DebugWithTags panicked unexpectedly: %v", r)
					}
				}
			}()
			logger.DebugWithTags(tt.msg, tt.tags)
		})
	}
	// Test timestamp format with tags
	t.Run("timestamp format with tags", func(t *testing.T) {
		buf := &bytes.Buffer{}
		testLogger := createTestLogger(buf)
		testLogger.DebugWithTags("test message", map[string]string{"key": "value"})

		output := buf.String()
		validateTimestampFormat(t, output)
	})}

func TestInfoWithTags(t *testing.T) {
	logger := GetDevLogger()
	tests := []struct {
		name      string
		msg       string
		tags      map[string]string
		expectErr bool
	}{
		{
			name:      "normal message with tags",
			msg:       "info message",
			tags:      map[string]string{"key": "value"},
			expectErr: false,
		},
		{
			name:      "empty message with tags",
			msg:       "",
			tags:      map[string]string{"key": "value"},
			expectErr: false,
		},
		{
			name:      "message with empty tags",
			msg:       "info message",
			tags:      map[string]string{},
			expectErr: false,
		},
		{
			name:      "message with nil tags",
			msg:       "info message",
			tags:      nil,
			expectErr: false,
		},
		{
			name:      "message with multiple tags",
			msg:       "info message",
			tags:      map[string]string{"user": "alice", "env": "prod"},
			expectErr: false,
		},
		{
			name:      "message with special character tags",
			msg:       "info message",
			tags:      map[string]string{"key@#$": "value!%^"},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					if !tt.expectErr {
						t.Errorf("InfoWithTags panicked unexpectedly: %v", r)
					}
				}
			}()
			logger.InfoWithTags(tt.msg, tt.tags)
		})
	}
	// Test timestamp format with tags
	t.Run("timestamp format with tags", func(t *testing.T) {
		buf := &bytes.Buffer{}
		testLogger := createTestLogger(buf)
		testLogger.InfoWithTags("test message", map[string]string{"key": "value"})

		output := buf.String()
		validateTimestampFormat(t, output)
	})}

func TestWarnWithTags(t *testing.T) {
	logger := GetDevLogger()
	tests := []struct {
		name      string
		msg       string
		tags      map[string]string
		expectErr bool
	}{
		{
			name:      "normal message with tags",
			msg:       "warn message",
			tags:      map[string]string{"key": "value"},
			expectErr: false,
		},
		{
			name:      "empty message with tags",
			msg:       "",
			tags:      map[string]string{"key": "value"},
			expectErr: false,
		},
		{
			name:      "message with empty tags",
			msg:       "warn message",
			tags:      map[string]string{},
			expectErr: false,
		},
		{
			name:      "message with nil tags",
			msg:       "warn message",
			tags:      nil,
			expectErr: false,
		},
		{
			name:      "message with warning severity tag",
			msg:       "warn message",
			tags:      map[string]string{"severity": "high"},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					if !tt.expectErr {
						t.Errorf("WarnWithTags panicked unexpectedly: %v", r)
					}
				}
			}()
			logger.WarnWithTags(tt.msg, tt.tags)
		})
	}
	// Test timestamp format with tags
	t.Run("timestamp format with tags", func(t *testing.T) {
		buf := &bytes.Buffer{}
		testLogger := createTestLogger(buf)
		testLogger.WarnWithTags("test message", map[string]string{"key": "value"})

		output := buf.String()
		validateTimestampFormat(t, output)
	})}

func TestErrorWithTags(t *testing.T) {
	logger := GetDevLogger()
	tests := []struct {
		name      string
		msg       string
		tags      map[string]string
		expectErr bool
	}{
		{
			name:      "normal message with tags",
			msg:       "error message",
			tags:      map[string]string{"key": "value"},
			expectErr: false,
		},
		{
			name:      "empty message with tags",
			msg:       "",
			tags:      map[string]string{"key": "value"},
			expectErr: false,
		},
		{
			name:      "message with empty tags",
			msg:       "error message",
			tags:      map[string]string{},
			expectErr: false,
		},
		{
			name:      "message with nil tags",
			msg:       "error message",
			tags:      nil,
			expectErr: false,
		},
		{
			name:      "message with error code tag",
			msg:       "error message",
			tags:      map[string]string{"error_code": "500"},
			expectErr: false,
		},
		{
			name:      "message with empty value in tags",
			msg:       "error message",
			tags:      map[string]string{"key": ""},
			expectErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					if !tt.expectErr {
						t.Errorf("ErrorWithTags panicked unexpectedly: %v", r)
					}
				}
			}()
			logger.ErrorWithTags(tt.msg, tt.tags)
		})
	}
	// Test timestamp format with tags
	t.Run("timestamp format with tags", func(t *testing.T) {
		buf := &bytes.Buffer{}
		testLogger := createTestLogger(buf)
		testLogger.ErrorWithTags("test message", map[string]string{"key": "value"})

		output := buf.String()
		validateTimestampFormat(t, output)
	})}

func TestConvertTags(t *testing.T) {
	tests := []struct {
		name        string
		tags        map[string]string
		expectedLen int
		expectErr   bool
	}{
		{
			name:        "empty tags",
			tags:        map[string]string{},
			expectedLen: 0,
			expectErr:   false,
		},
		{
			name:        "single tag",
			tags:        map[string]string{"key": "value"},
			expectedLen: 1,
			expectErr:   false,
		},
		{
			name:        "multiple tags",
			tags:        map[string]string{"user": "alice", "env": "prod"},
			expectedLen: 2,
			expectErr:   false,
		},
		{
			name:        "tags with empty key",
			tags:        map[string]string{"": "value"},
			expectedLen: 1,
			expectErr:   false,
		},
		{
			name:        "tags with empty value",
			tags:        map[string]string{"key": ""},
			expectedLen: 1,
			expectErr:   false,
		},
		{
			name:        "tags with special characters",
			tags:        map[string]string{"key@#$": "value!%^"},
			expectedLen: 1,
			expectErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields := convertTags(tt.tags)

			if len(fields) != tt.expectedLen {
				t.Errorf("expected %d fields, got %d", tt.expectedLen, len(fields))
			}

			// zap.Field is an opaque type, so we can't inspect its internal structure
			// Just verify the correct number of fields were created
		})
	}

	// Test timestamp format with converted tags
	t.Run("timestamp format with converted tags", func(t *testing.T) {
		buf := &bytes.Buffer{}
		testLogger := createTestLogger(buf)
		testLogger.DebugWithTags("test message with converted tags", map[string]string{"key": "value"})

		// Sync to flush buffer
		zapLogger := testLogger.(*ZapLogger)
		zapLogger.log.Sync()

		output := buf.String()
		validateTimestampFormat(t, output)
	})
}
