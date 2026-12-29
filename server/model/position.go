package model

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	PositionList    = "system:position:list"
	PositionManage  = "system:position:manage"
	PositionMembers = "system:position:members"
	AssignPosition  = "system:user:position"
)

type Position struct {
	ID        uint64 `json:"id,string"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	Version   uint32 `json:"version"`
}

var positionCode = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func (p *Position) Normalize() bool {
	p.Name = strings.TrimSpace(p.Name)
	p.Code = strings.TrimSpace(p.Code)
	return positionCode.MatchString(p.Code) && p.Name != "" && utf8.RuneCountInString(p.Name) <= 64 && strings.IndexFunc(p.Name, unicode.IsControl) < 0 && p.SortOrder >= 0 && p.SortOrder <= 9999
}

type PositionMember struct {
	ID       uint64 `json:"id,string"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Status   int    `json:"status"`
}

type UserPositions struct {
	PositionIDs []string `json:"positionIds" gorm:"-"`
	Version     uint32   `json:"version" gorm:"column:position_version"`
}
