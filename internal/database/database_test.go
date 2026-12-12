package database

import (
	"io"
	"log/slog"
	"path/filepath"
	"testing"
)

func TestOpenSQLiteInvalidPath(t *testing.T) {
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	db, err := OpenSQLite(filepath.Join(t.TempDir(), "missing", "demo.db"), logger)
	if err == nil || db != nil {
		t.Fatalf("expected connection error, got db=%v err=%v", db, err)
	}
}
