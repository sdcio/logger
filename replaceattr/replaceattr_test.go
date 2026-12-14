package replaceattr_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/sdcio/logger/replaceattr"
)

func TestLevel(t *testing.T) {
	trace := replaceattr.Level(-8, "TRACE")

	tests := []struct {
		name   string
		groups []string
		attr   slog.Attr
		want   string
	}{
		{"below", nil, slog.Any(slog.LevelKey, slog.Level(-12)), "TRACE-4"},
		{"exact", nil, slog.Any(slog.LevelKey, slog.Level(-8)), "TRACE"},
		{"above falls back to default", nil, slog.Any(slog.LevelKey, slog.Level(-6)), "DEBUG-2"},
		{"builtin debug", nil, slog.Any(slog.LevelKey, slog.LevelDebug), "DEBUG"},
		{"builtin offset", nil, slog.Any(slog.LevelKey, slog.Level(10)), "ERROR+2"},
		{"in group", []string{"g"}, slog.Any(slog.LevelKey, slog.Level(-8)), "DEBUG-4"},
		{"other key", nil, slog.Any("other", slog.Level(-8)), "DEBUG-4"},
		{"non-level value", nil, slog.String(slog.LevelKey, "custom"), "custom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := trace(tt.groups, tt.attr).Value.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTime(t *testing.T) {
	ts := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("CET", 3600))
	if got := replaceattr.Time(nil, slog.Time(slog.TimeKey, ts)).Value.String(); got != "2026-01-02T02:04:05Z" {
		t.Errorf("got %q", got)
	}
}

func TestChain(t *testing.T) {
	setValue := func(_ []string, a slog.Attr) slog.Attr {
		a.Value = slog.StringValue("set")
		return a
	}
	drop := func([]string, slog.Attr) slog.Attr { return slog.Attr{} }

	if got := replaceattr.Chain(replaceattr.Time, setValue)(nil, slog.String("k", "v")); got.Value.String() != "set" {
		t.Errorf("got %q, want %q", got.Value.String(), "set")
	}
	if got := replaceattr.Chain(drop, setValue)(nil, slog.String("k", "v")); !got.Equal(slog.Attr{}) {
		t.Errorf("expected dropped attr, got %v", got)
	}
}
