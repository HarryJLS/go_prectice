package worker

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// SnowflakeThreadPool 雪花ID线程池的具体实现
type SnowflakeThreadPool struct {
	maxWorkers     int32
	activeWorkers  int32
	completedTasks int64
	taskQueue      chan func()
	stopChan       chan struct{}
	wg             sync.WaitGroup
	isRunning      bool
	mu             sync.RWMutex
	logger         *Logger
	snowflakeGen   *SnowflakeGenerator
}

// NewSnowflakeThreadPool 创建新的雪花ID线程池
func NewSnowflakeThreadPool(maxWorkers int, machineID int64) *SnowflakeThreadPool {
	return &SnowflakeThreadPool{
		maxWorkers:   int32(maxWorkers),
		taskQueue:    make(chan func(), maxWorkers*2),
		stopChan:     make(chan struct{}),
		logger:       NewLogger("SnowflakeThreadPool"),
		snowflakeGen: NewSnowflakeGenerator(machineID),
	}
}

// Start 启动线程池
func (stp *SnowflakeThreadPool) Start(ctx context.Context) error {
	stp.mu.Lock()
	defer stp.mu.Unlock()

	if stp.isRunning {
		return fmt.Errorf("thread pool is already running")
	}

	stp.isRunning = true
	stp.logger.Info("Starting thread pool with %d workers", stp.maxWorkers)

	// 启动工作协程
	for i := 0; i < int(stp.maxWorkers); i++ {
		stp.wg.Add(1)
		go stp.worker(ctx, i+1)
	}

	stp.logger.Info("Thread pool started successfully")
	return nil
}

// worker 工作协程
func (stp *SnowflakeThreadPool) worker(ctx context.Context, workerID int) {
	defer stp.wg.Done()
	atomic.AddInt32(&stp.activeWorkers, 1)
	defer atomic.AddInt32(&stp.activeWorkers, -1)

	stp.logger.Info("Worker %d started", workerID)

	for {
		select {
		case task, ok := <-stp.taskQueue:
			if !ok {
				stp.logger.Info("Worker %d shutting down - task queue closed", workerID)
				return
			}

			stp.logger.Debug("Worker %d executing task", workerID)
			task()
			atomic.AddInt64(&stp.completedTasks, 1)

		case <-stp.stopChan:
			stp.logger.Info("Worker %d shutting down - stop signal received", workerID)
			return

		case <-ctx.Done():
			stp.logger.Info("Worker %d shutting down - context cancelled", workerID)
			return
		}
	}
}

// Submit 提交任务到线程池
func (stp *SnowflakeThreadPool) Submit(task func()) error {
	stp.mu.RLock()
	if !stp.isRunning {
		stp.mu.RUnlock()
		return fmt.Errorf("thread pool is not running")
	}
	stp.mu.RUnlock()

	select {
	case stp.taskQueue <- task:
		return nil
	default:
		// 队列满了，异步提交
		go func() {
			stp.taskQueue <- task
		}()
		return nil
	}
}

// StartSnowflakeLogging 启动雪花ID打印任务
func (stp *SnowflakeThreadPool) StartSnowflakeLogging(ctx context.Context, interval time.Duration) error {
	if interval <= 0 {
		interval = time.Second
	}

	stp.logger.Info("Starting snowflake ID logging with interval %v", interval)

	// 为每个工作协程创建雪花ID打印任务
	for i := 0; i < int(stp.maxWorkers); i++ {
		workerID := i + 1

		task := func(wID int) func() {
			return func() {
				ticker := time.NewTicker(interval)
				defer ticker.Stop()

				for {
					select {
					case <-ticker.C:
						snowflakeID := stp.snowflakeGen.GenerateRandom()
						stp.logger.Info("Worker %d generated snowflake ID: %d", wID, snowflakeID)

					case <-ctx.Done():
						stp.logger.Info("Worker %d stopping snowflake logging - context cancelled", wID)
						return

					case <-stp.stopChan:
						stp.logger.Info("Worker %d stopping snowflake logging - stop signal", wID)
						return
					}
				}
			}
		}(workerID)

		if err := stp.Submit(task); err != nil {
			return fmt.Errorf("failed to submit snowflake logging task for worker %d: %v", workerID, err)
		}
	}

	return nil
}

// Stop 停止线程池
func (stp *SnowflakeThreadPool) Stop() error {
	stp.mu.Lock()
	defer stp.mu.Unlock()

	if !stp.isRunning {
		return fmt.Errorf("thread pool is not running")
	}

	stp.logger.Info("Stopping thread pool...")

	close(stp.stopChan)
	close(stp.taskQueue)
	stp.isRunning = false

	stp.wg.Wait()

	stp.logger.Info("Thread pool stopped successfully")
	return nil
}

// GetStatus 获取线程池状态
func (stp *SnowflakeThreadPool) GetStatus() ThreadPoolStatus {
	stp.mu.RLock()
	defer stp.mu.RUnlock()

	return ThreadPoolStatus{
		WorkerCount:    stp.maxWorkers,
		ActiveWorkers:  atomic.LoadInt32(&stp.activeWorkers),
		CompletedTasks: atomic.LoadInt64(&stp.completedTasks),
		QueueSize:      len(stp.taskQueue),
		IsRunning:      stp.isRunning,
	}
}
