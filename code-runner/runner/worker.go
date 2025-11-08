package runner

import (
	"context"
	"fmt"
	"log"
	"sync"
)

type WorkerPool struct {
	queue          *Queue
	workerCount    int
	dockerManager  *DockerManager
	webhookService *WebhookService
	wg             sync.WaitGroup
	ctx            context.Context
	cancel         context.CancelFunc
}

func NewWorkerPool(workerCount int, queue *Queue) *WorkerPool {
	ctx, cancel := context.WithCancel(context.Background())
	dockerManager, err := NewDockerManager(ctx)
	if err != nil {
		log.Fatalf("Failed to initialize Docker manager: %v", err)
	}

	return &WorkerPool{
		queue:          queue,
		workerCount:    workerCount,
		dockerManager:  dockerManager,
		webhookService: NewWebhookService(),
		ctx:            ctx,
		cancel:         cancel,
	}
}

func (wp *WorkerPool) Start() {
	log.Printf("Starting worker pool with %d workers\n", wp.workerCount)

	for i := 0; i < wp.workerCount; i++ {
		wp.wg.Add(1)
		go wp.worker(i)
	}

	// Start result processor
	go wp.processResults()
}

func (wp *WorkerPool) worker(id int) {
	defer wp.wg.Done()

	log.Printf("Worker %d started\n", id)

	for {
		select {
		case <-wp.ctx.Done():
			log.Printf("Worker %d stopping\n", id)
			return
		case task := <-wp.queue.GetTask():
			log.Printf("Worker %d processing task %s\n", id, task.ID)
			result := wp.executeTask(task)
			wp.queue.SendResult(result)
		}
	}
}

func (wp *WorkerPool) executeTask(task ExecutionTask) ExecutionResult {
	output, err := wp.dockerManager.ExecuteCode(task.Lang, task.Code, task.Tests)

	result := ExecutionResult{
		TaskID:      task.ID,
		CallbackUrl: task.CallbackUrl,
		Success:     err == nil,
		Output:      output,
	}

	if err != nil {
		result.Error = err.Error()
	}

	return result
}

func (wp *WorkerPool) processResults() {
	for {
		select {
		case <-wp.ctx.Done():
			return
		case result := <-wp.queue.GetResults():
			log.Printf("Processing result for task %s\n", result.TaskID)

			// Send webhook to callback URL
			err := wp.webhookService.SendWebhook(result.CallbackUrl, result)
			if err != nil {
				log.Printf("Failed to send webhook for task %s: %v\n", result.TaskID, err)
			}
		}
	}
}

func (wp *WorkerPool) Stop() {
	fmt.Println("Stopping worker pool...")
	wp.cancel()
	wp.wg.Wait()
	wp.dockerManager.Close()
	fmt.Println("Worker pool stopped")
}
