package model

import "errors"

const (
	MenuList   = "system:menu:list"
	MenuManage = "system:menu:manage"
)

var InvalidMenu = errors.New("请选择一级目录，且同级菜单名称不能重复")
var MenuInUse = errors.New("只能删除空目录，请先移走下级菜单")

type Menu struct {
	ID         uint64  `json:"id,string"`
	ParentID   *uint64 `json:"parentId,string"`
	Title      string  `json:"title"`
	SortOrder  int     `json:"sortOrder"`
	Path       string  `json:"path,omitempty"`
	Permission string  `json:"permission,omitempty"`
	Version    uint    `json:"version"`
	Children   []Menu  `json:"children,omitempty" gorm:"-"`
}

func MenuTree(items []Menu, visible func(Menu) bool, keepEmpty bool) []Menu {
	pages := make(map[uint64][]Menu)
	for _, item := range items {
		if item.ParentID != nil && visible(item) {
			pages[*item.ParentID] = append(pages[*item.ParentID], item)
		}
	}
	groups := []Menu{}
	for _, item := range items {
		if item.ParentID == nil && (keepEmpty || len(pages[item.ID]) > 0) {
			item.Children = pages[item.ID]
			groups = append(groups, item)
		}
	}
	return groups
}
