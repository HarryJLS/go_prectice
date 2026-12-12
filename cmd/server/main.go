package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gin-hello-world/internal/database"

	"github.com/gin-gonic/gin"
)

func main() {
	level := slog.LevelInfo
	if value := os.Getenv("LOG_LEVEL"); value != "" {
		if err := level.UnmarshalText([]byte(value)); err != nil {
			slog.Error("invalid LOG_LEVEL", "value", value, "error", err)
			os.Exit(1)
		}
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "demo.db"
	}
	db, err := database.OpenSQLite(dsn, logger)
	if err != nil {
		return err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	// 使用 wire 初始化所有依赖
	handlers, err := InitializeHandlers(db, logger)
	if err != nil {
		return fmt.Errorf("initialize handlers: %w", err)
	}
	defer handlers.DemoHandler.Close()

	address := os.Getenv("SERVER_ADDR")
	if address == "" {
		address = ":8081"
	}
	server := &http.Server{
		Addr: address, Handler: newRouter(handlers, logger),
		ReadHeaderTimeout: 5 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("server starting", "address", address)
		serverErrors <- server.ListenAndServe()
	}()
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		logger.Info("server shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			server.Close()
			return fmt.Errorf("shutdown server: %w", err)
		}
	}
	return nil
}

func newRouter(handlers *Handlers, logger *slog.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		begin := time.Now()
		c.Next()
		logger.InfoContext(c.Request.Context(), "http request",
			"method", c.Request.Method, "path", c.Request.URL.Path,
			"status", c.Writer.Status(), "duration", time.Since(begin))
	})
	r.Use(gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered interface{}) {
		logger.ErrorContext(c.Request.Context(), "http panic", "panic", recovered)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "internal server error"})
	}))

	api := r.Group("/api/v1")
	{
		api.GET("/hello", handlers.HelloHandler.Hello)
		api.GET("/worker/info", handlers.WorkerHandler.GetWorkerInfo)
		api.POST("/worker/task", handlers.WorkerHandler.SubmitTask)
		api.POST("/demo/tasks", handlers.DemoHandler.SubmitTask)
		api.GET("/demo/tasks/:id", handlers.DemoHandler.GetTask)

		// 雪花ID线程池相关接口
		api.POST("/snowflake/start", handlers.SnowflakeHandler.StartThreadPool)
		api.POST("/snowflake/logging/start", handlers.SnowflakeHandler.StartSnowflakeLogging)
		api.GET("/snowflake/status", handlers.SnowflakeHandler.GetThreadPoolStatus)
		api.POST("/snowflake/stop", handlers.SnowflakeHandler.StopThreadPool)
		api.POST("/snowflake/task", handlers.SnowflakeHandler.SubmitCustomTask)
	}

	return r
}
