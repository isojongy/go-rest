package repository

import (
	"context"
	"fmt"
	"time"

	mongodb "go-rest/internal/database/mongo"
	"go-rest/internal/domain"
)

type MongoAuditRepository struct {
	client *mongodb.Client
}

func NewMongoAuditRepository(client *mongodb.Client) *MongoAuditRepository {
	return &MongoAuditRepository{client: client}
}

func (r *MongoAuditRepository) Record(ctx context.Context, record domain.AuditRecord) error {
	now := time.Now().UTC()
	if record.CreatedAt.IsZero() {
		record.CreatedAt = now
	}
	if record.ExpiresAt.IsZero() {
		record.ExpiresAt = record.CreatedAt.Add(r.client.AuditTTL())
	}

	if _, err := r.client.AuditCollection().InsertOne(ctx, record); err != nil {
		return fmt.Errorf("insert audit record: %w", err)
	}

	return nil
}
