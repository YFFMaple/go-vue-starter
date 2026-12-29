package main

import (
	"bytes"
	"embed"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/template"
)

//go:embed templates/*.tmpl
var sources embed.FS

type module struct {
	Resource, Title, Migration, Type, Path string
}

func main() {
	out, err := run(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(filepath.Join(out, "README.md"))
}

func run(args []string) (string, error) {
	var m module
	var out string
	flags := flag.NewFlagSet("generate", flag.ContinueOnError)
	flags.StringVar(&m.Resource, "resource", "", "单数资源名，如 product_category")
	flags.StringVar(&m.Title, "title", "", "中文标题，如 商品分类")
	flags.StringVar(&m.Migration, "migration", "", "迁移号，如 000020")
	flags.StringVar(&out, "out", "", "当前目录下的新目录名，默认 _generated_<资源名>")
	if err := flags.Parse(args); err != nil {
		return "", err
	}
	if flags.NArg() != 0 || len(m.Resource) > 32 || !regexp.MustCompile(`^[a-z][a-z0-9]*(_[a-z][a-z0-9]*)*$`).MatchString(m.Resource) {
		return "", errors.New("只接受命名参数，resource 须为小写 snake_case，最多 32 字节，每段以字母开头")
	}
	if !regexp.MustCompile(`^\p{Han}{1,32}$`).MatchString(m.Title) {
		return "", errors.New("title 须为 1 至 32 个汉字")
	}
	n, err := strconv.Atoi(m.Migration)
	if err != nil || n < 1 || !regexp.MustCompile(`^[0-9]{1,6}$`).MatchString(m.Migration) {
		return "", errors.New("migration 须为 1 至 999999 的数字，最多六位")
	}
	m.Migration = fmt.Sprintf("%06d", n)
	m.Type = "Biz"
	for _, word := range strings.Split(m.Resource, "_") {
		m.Type += strings.ToUpper(word[:1]) + word[1:]
	}
	m.Path = "/biz-" + strings.ReplaceAll(m.Resource, "_", "-")
	if out == "" {
		out = "_generated_" + m.Resource
	}
	if !filepath.IsLocal(out) || !regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_-]{0,63}$`).MatchString(out) {
		return "", errors.New("out 只接受当前目录下的安全目录名")
	}
	files, err := render(m)
	if err != nil {
		return "", err
	}
	if err := os.Mkdir(out, 0755); err != nil {
		return "", fmt.Errorf("无法新建输出目录，拒绝覆盖: %w", err)
	}
	if err := writeFiles(out, files); err != nil {
		return "", errors.Join(err, os.RemoveAll(out))
	}
	return out, nil
}

func render(m module) (map[string][]byte, error) {
	base := "biz_" + m.Resource
	migration := "doc/sql/mysql/migration/" + m.Migration + "_" + base
	paths := map[string]string{
		"model":      "server/model/" + base + "_record.go",
		"repository": "server/repository/" + base + "_repository.go",
		"service":    "server/service/" + base + "_service.go",
		"controller": "server/controller/" + base + "_controller.go",
		"api":        "web/src/api/" + base + ".ts",
		"view":       "web/src/views/" + m.Type + ".vue",
		"up":         migration + ".up.sql",
		"down":       migration + ".down.sql",
		"wiring":     "README.md",
	}
	t, err := template.New("module").Delims("[[", "]]").ParseFS(sources, "templates/*.tmpl")
	if err != nil {
		return nil, err
	}
	files := make(map[string][]byte, len(paths))
	for name, path := range paths {
		var buf bytes.Buffer
		if err := t.ExecuteTemplate(&buf, name+".tmpl", m); err != nil {
			return nil, err
		}
		data := buf.Bytes()
		if filepath.Ext(path) == ".go" {
			data, err = format.Source(data)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
		}
		files[filepath.FromSlash(path)] = data
	}
	return files, nil
}

func writeFiles(out string, files map[string][]byte) error {
	root, err := os.OpenRoot(out)
	if err != nil {
		return err
	}
	defer root.Close()
	for path, data := range files {
		if err := root.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		f, err := root.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		_, err = f.Write(data)
		if err := errors.Join(err, f.Close()); err != nil {
			return err
		}
	}
	return nil
}
