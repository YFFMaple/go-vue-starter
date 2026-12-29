package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"starter/model"
)

func (s SystemRepository) Departments(ctx context.Context, lock bool) ([]model.Department, error) {
	var rows []model.Department
	q := s.DB.WithContext(ctx).Table("sys_department")
	if lock {
		// 结构变更按主键顺序锁定并读取最新父子关系，避免两个并发移动形成环
		q = q.Clauses(clause.Locking{Strength: "UPDATE"}).Order("id")
	} else {
		q = q.Order("sort_order,id")
	}
	err := q.Find(&rows).Error
	return rows, err
}

func (s SystemRepository) SaveDepartment(ctx context.Context, d *model.Department) error {
	q := s.DB.WithContext(ctx).Table("sys_department")
	var result *gorm.DB
	if d.ID == 0 {
		d.Version = 1
		result = q.Create(d)
	} else {
		result = q.Where("id=? AND version=?", d.ID, d.Version).Updates(map[string]any{"parent_id": d.ParentID, "name": d.Name, "sort_order": d.SortOrder, "version": gorm.Expr("version+1")})
	}
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return model.DepartmentDuplicate
	}
	return versionResult(result)
}

func (s SystemRepository) DeleteDepartment(ctx context.Context, id uint64, version uint) error {
	result := s.DB.WithContext(ctx).Exec("DELETE FROM sys_department WHERE id=? AND version=?", id, version)
	if errors.Is(result.Error, gorm.ErrForeignKeyViolated) {
		return model.DepartmentInUse
	}
	return versionResult(result)
}

func (s SystemRepository) AssignDepartment(ctx context.Context, userID uint64, departmentID *uint64) error {
	db := s.DB.WithContext(ctx)
	if err := lockUser(db, userID); err != nil {
		return err
	}
	err := db.Table("sys_user").Where("id=?", userID).Update("department_id", departmentID).Error
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return model.InvalidDepartment
	}
	return err
}
