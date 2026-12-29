package service

import (
	"context"
	"fmt"
	"strings"

	"starter/model"
)

func (s SystemService) Departments(ctx context.Context) ([]*model.Department, error) {
	rows, err := s.repo.Departments(ctx, false)
	if err != nil {
		return nil, err
	}
	return model.DepartmentTree(rows), nil
}

func (s SystemService) SaveDepartment(ctx context.Context, d model.Department) (model.Department, error) {
	d.Name = strings.TrimSpace(d.Name)
	if d.Name == "" {
		return d, model.InvalidDepartment
	}
	rows, err := s.repo.Departments(ctx, true)
	if err != nil {
		return d, err
	}
	if err = d.ValidateParent(rows); err != nil {
		return d, err
	}
	action := "新增部门："
	editing := d.ID != 0
	if editing {
		action = "更新部门："
	}
	if err = s.repo.SaveDepartment(ctx, &d); err != nil {
		return d, err
	}
	if editing {
		d.Version++
	}
	return d, s.audit(ctx, model.DepartmentManage, d.ID, action+d.Name)
}

func (s SystemService) DeleteDepartment(ctx context.Context, id uint64, version uint) error {
	rows, err := s.repo.Departments(ctx, true)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row.ID != id {
			continue
		}
		if err = s.repo.DeleteDepartment(ctx, id, version); err != nil {
			return err
		}
		return s.audit(ctx, model.DepartmentManage, id, "删除部门："+row.Name)
	}
	return model.Missing
}

func (s SystemService) AssignDepartment(ctx context.Context, userID uint64, departmentID *uint64) error {
	if err := s.repo.AssignDepartment(ctx, userID, departmentID); err != nil {
		return err
	}
	detail := "移出部门"
	if departmentID != nil {
		detail = fmt.Sprintf("调入部门 #%d", *departmentID)
	}
	return s.audit(ctx, model.AssignDepartment, userID, detail)
}
