package model

import (
	"errors"
	"time"
)

const (
	UpdateNickname = "system:user:update-nickname"
	ChangePassword = "system:user:change-password"
	ResetPassword  = "system:user:reset-password"
	LoginLogList   = "system:login-log:list"
)

var (
	WrongPassword   = errors.New("原密码错误")
	SamePassword    = errors.New("新密码不能与原密码相同")
	InvalidPassword = errors.New("新密码至少 8 个字符且不超过 72 字节")
	SelfReset       = errors.New("请通过修改密码功能更改自己的密码")
)

type LoginLog struct {
	ID        uint64    `json:"id,string"`
	Username  string    `json:"username"`
	IP        string    `json:"ip"`
	Success   bool      `json:"success"`
	CreatedAt time.Time `json:"createdAt"`
}

type LoginQuery struct {
	Query
	Success *bool `form:"success"`
}
