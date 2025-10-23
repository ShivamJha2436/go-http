package utils

import (
	"fmt"
	"time"
)

// LogLevel type to represent log severity
type LogLevel string

const (
	INFO    LogLevel = "INFO"
	WARN    LogLevel = "WARN"
	ERROR   LogLevel = "ERROR"
	CONNECT LogLevel = "CONNECT"
)

// Log prints a log message with timestamp and level
func Log(level LogLevel, msg string, args ...interface{}) {
	timestamp := time.Now().Format("15:04:05")
	prefix := fmt.Sprintf("[%s] [%s]", timestamp, level)
	fmt.Printf("%s %s\n", prefix, fmt.Sprintf(msg, args...))
}

// Shortcut helper functions
func Info(msg string, args ...interface{}) {
	Log(INFO, msg, args...)
}

func Warn(msg string, args ...interface{}) {
	Log(WARN, msg, args...)
}

func Error(msg string, args ...interface{}) {
	Log(ERROR, msg, args...)
}

func Connect(msg string, args ...interface{}) {
	Log(CONNECT, msg, args...)
}
