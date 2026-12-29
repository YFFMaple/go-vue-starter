package main

import (
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func workspace(t *testing.T) {
	t.Helper()
	dir := "_case_" + rand.Text()
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	t.Chdir(dir)
}

func TestRejectUnsafeInputBeforeWriting(t *testing.T) {
	workspace(t)
	for _, pair := range [][2]string{
		{"-resource", "../orders"}, {"-resource", `x\y`}, {"-resource", "a__b"},
		{"-resource", "a;DROP TABLE sys_user"}, {"-resource", strings.Repeat("x", 33)},
		{"-title", "商品'"}, {"-title", "商品</script>"}, {"-title", strings.Repeat("名", 33)},
		{"-migration", "000000"}, {"-migration", "+20"}, {"-migration", "1000000"},
		{"-out", ".."}, {"-out", "a/b"}, {"-out", `C:\data`}, {"-out", "dir:stream"},
	} {
		args := []string{"-resource", "brand", "-title", "品牌", "-migration", "20"}
		if _, err := run(append(args, pair[:]...)); err == nil {
			t.Errorf("accepted %q", pair)
		}
	}
	entries, err := os.ReadDir(".")
	if err != nil || len(entries) != 0 {
		t.Fatalf("unexpected output %v, %v", entries, err)
	}
}

func TestModuleWiringAndNoOverwrite(t *testing.T) {
	workspace(t)
	args := []string{"-resource", "product_category", "-title", "商品分类", "-migration", "20"}
	out, err := run(args)
	if err != nil {
		t.Fatal(err)
	}
	const migration = "doc/sql/mysql/migration/000020_biz_product_category"
	const route = "/biz-product-category"
	const list = "biz:product_category:list"
	const manage = "biz:product_category:manage"
	for path, want := range map[string][]string{
		"server/model/biz_product_category_record.go":          {list, manage, `json:"id,string"`},
		"server/controller/biz_product_category_controller.go": {`GET("` + route + `", handle(model.BizProductCategoryList`, `DELETE("` + route + `/:id", handle(model.BizProductCategoryManage`},
		"web/src/api/biz_product_category.ts":                  {route, manage},
		"web/src/views/BizProductCategory.vue":                 {"商品分类", "../api/biz_product_category"},
		migration + ".up.sql":                                  {"CREATE TABLE biz_product_category", route, list, manage, "商品分类"},
		migration + ".down.sql":                                {"DROP TABLE biz_product_category", route, list, manage},
		"README.md":                                            {"registerBizProductCategory(api, handle)", route, list, "BizProductCategory.vue"},
	} {
		data, err := os.ReadFile(filepath.Join(out, path))
		if err != nil {
			t.Fatal(err)
		}
		for _, text := range want {
			if !strings.Contains(string(data), text) {
				t.Errorf("%s missing %q", path, text)
			}
		}
	}
	readme := filepath.Join(out, "README.md")
	if err := os.WriteFile(readme, []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := run(args); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("repeat generation: %v", err)
	}
	if data, err := os.ReadFile(readme); err != nil || string(data) != "edited" {
		t.Fatalf("lost user changes: %s, %v", data, err)
	}
}
