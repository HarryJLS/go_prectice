package worker

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

type Task func()

type WorkerPool struct {
	workerCount    int32
	maxWorkers     int32
	taskQueue      chan Task
	wg             sync.WaitGroup
	stopChan       chan struct{}
	activeWorkers  int32
	completedTasks int64
	mu             sync.RWMutex
	workers        map[int]*Worker
}

type Worker struct {
	ID          int
	StartTime   time.Time
	TaskCount   int64
	IsActive    bool
	CurrentTask string
}

type PoolInfo struct {
	MaxWorkers     int32     `json:"max_workers"`
	ActiveWorkers  int32     `json:"active_workers"`
	CompletedTasks int64     `json:"completed_tasks"`
	QueueSize      int       `json:"queue_size"`
	Workers        []*Worker `json:"workers"`
	Goroutines     int       `json:"goroutines"`
	CPUCount       int       `json:"cpu_count"`
}

func NewWorkerPool(maxWorkers int) *WorkerPool {
	return &WorkerPool{
		maxWorkers: int32(maxWorkers),
		taskQueue:  make(chan Task, maxWorkers*2),
		stopChan:   make(chan struct{}),
		workers:    make(map[int]*Worker),
	}
}

func (p *WorkerPool) Start() {
	for i := 0; i < int(p.maxWorkers); i++ {
		worker := &Worker{
			ID:        i + 1,
			StartTime: time.Now(),
			IsActive:  true,
		}

		p.mu.Lock()
		p.workers[worker.ID] = worker
		p.mu.Unlock()

		p.wg.Add(1)
		go p.worker(worker)
	}
}

func (p *WorkerPool) worker(w *Worker) {
	defer p.wg.Done()
	atomic.AddInt32(&p.activeWorkers, 1)
	defer atomic.AddInt32(&p.activeWorkers, -1)

	for {
		select {
		case task, ok := <-p.taskQueue:
			if !ok {
				return
			}

			w.CurrentTask = fmt.Sprintf("Processing task %d", w.TaskCount+1)
			atomic.AddInt64(&w.TaskCount, 1)
			atomic.AddInt64(&p.completedTasks, 1)

			task()

			w.CurrentTask = "Waiting for task"

		case <-p.stopChan:
			return
		}
	}
}

func (p *WorkerPool) Submit(task Task) {
	select {
	case p.taskQueue <- task:
	default:
		go func() {
			p.taskQueue <- task
		}()
	}
}

func (p *WorkerPool) GetPoolInfo() *PoolInfo {
	p.mu.RLock()
	workers := make([]*Worker, 0, len(p.workers))
	for _, w := range p.workers {
		workerCopy := *w
		workers = append(workers, &workerCopy)
	}
	p.mu.RUnlock()

	return &PoolInfo{
		MaxWorkers:     p.maxWorkers,
		ActiveWorkers:  atomic.LoadInt32(&p.activeWorkers),
		CompletedTasks: atomic.LoadInt64(&p.completedTasks),
		QueueSize:      len(p.taskQueue),
		Workers:        workers,
		Goroutines:     runtime.NumGoroutine(),
		CPUCount:       runtime.NumCPU(),
	}
}

func (p *WorkerPool) Stop() {
	close(p.stopChan)
	close(p.taskQueue)
	p.wg.Wait()
}
