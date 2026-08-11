package logger

import (
	"context"
	"io"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"link-shortener/internal/config"
)

type contextKey struct{}

var loggerKey = contextKey{}

// Logger wraps zerolog.Logger for structured application logging.
type Logger struct {
	z zerolog.Logger
}

// New initializes a structured Logger based on configuration.
func New(cfg config.LoggerConfig, appCfg config.AppConfig) *Logger {
	var output io.Writer = os.Stdout

	if strings.ToLower(cfg.Format) == "console" {
		output = zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
		}
	}

	level := parseLogLevel(cfg.Level)
	zerolog.SetGlobalLevel(level)

	z := zerolog.New(output).
		Level(level).
		With().
		Timestamp().
		Str("app", appCfg.Name).
		Str("env", appCfg.Environment).
		Str("version", appCfg.Version).
		Logger()

	return &Logger{z: z}
}

// NewNop creates a no-op logger for testing.
func NewNop() *Logger {
	return &Logger{z: zerolog.Nop()}
}

// WithContext returns a new context with the logger attached.
func (l *Logger) WithContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, loggerKey, l)
}

// FromContext retrieves the Logger from context, falling back to a default logger.
func FromContext(ctx context.Context) *Logger {
	if ctx == nil {
		return &Logger{z: zerolog.New(os.Stdout).With().Timestamp().Logger()}
	}
	if l, ok := ctx.Value(loggerKey).(*Logger); ok && l != nil {
		return l
	}
	return &Logger{z: zerolog.New(os.Stdout).With().Timestamp().Logger()}
}

// With creates a child logger with additional structured key-value pairs.
func (l *Logger) With(key string, val interface{}) *Logger {
	return &Logger{z: l.z.With().Interface(key, val).Logger()}
}

// WithFields creates a child logger with multiple fields.
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	ctx := l.z.With()
	for k, v := range fields {
		ctx = ctx.Interface(k, v)
	}
	return &Logger{z: ctx.Logger()}
}

// WithRequestID adds a request correlation ID to the logger.
func (l *Logger) WithRequestID(reqID string) *Logger {
	if l == nil {
		return NewNop()
	}
	return &Logger{z: l.z.With().Str("request_id", reqID).Logger()}
}

// Debug logs a debug-level message.
func (l *Logger) Debug(msg string, fields ...map[string]interface{}) {
	l.log(l.z.Debug(), msg, fields...)
}

// Info logs an info-level message.
func (l *Logger) Info(msg string, fields ...map[string]interface{}) {
	l.log(l.z.Info(), msg, fields...)
}

// Warn logs a warning-level message.
func (l *Logger) Warn(msg string, fields ...map[string]interface{}) {
	l.log(l.z.Warn(), msg, fields...)
}

// Error logs an error-level message with error detail.
func (l *Logger) Error(err error, msg string, fields ...map[string]interface{}) {
	event := l.z.Error()
	if err != nil {
		event = event.Err(err)
	}
	l.log(event, msg, fields...)
}

// Fatal logs a fatal-level message and terminates execution.
func (l *Logger) Fatal(err error, msg string, fields ...map[string]interface{}) {
	event := l.z.Fatal()
	if err != nil {
		event = event.Err(err)
	}
	l.log(event, msg, fields...)
}

func (l *Logger) log(event *zerolog.Event, msg string, fields ...map[string]interface{}) {
	if len(fields) > 0 && fields[0] != nil {
		for k, v := range fields[0] {
			event = event.Interface(k, v)
		}
	}
	event.Msg(msg)
}

func parseLogLevel(levelStr string) zerolog.Level {
	switch strings.ToLower(strings.TrimSpace(levelStr)) {
	case "debug":
		return zerolog.DebugLevel
	case "info":
		return zerolog.InfoLevel
	case "warn", "warning":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	case "fatal":
		return zerolog.FatalLevel
	default:
		return zerolog.InfoLevel
	}
}
