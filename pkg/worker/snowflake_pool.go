package worker

import (
	"context"
	"time"
)

// ThreadPool 线程池接口，定义了线程池的基本操作
type ThreadPool interface {
	// Start 启动线程池
	Start(ctx context.Context) error

	// Submit 提交任务到线程池
	Submit(task func()) error

	// StartSnowflakeLogging 启动雪花ID打印任务
	StartSnowflakeLogging(ctx context.Context, interval time.Duration) error

	// Stop 停止线程池
	Stop() error

	// GetStatus 获取线程池状态
	GetStatus() ThreadPoolStatus
}

// ThreadPoolStatus 线程池状态信息
type ThreadPoolStatus struct {
	WorkerCount    int32 `json:"worker_count"`
	ActiveWorkers  int32 `json:"active_workers"`
	CompletedTasks int64 `json:"completed_tasks"`
	QueueSize      int   `json:"queue_size"`
	IsRunning      bool  `json:"is_running"`
}
