package router

import (
	"code-runner-server/runner"
	"github.com/gin-gonic/gin"
	"fmt"
)

type SubmitCodeRequest struct {
	CallbackUrl string `json:"callbackUrl" binding:"required"`
	Code        string `json:"code" binding:"required"`
	Lang        string `json:"lang" binding:"required"`
	Tests       string `json:"tests"` // Optional - can be empty
}

func SubmitCode(c *gin.Context) {
	var req SubmitCodeRequest

	err := c.ShouldBindJSON(&req)

	// check if validation fails
	if err != nil {
		c.JSON(400, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	fmt.Printf("Received code execution request: lang=%s, callbackUrl=%s\n", req.Lang, req.CallbackUrl)

	// Submit task to runner
	taskID, err := runner.SubmitTask(req.CallbackUrl, req.Code, req.Lang, req.Tests)
	if err != nil {
		c.JSON(503, gin.H{
			"error": "Failed to queue task",
			"details": err.Error(),
		})
		return
	}

	c.JSON(202, gin.H{
		"message": "Code execution request accepted",
		"status":  "queued",
		"taskId":  taskID,
	})
}
