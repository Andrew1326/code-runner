package runner

import (
	"context"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
)

type DockerManager struct {
	client     *client.Client
	ctx        context.Context
	containers map[string]string // map[language]containerID
	mu         sync.Mutex
}

func NewDockerManager(ctx context.Context) (*DockerManager, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create Docker client: %w", err)
	}

	return &DockerManager{
		client:     cli,
		ctx:        ctx,
		containers: make(map[string]string),
	}, nil
}

func (dm *DockerManager) ExecuteCode(lang, code, tests string) (string, error) {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	settings, exists := Containers[lang]
	if !exists {
		return "", fmt.Errorf("unsupported language: %s", lang)
	}

	// Check if container exists, if not create it
	containerID, err := dm.getOrCreateContainer(lang, settings)
	if err != nil {
		return "", fmt.Errorf("failed to get/create container: %w", err)
	}

	// Execute code in container
	output, err := dm.runCodeInContainer(containerID, lang, code, tests)
	if err != nil {
		// If execution fails, try to recreate container
		log.Printf("Execution failed, recreating container for %s\n", lang)
		dm.removeContainer(containerID)
		delete(dm.containers, lang)
		return "", err
	}

	return output, nil
}

func (dm *DockerManager) getOrCreateContainer(lang string, settings Settings) (string, error) {
	// Check if we already have a container for this language
	if containerID, exists := dm.containers[lang]; exists {
		// Verify container still exists and is running
		_, err := dm.client.ContainerInspect(dm.ctx, containerID)
		if err == nil {
			return containerID, nil
		}
		// Container doesn't exist anymore, remove from map
		delete(dm.containers, lang)
	}

	// Create new container
	containerID, err := dm.createContainer(lang, settings)
	if err != nil {
		return "", err
	}

	dm.containers[lang] = containerID
	return containerID, nil
}

func (dm *DockerManager) createContainer(lang string, settings Settings) (string, error) {
	// Pull image if not exists
	err := dm.pullImage(settings.Image)
	if err != nil {
		return "", fmt.Errorf("failed to pull image: %w", err)
	}

	containerName := fmt.Sprintf("%s-runner", lang)

	// Remove any existing container with same name
	dm.removeContainerByName(containerName)

	// Create container that stays alive
	resp, err := dm.client.ContainerCreate(dm.ctx, &container.Config{
		Image: settings.Image,
		Cmd:   []string{"sh", "-c", "tail -f /dev/null"}, // Keep container alive
		Tty:   false,
	}, nil, nil, nil, containerName)

	if err != nil {
		return "", fmt.Errorf("failed to create container: %w", err)
	}

	// Start container
	if err := dm.client.ContainerStart(dm.ctx, resp.ID, container.StartOptions{}); err != nil {
		return "", fmt.Errorf("failed to start container: %w", err)
	}

	log.Printf("Created and started container %s for language %s\n", resp.ID[:12], lang)

	return resp.ID, nil
}

func (dm *DockerManager) runCodeInContainer(containerID, lang, code, tests string) (string, error) {
	// Combine code and tests based on language
	fullCode := dm.buildExecutableCode(lang, code, tests)

	// Create exec configuration
	execConfig := container.ExecOptions{
		AttachStdout: true,
		AttachStderr: true,
		Cmd:          dm.getExecCommand(lang, fullCode),
	}

	// Create exec instance
	execID, err := dm.client.ContainerExecCreate(dm.ctx, containerID, execConfig)
	if err != nil {
		return "", fmt.Errorf("failed to create exec: %w", err)
	}

	// Attach to exec
	resp, err := dm.client.ContainerExecAttach(dm.ctx, execID.ID, container.ExecStartOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to attach to exec: %w", err)
	}
	defer resp.Close()

	// Read output
	var output strings.Builder
	_, err = stdcopy.StdCopy(&output, &output, resp.Reader)
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("failed to read output: %w", err)
	}

	return output.String(), nil
}

func (dm *DockerManager) buildExecutableCode(lang, code, tests string) string {
	switch lang {
	case "nodejs":
		// Combine code and tests for Node.js
		return fmt.Sprintf("%s\n\n%s", code, tests)
	default:
		return fmt.Sprintf("%s\n\n%s", code, tests)
	}
}

func (dm *DockerManager) getExecCommand(lang, code string) []string {
	switch lang {
	case "nodejs":
		return []string{"node", "-e", code}

	case "python":
		return []string{"python", "-c", code}

	case "go":
		// Go requires a file with package main
		script := fmt.Sprintf("cat > /tmp/main.go << 'EOF'\n%s\nEOF\ncd /tmp && go run main.go", code)
		return []string{"sh", "-c", script}

	case "java":
		// Extract class name and compile/run
		script := fmt.Sprintf("cat > /tmp/Main.java << 'EOF'\n%s\nEOF\ncd /tmp && javac Main.java && java Main", code)
		return []string{"sh", "-c", script}

	case "cpp":
		script := fmt.Sprintf("cat > /tmp/main.cpp << 'EOF'\n%s\nEOF\ncd /tmp && g++ main.cpp -o main && ./main", code)
		return []string{"sh", "-c", script}

	case "c":
		script := fmt.Sprintf("cat > /tmp/main.c << 'EOF'\n%s\nEOF\ncd /tmp && gcc main.c -o main && ./main", code)
		return []string{"sh", "-c", script}

	case "rust":
		script := fmt.Sprintf("cat > /tmp/main.rs << 'EOF'\n%s\nEOF\ncd /tmp && rustc main.rs && ./main", code)
		return []string{"sh", "-c", script}

	default:
		return []string{"sh", "-c", code}
	}
}

func (dm *DockerManager) pullImage(imageName string) error {
	reader, err := dm.client.ImagePull(dm.ctx, imageName, image.PullOptions{})
	if err != nil {
		return err
	}
	defer reader.Close()

	// Read the output to ensure pull completes
	io.Copy(io.Discard, reader)
	return nil
}

func (dm *DockerManager) removeContainerByName(name string) {
	containerList, err := dm.client.ContainerList(dm.ctx, container.ListOptions{All: true})
	if err != nil {
		return
	}

	for _, c := range containerList {
		for _, n := range c.Names {
			if strings.Contains(n, name) {
				dm.client.ContainerRemove(dm.ctx, c.ID, container.RemoveOptions{Force: true})
				return
			}
		}
	}
}

func (dm *DockerManager) removeContainer(containerID string) {
	err := dm.client.ContainerRemove(dm.ctx, containerID, container.RemoveOptions{Force: true})
	if err != nil {
		log.Printf("Failed to remove container %s: %v\n", containerID, err)
	}
}

func (dm *DockerManager) Close() {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	// Clean up all containers
	for lang, containerID := range dm.containers {
		log.Printf("Cleaning up container for %s\n", lang)
		dm.removeContainer(containerID)
	}

	if dm.client != nil {
		dm.client.Close()
	}
}
