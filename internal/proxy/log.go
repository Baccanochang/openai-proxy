package proxy

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"
)

var (
	logFile *os.File
	logMu   sync.Mutex
	logOnce sync.Once
)

// initLogFile opens or creates the log file.
func initLogFile() {
	logOnce.Do(func() {
		var err error
		logFile, err = os.OpenFile("openai-proxy.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to open log file: %v\n", err)
		}
	})
}

// logWrite writes a formatted message to the log file.
func logWrite(format string, args ...interface{}) {
	initLogFile()
	logMu.Lock()
	defer logMu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	msg := fmt.Sprintf("[%s] %s\n", timestamp, fmt.Sprintf(format, args...))

	if logFile != nil {
		logFile.WriteString(msg)
	}
	// Also print to stderr so it shows in console
	fmt.Fprint(os.Stderr, msg)
}

// sanitize truncates long strings for logging.
func sanitize(s string, maxLen int) string {
	if len(s) > maxLen {
		return s[:maxLen] + "...(truncated)"
	}
	return strings.ReplaceAll(s, "\n", "\\n")
}
