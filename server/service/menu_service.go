package service

import (
	"context"
	"strings"

	"starter/model"
)

func (s SystemService) Profile(ctx context.Context) (model.Profile, error) {
	items, err := s.repo.Menus(ctx)
	if err != nil {
		return model.Profile{}, err
	}
	profile := s.actor
	profile.Menus = model.MenuTree(items, func(m model.Menu) bool { return len(profile.Scopes[m.Permission]) > 0 }, false)
	return profile, nil
}

func (s SystemService) Menus(ctx context.Context) ([]model.Menu, error) {
	items, err := s.repo.Menus(ctx)
	if err != nil {
		return nil, err
	}
	return model.MenuTree(items, func(model.Menu) bool { return true }, true), nil
}

func validateMenu(items []model.Menu, m model.Menu) error {
	if m.Title == "" || (m.ID == 0 && m.ParentID != nil) {
		return model.InvalidMenu
	}
	found, parent := m.ID == 0, m.ParentID == nil
	for _, item := range items {
		if item.ID == m.ID {
			found = true
			if (item.ParentID == nil) != (m.ParentID == nil) {
				return model.InvalidMenu
			}
			continue
		}
		if m.ParentID != nil && item.ID == *m.ParentID && item.ParentID == nil {
			parent = true
		}
		sameParent := item.ParentID == nil && m.ParentID == nil || item.ParentID != nil && m.ParentID != nil && *item.ParentID == *m.ParentID
		if sameParent && strings.EqualFold(item.Title, m.Title) {
			return model.InvalidMenu
		}
	}
	if !found {
		return model.Missing
	}
	if !parent {
		return model.InvalidMenu
	}
	return nil
}

func (s SystemService) SaveMenu(ctx context.Context, m model.Menu) error {
	items, err := s.repo.Menus(ctx)
	if err != nil {
		return err
	}
	m.Title = strings.TrimSpace(m.Title)
	if err := validateMenu(items, m); err != nil {
		return err
	}
	action := "编辑菜单："
	if m.ID == 0 {
		action = "新增目录："
	}
	if err := s.repo.SaveMenu(ctx, &m); err != nil {
		return err
	}
	return s.audit(ctx, model.MenuManage, m.ID, action+m.Title)
}

func (s SystemService) DeleteGroup(ctx context.Context, id uint64, version uint) error {
	groups, err := s.Menus(ctx)
	if err != nil {
		return err
	}
	for _, group := range groups {
		if group.ID != id {
			continue
		}
		if len(group.Children) > 0 {
			return model.MenuInUse
		}
		if err := s.repo.DeleteMenuGroup(ctx, id, version); err != nil {
			return err
		}
		return s.audit(ctx, model.MenuManage, id, "删除目录："+group.Title)
	}
	return model.Missing
}
