package proxy

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

// LogLevel represents the severity of a log message.
type LogLevel int

const (
	LogDebug LogLevel = 0
	LogInfo  LogLevel = 1
	LogWarn  LogLevel = 2
	LogError LogLevel = 3
)

var (
	logFile  *os.File
	logMu    sync.Mutex
	logOnce  sync.Once
	logLevel LogLevel = LogInfo
)

// SetLogLevel sets the minimum log level that will be output.
func SetLogLevel(level string) {
	switch strings.ToLower(level) {
	case "debug":
		logLevel = LogDebug
	case "info":
		logLevel = LogInfo
	case "warn":
		logLevel = LogWarn
	case "error":
		logLevel = LogError
	default:
		logLevel = LogInfo
	}
}

func initLogFile() {
	logOnce.Do(func() {
		var err error
		logFile, err = os.OpenFile("openai-proxy.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to open log file: %v\n", err)
		}
	})
}

func logf(level LogLevel, format string, args ...interface{}) {
	if level < logLevel {
		return
	}
	initLogFile()
	logMu.Lock()
	defer logMu.Unlock()

	levelStr := "INFO"
	switch level {
	case LogDebug:
		levelStr = "DEBUG"
	case LogWarn:
		levelStr = "WARN"
	case LogError:
		levelStr = "ERROR"
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	msg := fmt.Sprintf("[%s] [%s] %s\n", timestamp, levelStr, fmt.Sprintf(format, args...))

	if logFile != nil {
		logFile.WriteString(msg)
	}
	fmt.Fprint(os.Stderr, msg)
}

func logDebug(format string, args ...interface{}) { logf(LogDebug, format, args...) }
func logInfo(format string, args ...interface{})  { logf(LogInfo, format, args...) }
func logWarn(format string, args ...interface{})  { logf(LogWarn, format, args...) }
func logError(format string, args ...interface{}) { logf(LogError, format, args...) }

// sanitize truncates long strings for logging.
func sanitize(s string, maxLen int) string {
	if len(s) > maxLen {
		return s[:maxLen] + "...(truncated)"
	}
	return strings.ReplaceAll(s, "\n", "\\n")
}