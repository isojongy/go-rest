package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"go-rest/internal/domain"
)

type auditRecorderStub struct {
	records []domain.AuditRecord
	err     error
}

func (s *auditRecorderStub) Record(_ context.Context, record domain.AuditRecord) error {
	s.records = append(s.records, record)
	return s.err
}

func TestAuditLoggerRecordsSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := &auditRecorderStub{}

	router := gin.New()
	router.Use(RequestID())
	router.Use(AuditLogger(zerolog.Nop(), recorder))
	router.GET("/ok", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.Code)
	}

	if len(recorder.records) != 1 {
		t.Fatalf("records = %d, want 1", len(recorder.records))
	}

	record := recorder.records[0]
	if record.Status != http.StatusOK {
		t.Fatalf("record.Status = %d, want 200", record.Status)
	}

	if record.RequestID == "" {
		t.Fatal("record.RequestID is empty")
	}
}

func TestAuditLoggerRecordsErrorResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := &auditRecorderStub{}

	router := gin.New()
	router.Use(RequestID())
	router.Use(ErrorHandler(zerolog.Nop()))
	router.Use(AuditLogger(zerolog.Nop(), recorder))
	router.GET("/fail", func(c *gin.Context) {
		_ = c.Error(domain.NewBadRequest("bad input", map[string]any{"field": "email"}))
	})

	req := httptest.NewRequest(http.MethodGet, "/fail", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.Code)
	}

	if len(recorder.records) != 1 {
		t.Fatalf("records = %d, want 1", len(recorder.records))
	}

	if recorder.records[0].ErrorCode != "BAD_REQUEST" {
		t.Fatalf("record.ErrorCode = %q, want BAD_REQUEST", recorder.records[0].ErrorCode)
	}
}

func TestAuditLoggerSwallowsRecorderFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := &auditRecorderStub{err: errors.New("mongo unavailable")}

	router := gin.New()
	router.Use(RequestID())
	router.Use(AuditLogger(zerolog.Nop(), recorder))
	router.GET("/ok", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	resp := httptest.NewRecorder()

	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.Code)
	}
}
