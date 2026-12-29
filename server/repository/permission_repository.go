package repository

import (
	"context"

	"starter/model"
)

func (s SystemRepository) PermissionRows(ctx context.Context, id uint64) (model.PermissionPreview, []model.PermissionRow, error) {
	db := s.DB.WithContext(ctx)
	var target model.PermissionPreview
	if err := db.Table("sys_user").Select("id, username, status").Where("id=?", id).Take(&target).Error; err != nil {
		return target, nil, err
	}
	var rows []model.PermissionRow
	err := db.Table("sys_user_role ur").
		Distinct("rp.permission, rp.scope, p.name, rd.department_id").
		Joins("JOIN sys_role_permission rp ON rp.role_id=ur.role_id").
		Joins("JOIN sys_permission p ON p.code=rp.permission").
		Joins("LEFT JOIN sys_role_department rd ON rd.role_id=ur.role_id AND rp.scope='CUSTOM'").
		Where("ur.user_id=?", id).Order("rp.permission, rp.scope, rd.department_id").Scan(&rows).Error
	return target, rows, err
}
