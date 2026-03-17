module github.com/woozh02/log-lib/logger/zap

go 1.25

require (
	github.com/woozh02/log-lib/logger/core v0.0.0
	go.uber.org/zap v1.26.0
)

require go.uber.org/multierr v1.10.0 // indirect

replace github.com/woozh02/log-lib/logger/core => ../core
