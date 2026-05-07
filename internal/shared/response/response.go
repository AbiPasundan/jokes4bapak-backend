package response

import (
	"github.com/gin-gonic/gin"
)

// ErrorResponse matches the old dto.ErrorResponse structure
type ErrorResponse struct {
	Error string `json:"error"`
}

// Success is used to send successful responses.
// It matches the old SendSuccess behavior.
func Success(c *gin.Context, code int, data interface{}) {
	c.JSON(code, data)
}

// Error is used to send error responses.
// It matches the old SendError behavior.
func Error(c *gin.Context, code int, msg string) {
	c.JSON(code, ErrorResponse{Error: msg})
}
