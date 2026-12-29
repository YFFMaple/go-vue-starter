package service

import (
	"context"
	"time"

	"starter/model"
)

func (s SystemService) audit(ctx context.Context, action string, target uint64, detail string) error {
	return s.repo.AppendAudit(ctx, model.AuditLog{ActorID: s.actor.ID, Username: s.actor.Username, Action: action, TargetID: target, Detail: detail, CreatedAt: time.Now().UTC()})
}

func (s SystemService) AuditLogs(ctx context.Context, q model.Query) (model.AuditPage, error) {
	return s.repo.AuditLogs(ctx, q)
}
