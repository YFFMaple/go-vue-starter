package service

import (
	"context"
	"slices"
	"strconv"

	"starter/model"
)

func (s SystemService) PreviewPermissions(ctx context.Context, id uint64) (model.PermissionPreview, error) {
	target, rows, err := s.repo.PermissionRows(ctx, id)
	if err != nil {
		return target, err
	}
	target.Permissions = []model.EffectivePermission{}
	if target.Status != 1 {
		return target, nil
	}
	grants := make([]model.Grant, 0, len(rows))
	names := map[string]string{}
	departments := map[string][]string{}
	for _, row := range rows {
		grants = append(grants, row.Grant)
		names[row.Permission] = row.Name
		if row.DepartmentID != nil {
			departments[row.Permission] = append(departments[row.Permission], strconv.FormatUint(*row.DepartmentID, 10))
		}
	}
	var profile model.Profile
	profile.Apply(grants)
	for _, code := range profile.Permissions {
		scopes := profile.Scopes[code]
		ids := []string{}
		if slices.Contains(scopes, "CUSTOM") {
			ids = append(ids, departments[code]...)
		}
		target.Permissions = append(target.Permissions, model.EffectivePermission{Permission: code, Name: names[code], Scopes: scopes, DepartmentIDs: ids})
	}
	return target, nil
}
