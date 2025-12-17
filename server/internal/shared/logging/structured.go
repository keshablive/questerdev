package logging

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"time"
)

// Level represents log level
type Level int

const (
	// DEBUG level for detailed debugging info
	DEBUG Level = iota
	// INFO level for general information
	INFO
	// WARN level for warnings
	WARN
	// ERROR level for errors
	ERROR
	// FATAL level for fatal errors
	FATAL
)

func (l Level) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Entry represents a structured log entry
type Entry struct {
	Timestamp string                 `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	RequestID string                 `json:"request_id,omitempty"`
	TenantID  string                 `json:"tenant_id,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	Module    string                 `json:"module,omitempty"`
	Duration  float64                `json:"duration_ms,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Stack     string                 `json:"stack,omitempty"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
	Caller    string                 `json:"caller,omitempty"`
}

// Logger is a structured JSON logger
type Logger struct {
	mu        sync.Mutex
	output    io.Writer
	level     Level
	module    string
	requestID string
	tenantID  string
	userID    string
	fields    map[string]interface{}
}

// Config holds logger configuration
type Config struct {
	Level  Level
	Output io.Writer
}

var defaultLogger *Logger

func init() {
	defaultLogger = New(Config{
		Level:  INFO,
		Output: os.Stdout,
	})
}

// New creates a new Logger
func New(cfg Config) *Logger {
	if cfg.Output == nil {
		cfg.Output = os.Stdout
	}
	return &Logger{
		output: cfg.Output,
		level:  cfg.Level,
		fields: make(map[string]interface{}),
	}
}

// SetLevel sets the global log level
func SetLevel(level Level) {
	defaultLogger.level = level
}

// SetLevelFromString sets log level from string
func SetLevelFromString(level string) {
	switch level {
	case "debug", "DEBUG":
		SetLevel(DEBUG)
	case "info", "INFO":
		SetLevel(INFO)
	case "warn", "WARN", "warning", "WARNING":
		SetLevel(WARN)
	case "error", "ERROR":
		SetLevel(ERROR)
	case "fatal", "FATAL":
		SetLevel(FATAL)
	default:
		SetLevel(INFO)
	}
}

// WithModule returns a logger with module context
func (l *Logger) WithModule(module string) *Logger {
	return &Logger{
		output:    l.output,
		level:     l.level,
		module:    module,
		requestID: l.requestID,
		tenantID:  l.tenantID,
		userID:    l.userID,
		fields:    copyFields(l.fields),
	}
}

// WithRequestID returns a logger with request context
func (l *Logger) WithRequestID(requestID string) *Logger {
	return &Logger{
		output:    l.output,
		level:     l.level,
		module:    l.module,
		requestID: requestID,
		tenantID:  l.tenantID,
		userID:    l.userID,
		fields:    copyFields(l.fields),
	}
}

// WithTenant returns a logger with tenant context
func (l *Logger) WithTenant(tenantID string) *Logger {
	return &Logger{
		output:    l.output,
		level:     l.level,
		module:    l.module,
		requestID: l.requestID,
		tenantID:  tenantID,
		userID:    l.userID,
		fields:    copyFields(l.fields),
	}
}

// WithUser returns a logger with user context
func (l *Logger) WithUser(userID string) *Logger {
	return &Logger{
		output:    l.output,
		level:     l.level,
		module:    l.module,
		requestID: l.requestID,
		tenantID:  l.tenantID,
		userID:    userID,
		fields:    copyFields(l.fields),
	}
}

// WithField adds a field to the logger
func (l *Logger) WithField(key string, value interface{}) *Logger {
	fields := copyFields(l.fields)
	fields[key] = value
	return &Logger{
		output:    l.output,
		level:     l.level,
		module:    l.module,
		requestID: l.requestID,
		tenantID:  l.tenantID,
		userID:    l.userID,
		fields:    fields,
	}
}

// WithFields adds multiple fields to the logger
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	newFields := copyFields(l.fields)
	for k, v := range fields {
		newFields[k] = v
	}
	return &Logger{
		output:    l.output,
		level:     l.level,
		module:    l.module,
		requestID: l.requestID,
		tenantID:  l.tenantID,
		userID:    l.userID,
		fields:    newFields,
	}
}

// WithError adds an error to the logger
func (l *Logger) WithError(err error) *Logger {
	if err == nil {
		return l
	}
	return l.WithField("error", err.Error())
}

// WithDuration adds duration to the logger
func (l *Logger) WithDuration(d time.Duration) *Logger {
	return l.WithField("duration_ms", d.Milliseconds())
}

func (l *Logger) log(level Level, msg string, args ...interface{}) {
	if level < l.level {
		return
	}

	entry := Entry{
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Level:     level.String(),
		Message:   fmt.Sprintf(msg, args...),
		RequestID: l.requestID,
		TenantID:  l.tenantID,
		UserID:    l.userID,
		Module:    l.module,
	}

	// Add caller info for errors
	if level >= ERROR {
		_, file, line, ok := runtime.Caller(2)
		if ok {
			entry.Caller = fmt.Sprintf("%s:%d", file, line)
		}
	}

	// Add custom fields
	if len(l.fields) > 0 {
		entry.Fields = l.fields

		// Extract special fields
		if err, ok := l.fields["error"]; ok {
			entry.Error = fmt.Sprintf("%v", err)
			delete(entry.Fields, "error")
		}
		if dur, ok := l.fields["duration_ms"]; ok {
			if d, ok := dur.(int64); ok {
				entry.Duration = float64(d)
			}
			delete(entry.Fields, "duration_ms")
		}
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	// Write JSON
	data, _ := json.Marshal(entry)
	l.output.Write(data)
	l.output.Write([]byte("\n"))
}

// Debug logs at DEBUG level
func (l *Logger) Debug(msg string, args ...interface{}) {
	l.log(DEBUG, msg, args...)
}

// Info logs at INFO level
func (l *Logger) Info(msg string, args ...interface{}) {
	l.log(INFO, msg, args...)
}

// Warn logs at WARN level
func (l *Logger) Warn(msg string, args ...interface{}) {
	l.log(WARN, msg, args...)
}

// Error logs at ERROR level
func (l *Logger) Error(msg string, args ...interface{}) {
	l.log(ERROR, msg, args...)
}

// Fatal logs at FATAL level and exits
func (l *Logger) Fatal(msg string, args ...interface{}) {
	l.log(FATAL, msg, args...)
	os.Exit(1)
}

// Package-level functions using default logger

// Debug logs at DEBUG level
func Debug(msg string, args ...interface{}) {
	defaultLogger.log(DEBUG, msg, args...)
}

// Info logs at INFO level
func Info(msg string, args ...interface{}) {
	defaultLogger.log(INFO, msg, args...)
}

// Warn logs at WARN level
func Warn(msg string, args ...interface{}) {
	defaultLogger.log(WARN, msg, args...)
}

// Error logs at ERROR level
func Error(msg string, args ...interface{}) {
	defaultLogger.log(ERROR, msg, args...)
}

// Fatal logs at FATAL level and exits
func Fatal(msg string, args ...interface{}) {
	defaultLogger.log(FATAL, msg, args...)
	os.Exit(1)
}

// WithModule returns default logger with module
func WithModule(module string) *Logger {
	return defaultLogger.WithModule(module)
}

// WithRequestID returns default logger with request ID
func WithRequestID(requestID string) *Logger {
	return defaultLogger.WithRequestID(requestID)
}

// WithField returns default logger with field
func WithField(key string, value interface{}) *Logger {
	return defaultLogger.WithField(key, value)
}

// WithFields returns default logger with fields
func WithFields(fields map[string]interface{}) *Logger {
	return defaultLogger.WithFields(fields)
}

// WithError returns default logger with error
func WithError(err error) *Logger {
	return defaultLogger.WithError(err)
}

func copyFields(src map[string]interface{}) map[string]interface{} {
	dst := make(map[string]interface{}, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}
