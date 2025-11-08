package router

import (
	"code-runner-server/runner"
	"github.com/gin-gonic/gin"
)

type ExecuteRequest struct {
	Language string `json:"language" binding:"required"`
	Code     string `json:"code" binding:"required"`
}

type ExecuteResponse struct {
	Output string `json:"output"`
	Error  string `json:"error"`
}

func ExecuteCode(c *gin.Context) {
	var req ExecuteRequest

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(400, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Execute code synchronously
	output, err := runner.ExecuteCodeSync(req.Code, req.Language)

	resp := ExecuteResponse{
		Output: output,
	}

	if err != nil {
		resp.Error = err.Error()
	}

	c.JSON(200, resp)
}
