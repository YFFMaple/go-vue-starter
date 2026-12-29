package model

import "errors"

const (
	DepartmentList   = "system:department:list"
	DepartmentManage = "system:department:manage"
	AssignDepartment = "system:user:department"
)

var (
	InvalidDepartment   = errors.New("请检查部门名称和上级部门，不能移到自身或下级部门")
	DepartmentInUse     = errors.New("请先移走下级部门和所属用户，并解除角色的部门授权")
	DepartmentDuplicate = errors.New("同一上级下已有同名部门")
)

type Department struct {
	ID        uint64        `json:"id,string"`
	ParentID  *uint64       `json:"parentId,string"`
	Name      string        `json:"name"`
	SortOrder int           `json:"sortOrder"`
	Version   uint          `json:"version"`
	Children  []*Department `json:"children,omitempty" gorm:"-"`
}

func DepartmentTree(items []Department) []*Department {
	nodes := make(map[uint64]*Department, len(items))
	for _, d := range items {
		nodes[d.ID] = &d
	}
	roots := []*Department{}
	for _, d := range items {
		if d.ParentID == nil {
			roots = append(roots, nodes[d.ID])
			continue
		}
		parent := nodes[*d.ParentID]
		parent.Children = append(parent.Children, nodes[d.ID])
	}
	return roots
}

func (d Department) ValidateParent(items []Department) error {
	parents := make(map[uint64]*uint64, len(items))
	for _, item := range items {
		parents[item.ID] = item.ParentID
	}
	if d.ID != 0 {
		if _, ok := parents[d.ID]; !ok {
			return Missing
		}
	}
	for id := d.ParentID; id != nil; {
		next, ok := parents[*id]
		if !ok || *id == d.ID {
			return InvalidDepartment
		}
		id = next
	}
	return nil
}
