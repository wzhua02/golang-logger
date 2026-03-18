Context:
I want to create unit tests for each log method in zap.go. The unit tests should use the GetLogger() method, then followed by table of test cases, then a for loop to run each test cases.
For instance:

```
TestWarn(t *testing.T) {
    logger := zapLogs.GetLogger()
    testcases := []struct {
        // suggest the struct
    }
    for _, tt in range(testcases){
        // ensure that each testcase using the logger produces the logs with the desired fields
        // the fields includes message, level, and timestamp has to be in ISO8601 format, timestamp should be checked using time.Parse
    }
}
```

The expected output for the functions are:

```
// logger.Warn("test") produces:
{
    "timestamp": "2025-01-02T03:04:05Z",
    "message": "test",
    "level": "WARN",
}
```

```
// given
// tags := {"user_id": "456", "action": "login", "status": "success"}
// logger.WarnWithTags("test", tags) produces:
{
    "timestamp": "2025-01-02T03:04:05Z",
    "message": "test",
    "level": "WARN",
    "user_id": "456",
    "action": "login",
    "status": "success"
}
```

regarding timestamp checking, I would like to use a fixedClock, so the following should be used:

```
type fixedClock struct{ t time.Time }
func (c fixedClock) Now() time.Time {return c.t}
func (c fixedClock) NewTicker(d time.Duration) *time.Ticker {return &time.Ticker{}}
func newTestLogger() {
    //implementation should be similar to initZapLogger, but uses buffer and the fixed clock
}

func matchTimeFormat(t *testing.T, timeStr string) {
    layout := "2006-01-02T15:04:05.000Z"
    _, err := time.Parse(layout, timeStr)
    requireNoErrorf(
        t,
        err,
        "Timestamp should match ISO8601, got: %s",
        timeStr
    )
}
```
