package database

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gin-hello-world/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// OpenSQLite 连接 SQLite、检查连接并自动创建 demo_tasks 表。
func OpenSQLite(dsn string, log *slog.Logger) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: sqlLogger{log: log, level: logger.Info},
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get database connection: %w", err)
	}
	// SQLite 同时只允许一个写入者，串行使用连接也支持内存数据库。
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	if err := db.WithContext(ctx).AutoMigrate(&model.DemoTask{}); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	log.Info("database connected", "driver", "sqlite")
	return db, nil
}

// sqlLogger 将 GORM 的 SQL 日志接入 slog；正常 SQL 只在 DEBUG 级别输出。
type sqlLogger struct {
	log   *slog.Logger
	level logger.LogLevel
}

func (l sqlLogger) LogMode(level logger.LogLevel) logger.Interface {
	l.level = level
	return l
}

func (l sqlLogger) Info(ctx context.Context, message string, args ...interface{}) {
	if l.level >= logger.Info {
		l.log.InfoContext(ctx, fmt.Sprintf(message, args...))
	}
}

func (l sqlLogger) Warn(ctx context.Context, message string, args ...interface{}) {
	if l.level >= logger.Warn {
		l.log.WarnContext(ctx, fmt.Sprintf(message, args...))
	}
}

func (l sqlLogger) Error(ctx context.Context, message string, args ...interface{}) {
	if l.level >= logger.Error {
		l.log.ErrorContext(ctx, fmt.Sprintf(message, args...))
	}
}

func (l sqlLogger) Trace(ctx context.Context, begin time.Time, query func() (string, int64), err error) {
	if l.level == logger.Silent {
		return
	}
	elapsed := time.Since(begin)
	level := slog.LevelDebug
	switch {
	case err != nil && !errors.Is(err, gorm.ErrRecordNotFound) && l.level >= logger.Error:
		level = slog.LevelError
	case elapsed > 200*time.Millisecond && l.level >= logger.Warn:
		level = slog.LevelWarn
	case l.level < logger.Info:
		return
	}
	if !l.log.Enabled(ctx, level) {
		return
	}
	sql, rows := query()
	l.log.Log(ctx, level, "database query", "sql", sql, "rows", rows,
		"duration", elapsed, "error", err)
}
