package model

import "testing"

func TestDepartmentTreePreservesSiblingOrder(t *testing.T) {
	root := uint64(1)
	tree := DepartmentTree([]Department{
		{ID: 4, ParentID: &root}, {ID: 2}, {ID: root}, {ID: 3, ParentID: &root},
	})
	if len(tree) != 2 || tree[0].ID != 2 || tree[1].ID != root {
		t.Fatalf("unexpected roots: %+v", tree)
	}
	children := tree[1].Children
	if len(children) != 2 || children[0].ID != 4 || children[1].ID != 3 {
		t.Fatalf("unexpected children: %+v", children)
	}
}

func TestDepartmentMove(t *testing.T) {
	root, child, team, other, missing := uint64(1), uint64(2), uint64(3), uint64(4), uint64(5)
	items := []Department{{ID: root}, {ID: child, ParentID: &root}, {ID: team, ParentID: &child}, {ID: other}}
	for _, tc := range []struct {
		id     uint64
		parent *uint64
		want   error
	}{
		{root, &root, InvalidDepartment}, {root, &team, InvalidDepartment},
		{child, &missing, InvalidDepartment}, {missing, nil, Missing},
		{child, &other, nil}, {team, nil, nil},
	} {
		d := Department{ID: tc.id, ParentID: tc.parent}
		if err := d.ValidateParent(items); err != tc.want {
			t.Errorf("move department %d: got %v, want %v", d.ID, err, tc.want)
		}
	}
}
