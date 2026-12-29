package model

const PreviewPermissions = "system:user:permissions"

type PermissionPreview struct {
	ID          uint64                `json:"id,string"`
	Username    string                `json:"username"`
	Status      int                   `json:"status"`
	Permissions []EffectivePermission `json:"permissions" gorm:"-"`
}

type EffectivePermission struct {
	Permission    string   `json:"permission"`
	Name          string   `json:"name"`
	Scopes        []string `json:"scopes"`
	DepartmentIDs []string `json:"departmentIds"`
}

type PermissionRow struct {
	Grant
	Name         string
	DepartmentID *uint64
}
