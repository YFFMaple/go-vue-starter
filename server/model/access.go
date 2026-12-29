package model

import (
	"errors"
)

const (
	Users        = "system:user:list"
	ExportUsers  = "system:user:export"
	CreateUser   = "system:user:create"
	ChangeStatus = "system:user:status"
	Assign       = "system:user:assign-role"
	Roles        = "system:role:list"
	CreateRole   = "system:role:create"
	EditRole     = "system:role:update"
)

var (
	ExportLimit = errors.New("导出最多支持 5000 条，请缩小查询范围")
	Invalid     = errors.New("请检查角色和权限范围")
	Conflict    = errors.New("记录已变更，请刷新后重试")
	Protected   = errors.New("不能停用自己或移除自己的管理员角色")
	Missing     = errors.New("记录不存在")
)
