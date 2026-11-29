package middleware

import (
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"myS3/internal/buildinfo"
)

func RequestLogger(logger *zap.SugaredLogger) gin.HandlerFunc {
	pod, _ := os.Hostname()
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		logger.Infow("http request",
			"version", buildinfo.Version,
			"pod", pod,
			"method", c.Request.Method,
			"path", path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", c.GetString(RequestIDKey),
			"remote", c.ClientIP(),
		)
	}
}
