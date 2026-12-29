package service

import (
	"context"
	"time"

	"starter/model"
)

func (s SystemService) Sessions(ctx context.Context, q model.Query, current string) (model.SessionPage, error) {
	page, err := s.repo.Sessions(ctx, q, time.Now())
	if err != nil {
		return model.SessionPage{}, err
	}
	for i := range page.Records {
		page.Records[i].Current = page.Records[i].ID == current
	}
	return page, nil
}

func (s SystemService) RevokeSession(ctx context.Context, id, current string) error {
	if id == current {
		return model.CurrentSession
	}
	userID, err := s.repo.RevokeSession(ctx, id, time.Now())
	if err != nil {
		return err
	}
	return s.audit(ctx, model.SessionRevoke, userID, "撤销在线会话")
}
