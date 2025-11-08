package runner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type WebhookPayload struct {
	TaskID string `json:"taskId"`
	Output string `json:"output"`
	Error  string `json:"error"`
	Status string `json:"status"`
}

type WebhookService struct {
	client  *http.Client
	retries int
}

func NewWebhookService() *WebhookService {
	return &WebhookService{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
		retries: 3,
	}
}

func (ws *WebhookService) SendResult(result ExecutionResult) error {
	// This function will be called with the callback URL
	// For now, we'll store it temporarily and send it in the integration phase
	log.Printf("Webhook result ready for task %s: success=%v\n", result.TaskID, result.Success)
	return nil
}

func (ws *WebhookService) SendWebhook(callbackUrl string, result ExecutionResult) error {
	status := "success"
	if !result.Success || result.Error != "" {
		status = "error"
	}

	payload := WebhookPayload{
		TaskID: result.TaskID,
		Output: result.Output,
		Error:  result.Error,
		Status: status,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	log.Printf("Sending webhook for task %s: output length=%d, error=%s, status=%s",
		result.TaskID, len(result.Output), result.Error, status)

	var lastErr error
	for i := 0; i < ws.retries; i++ {
		if i > 0 {
			time.Sleep(time.Duration(i) * time.Second)
			log.Printf("Retrying webhook (attempt %d/%d) for task %s\n", i+1, ws.retries, result.TaskID)
		}

		req, err := http.NewRequest("POST", callbackUrl, bytes.NewBuffer(jsonData))
		if err != nil {
			lastErr = fmt.Errorf("failed to create request: %w", err)
			continue
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := ws.client.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("failed to send request: %w", err)
			continue
		}

		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			log.Printf("Successfully sent webhook for task %s to %s\n", result.TaskID, callbackUrl)
			return nil
		}

		lastErr = fmt.Errorf("received non-2xx status code: %d", resp.StatusCode)
	}

	return fmt.Errorf("failed after %d retries: %w", ws.retries, lastErr)
}
