package repository

import (
	"context"

	"starter/common/collection"
	"starter/common/query"
	"starter/model"
)

type roleGrant struct {
	RoleID uint64
	model.Grant
}

type roleDepartment struct {
	RoleID       uint64
	DepartmentID string
}

func (s SystemRepository) Roles(ctx context.Context) ([]model.Role, error) {
	roles := []model.Role{}
	db := s.DB.WithContext(ctx)
	if err := db.Table("sys_role").Order("id").Find(&roles).Error; err != nil {
		return nil, err
	}
	if len(roles) == 0 {
		return roles, nil
	}
	byID := collection.IndexBy(roles, func(r model.Role) uint64 { return r.ID })
	for i := range roles {
		roles[i].Grants = []model.Grant{}
	}
	var rows []roleGrant
	if err := db.Table("sys_role_permission").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		if r, ok := byID[row.RoleID]; ok {
			r.Grants = append(r.Grants, row.Grant)
		}
	}
	var links []roleDepartment
	if err := db.Table("sys_role_department").Order("role_id,department_id").Find(&links).Error; err != nil {
		return nil, err
	}
	for _, link := range links {
		if r, ok := byID[link.RoleID]; ok {
			r.DepartmentIDs = append(r.DepartmentIDs, link.DepartmentID)
		}
	}
	return roles, nil
}

func (s SystemRepository) Permissions(ctx context.Context) ([]model.Permission, error) {
	var p []model.Permission
	err := s.DB.WithContext(ctx).Table("sys_permission").Where("assignable=1").Find(&p).Error
	return p, err
}

func (s SystemRepository) SaveRole(ctx context.Context, r *model.Role) error {
	tx := s.DB.WithContext(ctx)
	if r.ID == 0 {
		r.Version = 1
		if err := tx.Table("sys_role").Create(r).Error; err != nil {
			return err
		}
	} else {
		res := tx.Exec("UPDATE sys_role SET name=?, version=version+1 WHERE id=? AND version=? AND code<>'admin'", r.Name, r.ID, r.Version)
		if err := versionResult(res); err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM sys_role_department WHERE role_id=?", r.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM sys_role_permission WHERE role_id=?", r.ID).Error; err != nil {
			return err
		}
	}
	if len(r.DepartmentIDs) > 0 {
		links := make([]roleDepartment, len(r.DepartmentIDs))
		for i, id := range r.DepartmentIDs {
			links[i] = roleDepartment{r.ID, id}
		}
		if err := tx.Table("sys_role_department").CreateInBatches(&links, query.BatchSize).Error; err != nil {
			return err
		}
	}
	if len(r.Grants) == 0 {
		return nil
	}
	grants := make([]roleGrant, len(r.Grants))
	for i, g := range r.Grants {
		grants[i] = roleGrant{r.ID, g}
	}
	return tx.Table("sys_role_permission").CreateInBatches(&grants, query.BatchSize).Error
}
