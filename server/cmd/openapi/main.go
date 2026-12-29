// Run go run ./cmd/openapi from server. Use -check to verify the checked-in document.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"starter/common/excel"
	"starter/common/result"
	"starter/controller"
)

const prefix = "/api/v1"

func main() {
	out := flag.String("out", filepath.Join("..", "doc", "openapi.json"), "输出文件，- 表示标准输出")
	check := flag.Bool("check", false, "检查文档是否与当前接口一致，不写文件")
	flag.Parse()
	data, err := generate()
	if err != nil {
		log.Fatal(err)
	}
	switch {
	case *check:
		err = verify(*out, data)
	case *out == "-":
		_, err = os.Stdout.Write(data)
	default:
		err = os.WriteFile(*out, data, 0644)
	}
	if err != nil {
		log.Fatal(err)
	}
}
func verify(path string, data []byte) error {
	existing, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !bytes.Equal(bytes.ReplaceAll(existing, []byte("\r\n"), []byte("\n")), data) {
		return fmt.Errorf("%s 已过期，请在 server 执行 go run ./cmd/openapi", path)
	}
	return nil
}

func routes() gin.RoutesInfo {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	api := engine.Group(prefix)
	auth := controller.NewAuthController(nil, false)
	auth.Register(api)
	controller.Register(api, nil, auth)
	return engine.Routes()
}

func generate() ([]byte, error) {
	doc, err := document(routes())
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	return append(data, '\n'), err
}

func document(routes gin.RoutesInfo) (object, error) {
	defs := schemas{"Error": fields(object{"code": object{"type": "integer"}, "message": str(), "data": nullData(), "errorCode": str(), "requestId": str()}, "code", "message", "data", "errorCode", "requestId")}
	components := object{"schemas": defs, "securitySchemes": object{
		"bearerAuth":    object{"type": "http", "scheme": "bearer", "bearerFormat": "JWT"},
		"refreshCookie": object{"type": "apiKey", "in": "cookie", "name": "refreshToken"},
	}}
	paths := object{}
	ops := operations()
	for _, route := range routes {
		path := strings.TrimPrefix(route.Path, prefix)
		key := route.Method + " " + path
		op, ok := ops[key]
		if !ok {
			return nil, fmt.Errorf("缺少接口说明 %s", key)
		}
		delete(ops, key)
		template, params := op.parameters(path)
		if paths[template] == nil {
			paths[template] = object{}
		}
		entry := object{"summary": op.summary, "parameters": params, "responses": op.responses(key, defs), "security": security(key)}
		if op.permission != "" {
			entry["x-permission"] = op.permission
			entry["description"] = "需要权限 `" + op.permission + "`"
		}
		if op.body != nil {
			media := "application/json"
			if key == "POST /files" || key == "POST /positions/import" {
				media = "multipart/form-data"
			}
			entry["requestBody"] = object{"required": true, "content": content(media, op.body)}
		}
		paths[template].(object)[strings.ToLower(route.Method)] = entry
	}
	if len(ops) > 0 {
		return nil, fmt.Errorf("未注册的接口 %v", slices.Sorted(maps.Keys(ops)))
	}
	// Health probes are registered outside the API controller group.
	for path, summary := range map[string]string{"/health/live": "进程存活检查", "/health/ready": "数据库就绪检查"} {
		responses := object{"200": object{"description": "正常", "headers": headers()}}
		if path == "/health/ready" {
			responses["503"] = object{"description": "数据库不可用", "headers": headers(), "content": content("application/json", ref("Error"))}
		}
		paths[path] = object{"get": object{"summary": summary, "security": []object{}, "responses": responses}}
	}
	return object{"openapi": "3.0.3", "info": object{"title": "Go Vue Starter 管理后台", "version": "1.1.0"}, "paths": paths, "components": components}, nil
}

func security(key string) []object {
	cookie := object{"refreshCookie": []string{}}
	switch key {
	case "POST /auth/login":
		return []object{}
	case "POST /auth/logout":
		return []object{cookie, {}}
	case "POST /auth/refresh":
		return []object{cookie}
	default:
		return []object{{"bearerAuth": []string{}}}
	}
}

func (op operation) parameters(path string) (string, []object) {
	params := []object{}
	add := func(in, name string, required bool, schema object) {
		params = append(params, object{"in": in, "name": name, "required": required, "schema": schema})
	}
	parts := strings.Split(path, "/")
	for i, part := range parts {
		name, ok := strings.CutPrefix(part, ":")
		if !ok {
			continue
		}
		schema := id()
		switch path {
		case "/sessions/:id":
			schema = object{"type": "string", "format": "uuid"}
		case "/dictionary-options/:code":
			schema = settingCode()
		case "/parameters/:key":
			// OpenAPI disallows separate templates differing only by the parameter name.
			name = "id"
			schema = settingCode()
			schema["description"] = "GET 按参数键 key 查询，PUT 和 DELETE 使用数字 ID"
		}
		parts[i] = "{" + name + "}"
		add("path", name, true, schema)
	}
	if op.paged {
		add("query", "pageNum", false, object{"type": "integer", "minimum": 1, "maximum": 10000000, "default": 1})
		add("query", "pageSize", false, object{"type": "integer", "minimum": 1, "maximum": 100, "default": 20})
		add("query", "keyword", false, object{"type": "string", "maxLength": 64})
		if path == "/users" {
			add("query", "departmentId", false, id())
		}
		if path == "/login-logs" {
			add("query", "success", false, object{"type": "boolean"})
		}
	}
	if path == "/positions/export" {
		add("query", "keyword", false, object{"type": "string", "maxLength": 64})
	}
	if op.deleteVersion {
		add("query", "version", true, version())
	}
	return prefix + strings.Join(parts, "/"), params
}

func content(media string, schema object) object { return object{media: object{"schema": schema}} }
func headers() object {
	return object{result.RequestIDHeader: object{"description": "请求追踪编号，与错误响应 requestId 一致", "schema": str()}}
}

func (op operation) responses(key string, defs schemas) object {
	h := headers()
	ok := object{"description": "成功", "headers": h}
	if key == "GET /files/:id/download" || key == "GET /positions/template" || key == "GET /positions/export" {
		media := "application/octet-stream"
		if key != "GET /files/:id/download" {
			media = excel.MIME
		}
		ok["content"] = content(media, binary())
		h["Content-Disposition"] = object{"schema": str(), "description": "附件及文件名"}
	} else {
		data := nullData()
		if inline, isSchema := op.data.(object); isSchema {
			data = inline
		} else if op.data != nil {
			data = defs.schema(reflect.TypeOf(op.data))
		}
		ok["content"] = content("application/json", fields(object{"code": object{"type": "integer", "enum": []int{0}}, "message": str(), "data": data}, "code", "message", "data"))
	}
	responses := object{"200": ok}
	failure := func(status, description string) {
		responses[status] = object{"description": description, "headers": headers(), "content": content("application/json", ref("Error"))}
	}
	failure("500", "服务异常")
	if !strings.HasPrefix(key, "GET ") {
		failure("403", "禁止跨站请求")
	}
	if key != "POST /auth/logout" {
		failure("401", "认证失败")
	}
	if strings.HasPrefix(key, "POST /auth/") || key == "PUT /auth/password" {
		h["Set-Cookie"] = object{"description": "设置或清除 HttpOnly 刷新 Cookie refreshToken", "schema": str()}
	}
	switch key {
	case "POST /auth/login":
		failure("400", "登录参数错误")
		failure("429", "登录过于频繁")
	case "POST /auth/logout", "POST /auth/refresh":
	default:
		if op.permission != "" {
			failure("403", "无操作权限或操作受限")
		}
		if op.body != nil || op.paged || strings.Contains(key, "/:") || key == "GET /positions/export" {
			failure("400", "请求参数或业务校验失败")
		}
		if strings.Contains(key, "/:") || (op.body != nil && key != "POST /positions/import") {
			failure("404", "记录不存在")
		}
		if op.deleteVersion || (op.body != nil && key != "POST /files" && key != "POST /users/export") {
			failure("409", "记录冲突，请重新加载")
		}
		if key == "POST /files" || key == "POST /positions/import" {
			failure("413", "文件过大")
		}
	}
	return responses
}
