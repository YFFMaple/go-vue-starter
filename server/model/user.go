package model

import "slices"

type User struct {
	DepartmentID *uint64  `json:"departmentId,string"`
	ID           uint64   `json:"id,string"`
	Username     string   `json:"username"`
	Nickname     string   `json:"nickname"`
	Status       int      `json:"status"`
	RoleIDs      []string `json:"roleIds" gorm:"-"`
}

type Profile struct {
	Menus []Menu `json:"menus" gorm:"-"`
	User
	Permissions []string            `json:"permissions" gorm:"-"`
	Scopes      map[string][]string `json:"-" gorm:"-"`
}

type UserQuery struct {
	Query
	DepartmentID *uint64 `form:"departmentId" binding:"omitempty,gt=0"`
}

type UserExport struct {
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Status   int    `json:"status"`
}

func (p *Profile) Apply(grants []Grant) {
	p.Permissions = []string{}
	p.Scopes = map[string][]string{}
	for _, g := range grants {
		scopes := p.Scopes[g.Permission]
		if !g.validScope() || slices.Contains(scopes, "ALL") || slices.Contains(scopes, g.Scope) {
			continue
		}
		if len(scopes) == 0 {
			p.Permissions = append(p.Permissions, g.Permission)
		}
		if g.Scope == "ALL" {
			scopes = nil
		}
		p.Scopes[g.Permission] = append(scopes, g.Scope)
	}
}
