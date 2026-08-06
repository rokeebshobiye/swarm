package orion_test

import (
	"io"
	"log/slog"
	"testing"
)

func nilLogger(t *testing.T) *slog.Logger {
	t.Helper()
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
