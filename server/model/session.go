package model

import (
	"errors"
	"time"
)

const (
	SessionList   = "system:session:list"
	SessionRevoke = "system:session:revoke"
)

var ErrDenied = errors.New("authentication denied")
var CurrentSession = errors.New("不能撤销当前会话")

type OnlineSession struct {
	ID        string    `json:"id"`
	UserID    uint64    `json:"userId,string"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	ExpiresAt time.Time `json:"expiresAt"`
	Current   bool      `json:"current" gorm:"-"`
}

type Credentials struct {
	ID       uint64
	Password string `json:"-"`
	Status   int
}

type Session struct {
	ID        string
	UserID    uint64
	ExpiresAt time.Time
	RevokedAt *time.Time
}

type RefreshToken struct {
	TokenHash string
	SessionID string
	UsedAt    *time.Time
}

func (s Session) Active(now time.Time) bool {
	return s.RevokedAt == nil && now.Before(s.ExpiresAt)
}

func (t RefreshToken) RequiresRevocation(u Credentials) bool {
	return t.UsedAt != nil || u.Status != 1
}
