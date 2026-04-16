package repository

import (
	"context"

	"go-rest/internal/domain"
)

type AuditRepository interface {
	Record(context.Context, domain.AuditRecord) error
}
