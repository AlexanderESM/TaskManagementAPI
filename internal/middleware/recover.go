package middleware

import (
	apperrors "taskmanagementapi/pkg/errors"
	"taskmanagementapi/pkg/response"

	"github.com/gin-gonic/gin"
)

func Recover() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				response.Error(c, apperrors.New(500, "PANIC_RECOVERED", "Internal server error", rec))
				c.Abort()
			}
		}()
		c.Next()
	}
}
