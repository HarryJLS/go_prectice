package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"gin-hello-world/internal/model"

	"gorm.io/gorm"
)

var (
	ErrDemoClosed = errors.New("demo service is shutting down")
	ErrDemoBusy   = errors.New("too many running demo tasks")
)

type DemoService struct {
	db     *gorm.DB
	logger *slog.Logger
	mu     sync.Mutex
	closed bool
	wg     sync.WaitGroup
	slots  chan struct{}
}

func NewDemoService(db *gorm.DB, logger *slog.Logger) *DemoService {
	return &DemoService{db: db, logger: logger, slots: make(chan struct{}, 16)}
}

func (s *DemoService) Submit(ctx context.Context, message string) (*model.DemoTask, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, ErrDemoClosed
	}
	select {
	case s.slots <- struct{}{}:
	default:
		return nil, ErrDemoBusy
	}
	task := &model.DemoTask{Message: message, Status: "pending"}
	if err := s.db.WithContext(ctx).Create(task).Error; err != nil {
		<-s.slots
		return nil, err
	}
	s.wg.Add(1)
	// 只传递任务数据，不在 goroutine 中使用 gin.Context 或请求的 context。
	go func(id uint, message string) {
		defer s.wg.Done()
		defer func() { <-s.slots }()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.logger.InfoContext(ctx, "async task started", "task_id", id)
		time.Sleep(100 * time.Millisecond) // 模拟耗时操作。
		result := strings.ToUpper(message)
		err := s.db.WithContext(ctx).Model(&model.DemoTask{}).Where("id = ?", id).
			Updates(map[string]interface{}{"status": "completed", "result": result}).Error
		if err != nil {
			s.logger.ErrorContext(ctx, "async task failed", "task_id", id, "error", err)
			// 用独立超时尝试记录失败状态。
			failureCtx, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			if updateErr := s.db.WithContext(failureCtx).Model(&model.DemoTask{}).
				Where("id = ?", id).Update("status", "failed").Error; updateErr != nil {
				s.logger.ErrorContext(failureCtx, "save failed task status", "task_id", id, "error", updateErr)
			}
			return
		}
		s.logger.InfoContext(ctx, "async task completed", "task_id", id, "result", result)
	}(task.ID, task.Message)
	return task, nil
}

func (s *DemoService) Get(ctx context.Context, id uint) (*model.DemoTask, error) {
	var task model.DemoTask
	if err := s.db.WithContext(ctx).First(&task, id).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

// Close 停止接收新任务，并等待已经启动的 goroutine 完成后再关闭数据库。
func (s *DemoService) Close() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	s.wg.Wait()
}
