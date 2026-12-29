package service

import (
	"context"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"starter/model"
	"starter/repository"
)

type SystemService struct {
	repo    repository.SystemRepository
	actor   model.Profile
	options optionCache
}

func (s SystemService) Users(ctx context.Context, q model.UserQuery) (model.Page, error) {
	return s.repo.Users(ctx, q, s.actor)
}

func (s SystemService) Create(ctx context.Context, u model.User, password string, ids []uint64) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.Create(ctx, &u, string(hash), ids); err != nil {
		return err
	}
	return s.audit(ctx, model.CreateUser, u.ID, u.Username)
}

func (s SystemService) SetStatus(ctx context.Context, id uint64, status int) error {
	if s.actor.ID == id && status == 0 {
		return model.Protected
	}
	if err := s.repo.SetStatus(ctx, id, status); err != nil {
		return err
	}
	detail := "禁用"
	if status == 1 {
		detail = "启用"
	}
	return s.audit(ctx, model.ChangeStatus, id, detail)
}

func (s SystemService) Assign(ctx context.Context, id uint64, roles []uint64) error {
	if s.actor.ID == id {
		return model.Protected
	}
	if err := s.repo.Assign(ctx, id, roles); err != nil {
		return err
	}
	return s.audit(ctx, model.Assign, id, fmt.Sprintf("分配 %d 个角色", len(roles)))
}

func (s SystemService) ExportUsers(ctx context.Context, q model.UserQuery) ([]model.UserExport, error) {
	const limit = 5000
	rows, err := s.repo.ExportUsers(ctx, q, s.actor, limit+1)
	if err != nil {
		return nil, err
	}
	if len(rows) > limit {
		return nil, model.ExportLimit
	}
	if err = s.audit(ctx, model.ExportUsers, s.actor.ID, fmt.Sprintf("导出 %d 条用户记录", len(rows))); err != nil {
		return nil, err
	}
	return rows, nil
}
