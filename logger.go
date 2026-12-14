package logger

import (
	"context"
	"log/slog"
	"os"

	"github.com/go-logr/logr"
	"github.com/sdcio/logger/replaceattr"
)

// slog uses negative levels to increase verbosity, but logr uses positive
// There is a mapping such that calling log.V(x) will translate this to call
// slog's handler with Level(-x). We therefore need to use increasingly positive
// values to imply increased log level
const (
	VDebug = -int(slog.LevelDebug)
	VTrace = 8
)

// LevelTrace is the slog level that log.V(VTrace) is mapped to.
const LevelTrace = slog.Level(-VTrace)

var replaceAttr = replaceattr.Chain(
	replaceattr.Time,
	replaceattr.Level(LevelTrace, "TRACE"),
)

// ReplaceAttr is the slog.HandlerOptions.ReplaceAttr used by DefaultLogger.
// It formats the time as UTC RFC 3339 and renders LevelTrace as "TRACE"
// instead of "DEBUG-4". Use replaceattr.Chain to combine it with other functions.
func ReplaceAttr(groups []string, a slog.Attr) slog.Attr {
	return replaceAttr(groups, a)
}

var fallbackLogger logr.Logger
var DefaultLogger logr.Logger

func init() {
	DefaultLogger = logr.FromSlogHandler(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:       LevelTrace,
		ReplaceAttr: ReplaceAttr,
	}))
	fallbackLogger = DefaultLogger.WithName("fallback-logger")
}

func SetDefaultLogger(logger logr.Logger) {
	DefaultLogger = logger
}

func FromContext(ctx context.Context) logr.Logger {
	log := fallbackLogger
	if cLog, err := logr.FromContext(ctx); err == nil {
		log = cLog
	}
	return log
}

func IntoContext(ctx context.Context, logger logr.Logger) context.Context {
	return logr.NewContext(ctx, logger)
}
