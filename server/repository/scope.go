package repository

import (
	"slices"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"starter/model"
)

// ScopeColumns 由仓储指定表别名和字段，不接收客户端列名。
type ScopeColumns struct {
	Table, Owner, Department string
}

// WithDataScope 在已有条件上追加当前操作的范围并集。未授权或缺少适用字段时不匹配任何行。
func WithDataScope(query *gorm.DB, actor model.Profile, permission string, columns ScopeColumns) *gorm.DB {
	scopes := actor.Scopes[permission]
	if slices.Contains(scopes, "ALL") {
		return query
	}
	owner := clause.Column{Table: columns.Table, Name: columns.Owner}
	department := clause.Column{Table: columns.Table, Name: columns.Department}
	allowed := query.Session(&gorm.Session{NewDB: true}).Where("1=0")
	for _, scope := range scopes {
		switch scope {
		case "SELF":
			if columns.Owner != "" {
				allowed = allowed.Or(clause.Eq{Column: owner, Value: actor.ID})
			}
		case "DEPT", "DEPT_TREE":
			if columns.Department == "" || actor.DepartmentID == nil {
				continue
			}
			if scope == "DEPT" {
				allowed = allowed.Or(clause.Eq{Column: department, Value: *actor.DepartmentID})
			} else {
				allowed = allowed.Or(`? IN (
					WITH RECURSIVE tree AS (
						SELECT id FROM sys_department WHERE id=?
						UNION ALL SELECT d.id FROM sys_department d JOIN tree t ON d.parent_id=t.id
					) SELECT id FROM tree)`, department, *actor.DepartmentID)
			}
		case "CUSTOM":
			if columns.Department != "" {
				allowed = allowed.Or(`? IN (
					SELECT rd.department_id FROM sys_user_role ur
					JOIN sys_role_permission rp ON rp.role_id=ur.role_id
					JOIN sys_role_department rd ON rd.role_id=ur.role_id
					WHERE ur.user_id=? AND rp.permission=? AND rp.scope='CUSTOM')`, department, actor.ID, permission)
			}
		}
	}
	return query.Where(allowed)
}
