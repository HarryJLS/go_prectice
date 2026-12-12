package service

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"gin-hello-world/internal/database"
)

func TestDemoTaskCompletesAfterRequestCancellationAndPersists(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	dsn := filepath.Join(t.TempDir(), "demo.db")
	db, err := database.OpenSQLite(dsn, logger)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	t.Cleanup(func() { sqlDB.Close() })
	demo := NewDemoService(db, logger)
	t.Cleanup(demo.Close)
	ctx, cancel := context.WithCancel(context.Background())
	task, err := demo.Submit(ctx, "hello gorm")
	cancel()
	if err != nil {
		t.Fatal(err)
	}
	if task.ID == 0 || task.Status != "pending" {
		t.Fatalf("unexpected submitted task: %+v", task)
	}
	demo.Close()
	if task.Status != "pending" {
		t.Fatal("goroutine modified the response task")
	}
	if _, err := demo.Submit(context.Background(), "after close"); !errors.Is(err, ErrDemoClosed) {
		t.Fatalf("submit after close: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}
	// 重新连接文件数据库，验证结果已经持久化。
	reopened, err := database.OpenSQLite(dsn, logger)
	if err != nil {
		t.Fatal(err)
	}
	reopenedSQL, _ := reopened.DB()
	defer reopenedSQL.Close()
	stored, err := NewDemoService(reopened, logger).Get(context.Background(), task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.Status != "completed" || stored.Result != "HELLO GORM" {
		t.Fatalf("unexpected stored task: %+v", stored)
	}
	for _, message := range []string{"async task started", "async task completed"} {
		if !strings.Contains(logs.String(), message) {
			t.Errorf("missing log %q", message)
		}
	}
}

func TestDemoConcurrentSubmitAndClose(t *testing.T) {
	db, err := database.OpenSQLite(":memory:", slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	demo := NewDemoService(db, slog.Default())
	defer demo.Close()
	var callers sync.WaitGroup
	for i := 0; i < 32; i++ {
		callers.Add(1)
		go func() {
			defer callers.Done()
			_, err := demo.Submit(context.Background(), "concurrent")
			if err != nil && !errors.Is(err, ErrDemoClosed) && !errors.Is(err, ErrDemoBusy) {
				t.Errorf("unexpected submit error: %v", err)
			}
		}()
	}
	demo.Close()
	callers.Wait()
	var pending int64
	if err := db.Table("demo_tasks").Where("status = ?", "pending").Count(&pending).Error; err != nil {
		t.Fatal(err)
	}
	if pending != 0 {
		t.Fatalf("close left %d tasks pending", pending)
	}
}
