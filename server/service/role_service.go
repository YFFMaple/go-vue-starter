package service

import (
	"context"

	"starter/model"
)

func (s SystemService) SaveRole(ctx context.Context, r model.Role) error {
	available, err := s.repo.Permissions(ctx)
	if err != nil {
		return err
	}
	if err = r.Validate(available); err != nil {
		return err
	}
	action := model.EditRole
	if r.ID == 0 {
		action = model.CreateRole
	}
	if err := s.repo.SaveRole(ctx, &r); err != nil {
		return err
	}
	return s.audit(ctx, action, r.ID, r.Name)
}

func (s SystemService) Roles(ctx context.Context) ([]model.Role, error) { return s.repo.Roles(ctx) }

func (s SystemService) Permissions(ctx context.Context) ([]model.Permission, error) {
	return s.repo.Permissions(ctx)
}
