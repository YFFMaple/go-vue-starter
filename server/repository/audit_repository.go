package repository

import (
	"context"

	"starter/common/query"
	"starter/model"
)

func (s SystemRepository) AppendAudit(ctx context.Context, entry model.AuditLog) error {
	return s.DB.WithContext(ctx).Table("sys_audit_log").Create(&entry).Error
}

func (s SystemRepository) AuditLogs(ctx context.Context, q model.Query) (model.AuditPage, error) {
	db := s.DB.WithContext(ctx).Table("sys_audit_log")
	if q.Keyword != "" {
		db = db.Where("username = ?", q.Keyword)
	}
	return query.Paginate[model.AuditLog](db, q, "*", "id DESC")
}
