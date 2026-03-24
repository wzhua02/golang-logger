```
internal/
    core/
        logger.go
        noop.go
    zap/
        zap.go
        zap_test.go
logger.go
go.mod
Dockerfile
Jenkinsfile
```

I would like to change the project such that it follows the above structure. Refactor the relevant files, then create ./logger.go at root directory and add the following methods.

```
func GetLogger() core.Logger {
    return zap.GetLogger()
}

func GetDevLogger() core.Logger {
    return zap.GetDevLogger()
}
```
