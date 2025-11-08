package runner

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

var (
	globalQueue      *Queue
	globalWorkerPool *WorkerPool
	globalDockerMgr  *DockerManager
)

// Language mapping from frontend names to runner names
var languageMap = map[string]string{
	"javascript": "nodejs",
	"python":     "python",
	"go":         "go",
	"nodejs":     "nodejs",
	"java":       "java",
	"cpp":        "cpp",
	"c":          "c",
	"rust":       "rust",
}

func Initialize(maxWorkers int, queueSize int) error {
	globalQueue = NewQueue(queueSize)
	globalWorkerPool = NewWorkerPool(maxWorkers, globalQueue)
	globalWorkerPool.Start()

	// Initialize Docker manager for synchronous execution
	var err error
	globalDockerMgr, err = NewDockerManager(context.Background())
	if err != nil {
		return fmt.Errorf("failed to initialize Docker manager: %w", err)
	}

	fmt.Printf("Runner initialized with %d workers and queue size %d\n", maxWorkers, queueSize)
	return nil
}

func SubmitTask(callbackUrl, code, lang, tests string) (string, error) {
	if globalQueue == nil {
		return "", fmt.Errorf("runner not initialized")
	}

	taskID := uuid.New().String()

	task := ExecutionTask{
		ID:          taskID,
		CallbackUrl: callbackUrl,
		Code:        code,
		Lang:        lang,
		Tests:       tests,
	}

	err := globalQueue.AddTask(task)
	if err != nil {
		return "", err
	}

	return taskID, nil
}

func Shutdown() {
	if globalWorkerPool != nil {
		globalWorkerPool.Stop()
	}
	if globalDockerMgr != nil {
		globalDockerMgr.Close()
	}
}

// ExecuteCodeSync executes code synchronously and returns the output
func ExecuteCodeSync(code, language string) (string, error) {
	if globalDockerMgr == nil {
		return "", fmt.Errorf("runner not initialized")
	}

	// Map language name
	lang, ok := languageMap[language]
	if !ok {
		return "", fmt.Errorf("unsupported language: %s", language)
	}

	// Execute code with empty tests
	output, err := globalDockerMgr.ExecuteCode(lang, code, "")
	if err != nil {
		return "", err
	}

	return output, nil
}
