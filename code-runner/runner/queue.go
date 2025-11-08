package runner

import (
	"sync"
)

type ExecutionTask struct {
	ID          string
	CallbackUrl string
	Code        string
	Lang        string
	Tests       string
}

type ExecutionResult struct {
	TaskID      string
	CallbackUrl string
	Success     bool
	Output      string
	Error       string
}

type Queue struct {
	tasks    chan ExecutionTask
	results  chan ExecutionResult
	mu       sync.Mutex
	maxSize  int
}

func NewQueue(maxSize int) *Queue {
	return &Queue{
		tasks:   make(chan ExecutionTask, maxSize),
		results: make(chan ExecutionResult, maxSize),
		maxSize: maxSize,
	}
}

func (q *Queue) AddTask(task ExecutionTask) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	select {
	case q.tasks <- task:
		return nil
	default:
		return &QueueFullError{}
	}
}

func (q *Queue) GetTask() <-chan ExecutionTask {
	return q.tasks
}

func (q *Queue) SendResult(result ExecutionResult) {
	q.results <- result
}

func (q *Queue) GetResults() <-chan ExecutionResult {
	return q.results
}

type QueueFullError struct{}

func (e *QueueFullError) Error() string {
	return "Queue is full, please try again later"
}
