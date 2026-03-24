package logger

import (
	"github.com/woozh02/log-lib/internal/core"
	"github.com/woozh02/log-lib/internal/zap"
)

// GetLogger returns a production-configured logger
func GetLogger() core.Logger {
	return zap.GetLogger()
}

// GetDevLogger returns a development-configured logger
func GetDevLogger() core.Logger {
	return zap.GetDevLogger()
}
