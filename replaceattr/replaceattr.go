// Package replaceattr provides composable functions for use as
// slog.HandlerOptions.ReplaceAttr.
package replaceattr

import (
	"fmt"
	"log/slog"
	"time"
)

// Func is the signature of slog.HandlerOptions.ReplaceAttr.
type Func = func(groups []string, a slog.Attr) slog.Attr

// Chain returns a Func that applies fns in order, passing each result to the
// next. It stops early if a Func drops the attribute by returning a zero Attr.
func Chain(fns ...Func) Func {
	return func(groups []string, a slog.Attr) slog.Attr {
		for _, fn := range fns {
			a = fn(groups, a)
			if a.Equal(slog.Attr{}) {
				return a
			}
		}
		return a
	}
}

// Time formats time values with key slog.TimeKey as UTC RFC 3339.
func Time(_ []string, a slog.Attr) slog.Attr {
	if a.Key == slog.TimeKey && a.Value.Kind() == slog.KindTime {
		a.Value = slog.StringValue(a.Value.Time().UTC().Format(time.RFC3339))
	}
	return a
}

// Level returns a Func that renders the level attribute as name for level, and
// as name with a negative offset for lower levels (e.g. "TRACE-2"). Higher
// levels keep slog's default formatting.
func Level(level slog.Level, name string) Func {
	return func(groups []string, a slog.Attr) slog.Attr {
		if len(groups) != 0 || a.Key != slog.LevelKey {
			return a
		}
		l, ok := a.Value.Any().(slog.Level)
		if !ok || l > level {
			return a
		}
		s := name
		if l < level {
			s = fmt.Sprintf("%s%+d", name, l-level)
		}
		a.Value = slog.StringValue(s)
		return a
	}
}
