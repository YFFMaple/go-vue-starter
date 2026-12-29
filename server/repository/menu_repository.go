package repository

import (
	"context"

	"gorm.io/gorm"

	"starter/model"
)

func (s SystemRepository) Menus(ctx context.Context) ([]model.Menu, error) {
	var items []model.Menu
	err := s.DB.WithContext(ctx).Table("sys_menu").Order("sort_order,id").Find(&items).Error
	return items, err
}

func (s SystemRepository) SaveMenu(ctx context.Context, m *model.Menu) error {
	db := s.DB.WithContext(ctx).Table("sys_menu")
	if m.ID == 0 {
		m.Version = 1
		return db.Select("Title", "SortOrder", "Version").Create(m).Error
	}
	result := db.Where("id=? AND version=?", m.ID, m.Version).Updates(map[string]any{"title": m.Title, "sort_order": m.SortOrder, "parent_id": m.ParentID, "version": gorm.Expr("version+1")})
	return versionResult(result)
}

func (s SystemRepository) DeleteMenuGroup(ctx context.Context, id uint64, version uint) error {
	result := s.DB.WithContext(ctx).Exec("DELETE FROM sys_menu WHERE id=? AND version=? AND parent_id IS NULL", id, version)
	return versionResult(result)
}
