package logger

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

// Level represents log level
type Level int

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// Logger is a structured logger
type Logger struct {
	level  Level
	output *log.Logger
}

// Field represents a log field
type Field struct {
	Key   string
	Value interface{}
}

// Default logger instance
var defaultLogger = New(LevelInfo)

// New creates a new logger
func New(level Level) *Logger {
	return &Logger{
		level:  level,
		output: log.New(os.Stdout, "", 0),
	}
}

// SetLevel sets the global log level
func SetLevel(level Level) {
	defaultLogger.level = level
}

// F creates a field
func F(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// Debug logs at debug level
func Debug(msg string, fields ...Field) {
	defaultLogger.log(LevelDebug, msg, fields...)
}

// Info logs at info level
func Info(msg string, fields ...Field) {
	defaultLogger.log(LevelInfo, msg, fields...)
}

// Warn logs at warn level
func Warn(msg string, fields ...Field) {
	defaultLogger.log(LevelWarn, msg, fields...)
}

// Error logs at error level
func Error(msg string, err error, fields ...Field) {
	if err != nil {
		fields = append(fields, F("error", err.Error()))
	}
	defaultLogger.log(LevelError, msg, fields...)
}

func (l *Logger) log(level Level, msg string, fields ...Field) {
	if level < l.level {
		return
	}

	timestamp := time.Now().UTC().Format(time.RFC3339)
	levelStr := levelToString(level)

	// Build field string
	var fieldParts []string
	for _, f := range fields {
		// Redact sensitive values
		value := redactSensitive(f.Key, f.Value)
		fieldParts = append(fieldParts, fmt.Sprintf("%s=%v", f.Key, value))
	}

	fieldStr := ""
	if len(fieldParts) > 0 {
		fieldStr = " " + strings.Join(fieldParts, " ")
	}

	l.output.Printf("%s [%s] %s%s\n", timestamp, levelStr, msg, fieldStr)
}

func levelToString(level Level) string {
	switch level {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	default:
		return "UNKNOWN"
	}
}

// Sensitive keys that should be redacted
var sensitiveKeys = map[string]bool{
	"password":      true,
	"token":         true,
	"secret":        true,
	"authorization": true,
	"api_key":       true,
	"apikey":        true,
	"access_token":  true,
	"refresh_token": true,
	"jwt":           true,
	"bearer":        true,
}

// redactSensitive redacts sensitive values
// CRITICAL: Never log passwords, tokens, or secrets
func redactSensitive(key string, value interface{}) interface{} {
	keyLower := strings.ToLower(key)
	for sensitiveKey := range sensitiveKeys {
		if strings.Contains(keyLower, sensitiveKey) {
			return "[REDACTED]"
		}
	}
	return value
}

// Redact manually redacts a value (for explicit redaction)
func Redact(value string) string {
	if len(value) == 0 {
		return ""
	}
	return "[REDACTED]"
}
