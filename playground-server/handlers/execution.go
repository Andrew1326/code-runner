package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"time"

	"playground-server/database"
	"playground-server/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CodeRunnerRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

type CodeRunnerResponse struct {
	Output string `json:"output"`
	Error  string `json:"error"`
}

func ExecuteCode(c *gin.Context) {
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

	// Call code runner
	codeRunnerURL := os.Getenv("CODE_RUNNER_URL")
	if codeRunnerURL == "" {
		codeRunnerURL = "http://localhost:8000"
	}

	runnerReq := CodeRunnerRequest{
		Language: req.Language,
		Code:     req.Code,
	}

	jsonData, err := json.Marshal(runnerReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to prepare request"})
		return
	}

	resp, err := http.Post(codeRunnerURL+"/execute", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to connect to code runner"})
		return
	}
	defer resp.Body.Close()

	var runnerResp CodeRunnerResponse
	if err := json.NewDecoder(resp.Body).Decode(&runnerResp); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode response"})
		return
	}

	// Determine status
	status := "success"
	if runnerResp.Error != "" {
		status = "error"
	}

	// Save execution to database
	execution := models.Execution{
		ID:        primitive.NewObjectID(),
		UserID:    objectID,
		Language:  req.Language,
		Code:      req.Code,
		Output:    runnerResp.Output,
		Error:     runnerResp.Error,
		Status:    status,
		CreatedAt: time.Now(),
	}

	collection := database.GetCollection(os.Getenv("DATABASE_NAME"), "executions")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = collection.InsertOne(ctx, execution)
	if err != nil {
		// Log error but don't fail the request
		println("Failed to save execution:", err.Error())
	}

	c.JSON(http.StatusOK, models.ExecuteResponse{
		Output: runnerResp.Output,
		Error:  runnerResp.Error,
		Status: status,
	})
}

func GetExecutionHistory(c *gin.Context) {
	userID := c.GetString("user_id")
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	collection := database.GetCollection(os.Getenv("DATABASE_NAME"), "executions")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Get query parameters for pagination
	page := 1
	limit := 20
	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}
	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	skip := (page - 1) * limit

	findOptions := options.Find()
	findOptions.SetSort(bson.D{{Key: "created_at", Value: -1}})
	findOptions.SetLimit(int64(limit))
	findOptions.SetSkip(int64(skip))

	cursor, err := collection.Find(ctx, bson.M{"user_id": objectID}, findOptions)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch executions"})
		return
	}
	defer cursor.Close(ctx)

	var executions []models.Execution
	if err := cursor.All(ctx, &executions); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode executions"})
		return
	}

	// Get total count
	total, err := collection.CountDocuments(ctx, bson.M{"user_id": objectID})
	if err != nil {
		total = 0
	}

	c.JSON(http.StatusOK, gin.H{
		"executions": executions,
		"page":       page,
		"limit":      limit,
		"total":      total,
	})
}
