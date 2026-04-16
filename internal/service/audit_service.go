package service

import (
	"context"

	"go-rest/internal/domain"
	"go-rest/internal/repository"
)

type AuditService interface {
	Record(context.Context, domain.AuditRecord) error
}

type auditService struct {
	repo repository.AuditRepository
}

func NewAuditService(repo repository.AuditRepository) AuditService {
	return &auditService{repo: repo}
}

func (s *auditService) Record(ctx context.Context, record domain.AuditRecord) error {
	return s.repo.Record(ctx, record)
}
