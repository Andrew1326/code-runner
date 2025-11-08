package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"playground-server/database"
	"playground-server/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// WebSocket hub interface to avoid circular dependency
type WSHub interface {
	BroadcastToUser(userID string, msgType string, data interface{})
}

var hub WSHub

// SetHub sets the WebSocket hub for broadcasting execution results
func SetHub(h WSHub) {
	hub = h
}

type CodeRunnerAsyncRequest struct {
	CallbackUrl string `json:"callbackUrl"`
	Code        string `json:"code"`
	Lang        string `json:"lang"`
	Tests       string `json:"tests"`
}

type CodeRunnerCallbackPayload struct {
	TaskID string `json:"taskId"`
	Output string `json:"output"`
	Error  string `json:"error"`
	Status string `json:"status"`
}

// ExecuteCodeAsync handles async code execution
func ExecuteCodeAsync(c *gin.Context) {
	var req models.ExecuteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetString("user_id")
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	// Create execution record with "queued" status
	execution := models.Execution{
		ID:        primitive.NewObjectID(),
		UserID:    objectID,
		Language:  req.Language,
		Code:      req.Code,
		Output:    "",
		Error:     "",
		Status:    "queued",
		CreatedAt: time.Now(),
	}

	collection := database.GetCollection(os.Getenv("DATABASE_NAME"), "executions")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = collection.InsertOne(ctx, execution)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create execution"})
		return
	}

	// Submit to code runner asynchronously
	go submitToCodeRunner(execution.ID.Hex(), req.Language, req.Code, userID)

	// Return execution ID immediately
	c.JSON(http.StatusAccepted, gin.H{
		"execution_id": execution.ID.Hex(),
		"status":       "queued",
	})
}

func submitToCodeRunner(executionID, language, code, userID string) {
	codeRunnerURL := os.Getenv("CODE_RUNNER_URL")
	if codeRunnerURL == "" {
		codeRunnerURL = "http://localhost:8000"
	}

	// Map language names
	langMap := map[string]string{
		"javascript": "nodejs",
		"python":     "python",
		"go":         "go",
	}
	lang := langMap[language]
	if lang == "" {
		lang = language
	}

	// Create callback URL
	serverURL := os.Getenv("SERVER_URL")
	if serverURL == "" {
		serverURL = "http://playground-server:8080"
	}
	callbackURL := fmt.Sprintf("%s/api/callback/execution/%s", serverURL, executionID)

	runnerReq := CodeRunnerAsyncRequest{
		CallbackUrl: callbackURL,
		Code:        code,
		Lang:        lang,
		Tests:       "",
	}

	jsonData, err := json.Marshal(runnerReq)
	if err != nil {
		updateExecutionStatus(executionID, userID, "", "Failed to prepare request", "error")
		return
	}

	fmt.Printf("Submitting to code-runner: %s\nPayload: %s\n", codeRunnerURL, string(jsonData))

	resp, err := http.Post(codeRunnerURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Error connecting to code-runner: %v\n", err)
		updateExecutionStatus(executionID, userID, "", "Failed to connect to code runner", "error")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		bodyBytes, _ := io.ReadAll(resp.Body)
		fmt.Printf("Code-runner rejected (status %d): %s\n", resp.StatusCode, string(bodyBytes))
		updateExecutionStatus(executionID, userID, "", fmt.Sprintf("Code runner rejected: %s", string(bodyBytes)), "error")
		return
	}

	fmt.Printf("Code submitted successfully for execution %s\n", executionID)
}

func updateExecutionStatus(executionID, userID, output, errorMsg, status string) {
	collection := database.GetCollection(os.Getenv("DATABASE_NAME"), "executions")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(executionID)
	if err != nil {
		return
	}

	update := map[string]interface{}{
		"output": output,
		"error":  errorMsg,
		"status": status,
	}

	collection.UpdateByID(ctx, objID, map[string]interface{}{"$set": update})

	// Broadcast via WebSocket
	if hub != nil {
		hub.BroadcastToUser(userID, "execution_complete", map[string]interface{}{
			"execution_id": executionID,
			"output":       output,
			"error":        errorMsg,
			"status":       status,
		})
	}
}

// HandleCodeRunnerCallback handles callbacks from the code runner
func HandleCodeRunnerCallback(c *gin.Context) {
	executionID := c.Param("id")

	var payload CodeRunnerCallbackPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get execution to find user ID
	collection := database.GetCollection(os.Getenv("DATABASE_NAME"), "executions")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(executionID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid execution ID"})
		return
	}

	var execution models.Execution
	err = collection.FindOne(ctx, map[string]interface{}{"_id": objID}).Decode(&execution)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Execution not found"})
		return
	}

	// Update execution status
	status := "success"
	if payload.Error != "" {
		status = "error"
	}

	updateExecutionStatus(executionID, execution.UserID.Hex(), payload.Output, payload.Error, status)

	c.JSON(http.StatusOK, gin.H{"message": "Callback received"})
}
