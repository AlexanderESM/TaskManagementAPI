package middleware

import (
	"strings"

	apperrors "taskmanagementapi/pkg/errors"
	"taskmanagementapi/pkg/response"

	"github.com/gin-gonic/gin"
)

type accessTokenParser interface {
	ParseAccessToken(token string) (string, error)
}

func Auth(tokens accessTokenParser) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			response.Error(c, apperrors.ErrUnauthorized)
			c.Abort()
			return
		}

		userID, err := tokens.ParseAccessToken(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			response.Error(c, err)
			c.Abort()
			return
		}

		c.Set(userIDKey, userID)
		c.Next()
	}
}
