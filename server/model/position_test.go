package model

import (
	"strings"
	"testing"
)

func TestPositionNormalize(t *testing.T) {
	p := Position{Name: " " + strings.Repeat("岗", 64) + " ", Code: " QA_1-2 ", SortOrder: 9999}
	if !p.Normalize() || p.Name != strings.Repeat("岗", 64) || p.Code != "QA_1-2" {
		t.Fatalf("%+v", p)
	}
	for _, bad := range []Position{
		{Name: "岗位", Code: "a b"}, {Name: "岗位", Code: strings.Repeat("a", 65)}, {Name: "开发\n岗", Code: "dev"}, {Name: strings.Repeat("岗", 65), Code: "abc"}, {Name: "岗", Code: "abc", SortOrder: -1}, {Name: "岗", Code: "abc", SortOrder: 10000},
	} {
		if bad.Normalize() {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestPositionScope(t *testing.T) {
	var p Profile
	p.Apply([]Grant{{Permission: Users, Scope: "ALL"}, {Permission: PositionMembers, Scope: "SELF"}, {Permission: AssignPosition, Scope: "SELF"}, {Permission: PositionList, Scope: "ALL"}})
	if len(p.Permissions) != 2 || p.Permissions[0] != Users || p.Permissions[1] != PositionList {
		t.Fatal(p.Scopes)
	}
}
