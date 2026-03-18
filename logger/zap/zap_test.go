package zapadapter

import (
	"testing"
	"time"

	core "github.com/woozh02/log-lib/logger/core"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// Helper function to create an observed logger for testing
func createObservedLogger() (core.Logger, *observer.ObservedLogs) {
	obs, logs := observer.New(zapcore.DebugLevel)
	z := zap.New(obs)
	return &ZapLogger{log: z}, logs
}

// Helper function to get the last logged entry at a specific level
func getLastEntryAtLevel(logs *observer.ObservedLogs, level zapcore.Level) *observer.LoggedEntry {
	entries := logs.All()
	// Find the last entry with the specified level
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].Level == level {
			return &entries[i]
		}
	}
	return nil
}

// Helper to validate timestamp of a log entry
func validateEntryTimestamp(t *testing.T, entry *observer.LoggedEntry, maxDiffSeconds float64) {
	if entry.Time.IsZero() {
		t.Error("expected log entry to have a timestamp")
		return
	}
	
	now := time.Now()
	timeDiff := now.Sub(entry.Time).Seconds()
	if timeDiff > maxDiffSeconds || timeDiff < -maxDiffSeconds {
		t.Errorf("timestamp seems incorrect: logged at %v but current time is %v (diff: %.1f seconds)", 
			entry.Time, now, timeDiff)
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
			logger, logs := createObservedLogger()
			logger.Debug(tt.msg)
			
			// Verify log entry was captured
			entry := getLastEntryAtLevel(logs, zapcore.DebugLevel)
			if entry == nil {
				t.Error("expected at least one debug log entry, got none")
				return
			}
			
			if entry.Message != tt.msg {
				t.Errorf("expected message %q, got %q", tt.msg, entry.Message)
			}
			
			// Validate timestamp format
			validateEntryTimestamp(t, entry, 5.0)
		})
	}
}

func TestInfo(t *testing.T) {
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
			logger, logs := createObservedLogger()
			logger.Info(tt.msg)
			
			// Verify log entry was captured
			entry := getLastEntryAtLevel(logs, zapcore.InfoLevel)
			if entry == nil {
				t.Error("expected at least one info log entry, got none")
				return
			}
			
			if entry.Message != tt.msg {
				t.Errorf("expected message %q, got %q", tt.msg, entry.Message)
			}
			
			// Validate timestamp format
			validateEntryTimestamp(t, entry, 5.0)
		})
	}
}

func TestWarn(t *testing.T) {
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
			logger, logs := createObservedLogger()
			logger.Warn(tt.msg)
			
			// Verify log entry was captured
			entry := getLastEntryAtLevel(logs, zapcore.WarnLevel)
			if entry == nil {
				t.Error("expected at least one warn log entry, got none")
				return
			}
			
			if entry.Message != tt.msg {
				t.Errorf("expected message %q, got %q", tt.msg, entry.Message)
			}
			
			// Validate timestamp format
			validateEntryTimestamp(t, entry, 5.0)
		})
	}
}

func TestError(t *testing.T) {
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
			logger, logs := createObservedLogger()
			logger.Error(tt.msg)
			
			// Verify log entry was captured
			entry := getLastEntryAtLevel(logs, zapcore.ErrorLevel)
			if entry == nil {
				t.Error("expected at least one error log entry, got none")
				return
			}
			
			if entry.Message != tt.msg {
				t.Errorf("expected message %q, got %q", tt.msg, entry.Message)
			}
			
			// Validate timestamp format
			validateEntryTimestamp(t, entry, 5.0)
		})
	}
}

func TestDebugWithTags(t *testing.T) {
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
			logger, logs := createObservedLogger()
			logger.DebugWithTags(tt.msg, tt.tags)
			
			// Verify log entry was captured
			entry := getLastEntryAtLevel(logs, zapcore.DebugLevel)
			if entry == nil {
				t.Error("expected at least one debug log entry, got none")
				return
			}
			
			if entry.Message != tt.msg {
				t.Errorf("expected message %q, got %q", tt.msg, entry.Message)
			}
			
			// Validate timestamp format
			validateEntryTimestamp(t, entry, 5.0)
			
			// Verify tags were recorded as fields
			if tt.tags != nil && len(tt.tags) > 0 {
				for key, expectedValue := range tt.tags {
					found := false
					for _, field := range entry.Context {
						if field.Key == key && field.String == expectedValue {
							found = true
							break
						}
					}
					if !found && key != "" {
						t.Errorf("expected tag %q=%q in log fields", key, expectedValue)
					}
				}
			}
		})
	}
}

func TestInfoWithTags(t *testing.T) {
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
			logger, logs := createObservedLogger()
			logger.InfoWithTags(tt.msg, tt.tags)
			
			// Verify log entry was captured
			entry := getLastEntryAtLevel(logs, zapcore.InfoLevel)
			if entry == nil {
				t.Error("expected at least one info log entry, got none")
				return
			}
			
			if entry.Message != tt.msg {
				t.Errorf("expected message %q, got %q", tt.msg, entry.Message)
			}
			
			// Validate timestamp format
			validateEntryTimestamp(t, entry, 5.0)
			
			// Verify tags were recorded as fields
			if tt.tags != nil && len(tt.tags) > 0 {
				for key, expectedValue := range tt.tags {
					found := false
					for _, field := range entry.Context {
						if field.Key == key && field.String == expectedValue {
							found = true
							break
						}
					}
					if !found && key != "" {
						t.Errorf("expected tag %q=%q in log fields", key, expectedValue)
					}
				}
			}
		})
	}
}

func TestWarnWithTags(t *testing.T) {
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
			logger, logs := createObservedLogger()
			logger.WarnWithTags(tt.msg, tt.tags)
			
			// Verify log entry was captured
			entry := getLastEntryAtLevel(logs, zapcore.WarnLevel)
			if entry == nil {
				t.Error("expected at least one warn log entry, got none")
				return
			}
			
			if entry.Message != tt.msg {
				t.Errorf("expected message %q, got %q", tt.msg, entry.Message)
			}
			
			// Validate timestamp format
			validateEntryTimestamp(t, entry, 5.0)
			
			// Verify tags were recorded as fields
			if tt.tags != nil && len(tt.tags) > 0 {
				for key, expectedValue := range tt.tags {
					found := false
					for _, field := range entry.Context {
						if field.Key == key && field.String == expectedValue {
							found = true
							break
						}
					}
					if !found && key != "" {
						t.Errorf("expected tag %q=%q in log fields", key, expectedValue)
					}
				}
			}
		})
	}
}

func TestErrorWithTags(t *testing.T) {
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
			logger, logs := createObservedLogger()
			logger.ErrorWithTags(tt.msg, tt.tags)
			
			// Verify log entry was captured
			entry := getLastEntryAtLevel(logs, zapcore.ErrorLevel)
			if entry == nil {
				t.Error("expected at least one error log entry, got none")
				return
			}
			
			if entry.Message != tt.msg {
				t.Errorf("expected message %q, got %q", tt.msg, entry.Message)
			}
			
			// Validate timestamp format
			validateEntryTimestamp(t, entry, 5.0)
			
			// Verify tags were recorded as fields
			if tt.tags != nil && len(tt.tags) > 0 {
				for key, expectedValue := range tt.tags {
					found := false
					for _, field := range entry.Context {
						if field.Key == key {
							// Handle empty values specially
							if expectedValue == "" && field.String == "" {
								found = true
								break
							} else if field.String == expectedValue {
								found = true
								break
							}
						}
					}
					if !found && key != "" {
						t.Errorf("expected tag %q=%q in log fields", key, expectedValue)
					}
				}
			}
		})
	}
}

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

			// zap.Field is an opaque type, so we verify the correct number of fields were created
		})
	}

	// Test that tags are correctly converted and logged
	t.Run("converted tags in log output", func(t *testing.T) {
		logger, logs := createObservedLogger()
		testTags := map[string]string{"key": "value", "user": "alice"}
		logger.DebugWithTags("test message with converted tags", testTags)

		entry := getLastEntryAtLevel(logs, zapcore.DebugLevel)
		if entry == nil {
			t.Error("expected at least one debug log entry, got none")
			return
		}

		// Validate timestamp format
		validateEntryTimestamp(t, entry, 5.0)

		// Verify tags were recorded as fields
		for key, expectedValue := range testTags {
			found := false
			for _, field := range entry.Context {
				if field.Key == key && field.String == expectedValue {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("expected tag %q=%q in log fields", key, expectedValue)
			}
		}
	})
}
