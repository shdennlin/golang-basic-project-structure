package middleware

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/redemption-framework/backend/internal/service/logger"
)

// AddContext add context with requestID
func AddContext(c *gin.Context) {
	ctx := context.WithValue(context.Background(), logger.ReqIdKey, uuid.NewString())
	c.Set("ctx", ctx)
	c.Next()
}
