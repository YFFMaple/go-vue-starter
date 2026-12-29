package model

import (
	"slices"
	"testing"
)

func TestMergeGrantsByOperation(t *testing.T) {
	var p Profile
	p.Apply([]Grant{{Roles, "ALL"}, {Users, "SELF"}, {Assign, "SELF"}})
	if !slices.Equal(p.Scopes[Users], []string{"SELF"}) || !slices.Equal(p.Scopes[Roles], []string{"ALL"}) || len(p.Scopes[Assign]) != 0 {
		t.Fatal(p.Scopes)
	}
	p.Apply([]Grant{{Users, "ALL"}, {Users, "SELF"}})
	if !slices.Equal(p.Scopes[Users], []string{"ALL"}) || len(p.Permissions) != 1 {
		t.Fatal(p.Scopes)
	}
}

func TestRoleRejectsInvalidGrants(t *testing.T) {
	available := []Permission{{Code: Users}, {Code: Roles}}
	for _, grants := range [][]Grant{{{Assign, "ALL"}}, {{Roles, "SELF"}}, {{Users, "ALL"}, {Users, "SELF"}}} {
		r := Role{Name: "审阅员", Grants: grants}
		if r.Validate(available) == nil {
			t.Errorf("accepted %v", grants)
		}
	}
}

func TestExportScope(t *testing.T) {
	available := []Permission{{Code: Users}, {Code: ExportUsers}}
	role := Role{Name: "导出人员", Grants: []Grant{{ExportUsers, "SELF"}}}
	if role.Validate(available) == nil {
		t.Fatal("export without list")
	}
	role.Grants = append(role.Grants, Grant{Users, "SELF"})
	if err := role.Validate(available); err != nil {
		t.Fatal(err)
	}
	var p Profile
	p.Apply(append(role.Grants, Grant{Users, "ALL"}))
	if !slices.Equal(p.Scopes[ExportUsers], []string{"SELF"}) {
		t.Fatal(p.Scopes)
	}
	role.Grants[0].Scope = "ALL"
	if role.Validate(available) == nil {
		t.Fatal("export exceeds list")
	}
}

func TestCustomScopeValidation(t *testing.T) {
	available := []Permission{{Code: Users}, {Code: ExportUsers}, {Code: Roles}}
	for _, tc := range []struct {
		grant Grant
		ids   []string
		valid bool
	}{
		{Grant{Users, "CUSTOM"}, []string{"18446744073709551615"}, true},
		{Grant{Users, "CUSTOM"}, nil, false},
		{Grant{Users, "CUSTOM"}, []string{"1", "01"}, false},
		{Grant{Users, "DEPT_TREE"}, []string{"1"}, false},
		{Grant{Roles, "DEPT"}, nil, false},
	} {
		r := Role{Name: "范围", Grants: []Grant{tc.grant}, DepartmentIDs: tc.ids}
		if (r.Validate(available) == nil) != tc.valid {
			t.Errorf("invalid validation result for %+v", tc)
		}
	}
}
