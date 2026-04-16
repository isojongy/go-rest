package middleware

import (
	"context"
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"go-rest/internal/domain"
)

type AuditRecorder interface {
	Record(context.Context, domain.AuditRecord) error
}

func AuditLogger(logger zerolog.Logger, recorder AuditRecorder) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		if recorder == nil {
			return
		}

		record := domain.AuditRecord{
			RequestID:     requestIDFromContext(c),
			Method:        c.Request.Method,
			Path:          c.Request.URL.Path,
			Route:         c.FullPath(),
			Query:         c.Request.URL.RawQuery,
			Status:        c.Writer.Status(),
			LatencyMS:     time.Since(start).Milliseconds(),
			ClientIP:      c.ClientIP(),
			UserAgent:     c.Request.UserAgent(),
			ResponseBytes: c.Writer.Size(),
		}

		if len(c.Errors) > 0 {
			var appErr *domain.AppError
			if errors.As(c.Errors.Last().Err, &appErr) {
				record.ErrorCode = appErr.Code
				record.ErrorMessage = appErr.Message
				record.ErrorDetails = appErr.Details
			} else {
				record.ErrorCode = "INTERNAL_ERROR"
				record.ErrorMessage = c.Errors.Last().Err.Error()
			}
		}

		if err := recorder.Record(c.Request.Context(), record); err != nil {
			logger.Error().
				Err(err).
				Str("request_id", record.RequestID).
				Msg("persist audit record")
		}
	}
}

func requestIDFromContext(c *gin.Context) string {
	requestID, ok := c.Get("request_id")
	if !ok {
		return ""
	}

	value, _ := requestID.(string)
	return value
}
