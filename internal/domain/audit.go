package domain

import "time"

type AuditRecord struct {
	RequestID     string         `bson:"request_id" json:"request_id"`
	Method        string         `bson:"method" json:"method"`
	Path          string         `bson:"path" json:"path"`
	Route         string         `bson:"route,omitempty" json:"route,omitempty"`
	Query         string         `bson:"query,omitempty" json:"query,omitempty"`
	Status        int            `bson:"status" json:"status"`
	LatencyMS     int64          `bson:"latency_ms" json:"latency_ms"`
	ClientIP      string         `bson:"client_ip,omitempty" json:"client_ip,omitempty"`
	UserAgent     string         `bson:"user_agent,omitempty" json:"user_agent,omitempty"`
	ResponseBytes int            `bson:"response_bytes" json:"response_bytes"`
	ErrorCode     string         `bson:"error_code,omitempty" json:"error_code,omitempty"`
	ErrorMessage  string         `bson:"error_message,omitempty" json:"error_message,omitempty"`
	ErrorDetails  map[string]any `bson:"error_details,omitempty" json:"error_details,omitempty"`
	CreatedAt     time.Time      `bson:"created_at" json:"created_at"`
	ExpiresAt     time.Time      `bson:"expires_at" json:"expires_at"`
}
