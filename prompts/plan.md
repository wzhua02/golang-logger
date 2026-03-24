Logging Library Design Plan

1. Goals

Pluggable logging backend (Zap, OpenTelemetry, etc.)

Minimal dependencies for users (only pull what’s needed)

Typed fields for structured logging

Simple API with GetLogger() / GetDevLogger()

Support both plain logs and logs with tags (map[string]string)

Support both plain logs and logs with tags (map[string]string)

2. Repo Structure (Multi-Module)
   logger/ ← repo root (optional go.mod)
   ├── core/ ← Core module: defines interface & typed fields
   │ ├── go.mod ← module github.com/yourorg/logger/core
   │ ├── logger.go
   │ ├── field.go
   │ └── noop.go
   ├── zap/ ← Zap adapter module
   │ ├── go.mod ← module github.com/yourorg/logger/zap
   │ └── zap.go
   ├── otel/ ← OTel adapter module
   │ ├── go.mod ← module github.com/yourorg/logger/otel
   │ └── otel.go
   └── go.work ← optional workspace file for local development

Core module has no external dependencies

Each adapter has its own go.mod and depends on core + backend library

Users can import just the backend adapter; Go pulls core automatically

3. Core Module (core)

Path: github.com/yourorg/logger/core

logger.go — Logger interface
package logger

```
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
```

field.go — Typed Field Helpers

```
package logger

type FieldType int

const (
TypeString FieldType = iota
TypeInt
TypeBool
)

type Field struct {
Key string
Type FieldType
Str string
Int int64
Bool bool
}

func String(key, val string) Field { return Field{Key: key, Type: TypeString, Str: val} }
func Int(key string, val int) Field { return Field{Key: key, Type: TypeInt, Int: int64(val)} }
func Bool(key string, val bool) Field { return Field{Key: key, Type: TypeBool, Bool: val} }

func TagsToFields(tags map[string]string) []Field {
fields := make([]Field, 0, len(tags))
for k, v := range tags {
fields = append(fields, Field{Key: k, Type: TypeString, Str: v})
}
return fields
}

noop.go — Noop Logger for Tests
package logger

type NoopLogger struct{}

func (NoopLogger) Debug(msg string) {}
func (NoopLogger) Info(msg string) {}
func (NoopLogger) Warn(msg string) {}
func (NoopLogger) Error(msg string) {}
func (NoopLogger) DebugWithTags(msg string, tags map[string]string) {}
func (NoopLogger) InfoWithTags(msg string, tags map[string]string) {}
func (NoopLogger) WarnWithTags(msg string, tags map[string]string) {}
func (NoopLogger) ErrorWithTags(msg string, tags map[string]string) {}

func NewNoop() Logger { return NoopLogger{} }
```

4. Zap Adapter Module (zap)

Path: github.com/yourorg/logger/zap

zap.go
package zapadapter

import (
core "github.com/yourorg/logger/core"
"go.uber.org/zap"
)

type ZapLogger struct {
log \*zap.Logger
}

func GetLogger() core.Logger {
z, \_ := zap.NewProduction()
return &ZapLogger{log: z}
}

func GetDevLogger() core.Logger {
z, \_ := zap.NewDevelopment()
return &ZapLogger{log: z}
}

// Basic log methods
func (l *ZapLogger) Debug(msg string) { l.log.Debug(msg) }
func (l *ZapLogger) Info(msg string) { l.log.Info(msg) }
func (l *ZapLogger) Warn(msg string) { l.log.Warn(msg) }
func (l *ZapLogger) Error(msg string) { l.log.Error(msg) }

// Log with tags
func (l *ZapLogger) DebugWithTags(msg string, tags map[string]string) { l.log.Debug(msg, convertTags(tags)...) }
func (l *ZapLogger) InfoWithTags(msg string, tags map[string]string) { l.log.Info(msg, convertTags(tags)...) }
func (l *ZapLogger) WarnWithTags(msg string, tags map[string]string) { l.log.Warn(msg, convertTags(tags)...) }
func (l *ZapLogger) ErrorWithTags(msg string, tags map[string]string) { l.log.Error(msg, convertTags(tags)...) }

// convert map[string]string → []zap.Field
func convertTags(tags map[string]string) []zap.Field {
fields := make([]zap.Field, 0, len(tags))
for k, v := range tags {
fields = append(fields, zap.String(k, v))
}
return fields
}

Depends on core and go.uber.org/zap

Converts tags to backend fields in WithTags methods

Provides GetLogger() and GetDevLogger()

5. OTel Adapter Module (otel) (Do not implement yet)

Will have the same structure as Zap adapter

Depends on core + OpenTelemetry logging library

Converts map[string]string tags to OTel attributes

6. User Experience
   import zapadapter "github.com/yourorg/logger/zap"

func main() {
log := zapadapter.GetLogger() // production logger
devLog := zapadapter.GetDevLogger() // development logger

    log.Info("Server started")
    log.InfoWithTags("New user registered", map[string]string{
        "user": "alice",
        "env":  "prod",
    })

    devLog.Debug("Debugging mode enabled")

}

Only installs Zap + core module

OTel users install github.com/yourorg/logger/otel instead

7. Key Design Principles

Core module is backend-agnostic

Adapters are thin: convert core structures to backend types

Typed fields: avoid reflection, make adapters fast and maintainable

Multi-module repo: each backend has its own go.mod

GetLogger / GetDevLogger: standard factory methods for prod/dev configs

WithTags API: flexible map-based structured logging

8. Testing Strategy

Core Module Tests:

- field_test.go: Test String(), Int(), Bool() field constructors and TagsToFields() conversion
- No dedicated test for NoopLogger: it's a test double with no logic; interface satisfaction is compiler-verified

Zap Adapter Tests:

- zap_test.go: Test GetLogger() and GetDevLogger() factories
- Test convertTags() function for proper tag-to-zap conversion
- Integration test: verify logging with tags doesn't panic

Run tests with: go test ./... (from each module directory)
