module github.com/woozh02/log-lib/logger/zap

go 1.25

require (
	github.com/stretchr/testify v1.11.1
	github.com/woozh02/log-lib/logger/core v0.0.0
	go.uber.org/zap v1.27.1
)

require (
	github.com/davecgh/go-spew v1.1.1 // indirect
	github.com/pmezard/go-difflib v1.0.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/woozh02/log-lib/logger/core => ../core
