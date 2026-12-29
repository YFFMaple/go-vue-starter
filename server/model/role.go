package model

import (
	"strconv"
	"strings"
)

type Grant struct {
	Permission string `json:"permission"`
	Scope      string `json:"scope"`
}

type Role struct {
	DepartmentIDs []string `json:"departmentIds,omitempty" gorm:"-"`
	ID            uint64   `json:"id,string"`
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	Version       uint     `json:"version"`
	Grants        []Grant  `json:"grants" gorm:"-"`
}

type Permission struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func (r Role) Validate(available []Permission) error {
	if strings.TrimSpace(r.Name) == "" || r.Code == "admin" {
		return Invalid
	}
	allowed := map[string]bool{}
	for _, p := range available {
		allowed[p.Code] = true
	}
	scopes := map[string]string{}
	custom := false
	for _, g := range r.Grants {
		if !allowed[g.Permission] || !g.validScope() {
			return Invalid
		}
		delete(allowed, g.Permission)
		scopes[g.Permission] = g.Scope
		custom = custom || g.Scope == "CUSTOM"
	}
	for _, operation := range scopedPermissions {
		if scope := scopes[operation.Code]; scope != "" && operation.Requires != "" && scope != scopes[operation.Requires] {
			return Invalid
		}
	}
	if custom != (len(r.DepartmentIDs) > 0) {
		return Invalid
	}
	seen := map[uint64]bool{}
	for _, raw := range r.DepartmentIDs {
		id, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || id == 0 || seen[id] {
			return Invalid
		}
		seen[id] = true
	}
	return nil
}
