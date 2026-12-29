package service

import (
	"starter/model"
	"testing"
)

func TestMenuHierarchy(t *testing.T) {
	root := model.Menu{ID: 1, Title: "系统管理"}
	page := model.Menu{ID: 2, ParentID: &root.ID, Title: "用户"}
	second := model.Menu{ID: 3, Title: "业务管理"}
	items := []model.Menu{root, page, second}
	for _, invalid := range []model.Menu{
		{Title: root.Title},
		{ID: root.ID, Title: "管理", ParentID: &second.ID},
		{ID: page.ID, Title: "用户"},
		{ID: page.ID, Title: "用户", ParentID: &page.ID},
		{Title: "子页面", ParentID: &root.ID},
	} {
		if err := validateMenu(items, invalid); err != model.InvalidMenu {
			t.Errorf("accepted invalid menu %+v: %v", invalid, err)
		}
	}
	page.ParentID = &second.ID
	if err := validateMenu(items, page); err != nil {
		t.Fatal(err)
	}
}
