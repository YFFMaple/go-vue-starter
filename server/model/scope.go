package model

import "slices"

type ScopedPermission struct {
	Code     string
	Scopes   []string
	Requires string // 同一角色必须具备此操作且范围一致。
}

var scopedPermissions = []ScopedPermission{
	{Code: Users, Scopes: []string{"SELF", "DEPT", "DEPT_TREE", "CUSTOM"}},
	{Code: ExportUsers, Scopes: []string{"SELF", "DEPT", "DEPT_TREE", "CUSTOM"}, Requires: Users},
}

func ScopedPermissions() []ScopedPermission {
	out := slices.Clone(scopedPermissions)
	for i := range out {
		out[i].Scopes = slices.Clone(out[i].Scopes)
	}
	return out
}

func (g Grant) validScope() bool {
	if g.Scope == "ALL" {
		return true
	}
	for _, op := range scopedPermissions {
		if op.Code == g.Permission {
			return slices.Contains(op.Scopes, g.Scope)
		}
	}
	return false
}
