package main

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"starter/common/result"
)

func TestRegisteredRoutes(t *testing.T) {
	registered := routes()
	if _, err := document(registered[1:]); err == nil {
		t.Fatal("removed Gin route went unnoticed")
	}
	if _, err := document(append(registered, gin.RouteInfo{Method: "GET", Path: prefix + "/new"})); err == nil {
		t.Fatal("undocumented Gin route went unnoticed")
	}
}

func TestDocument(t *testing.T) {
	data, err := generate()
	if err != nil {
		t.Fatal(err)
	}
	if err := verify(filepath.Join("..", "..", "..", "doc", "openapi.json"), data); err != nil {
		t.Fatal(err)
	}
	var doc object
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	paths := doc["paths"].(object)
	components := doc["components"].(object)
	schemas := components["schemas"].(object)
	for _, match := range regexp.MustCompile(`"\$ref": "#/components/schemas/([^"]+)"`).FindAllSubmatch(data, -1) {
		if schemas[string(match[1])] == nil {
			t.Errorf("missing schema %s", match[1])
		}
	}
	seen := map[string]bool{}
	template := regexp.MustCompile(`\{[^}]+\}`)
	count := 0
	for path, raw := range paths {
		shape := template.ReplaceAllString(path, "{}")
		if seen[shape] {
			t.Errorf("ambiguous path %s", path)
		}
		seen[shape] = true
		for method, entry := range raw.(object) {
			count++
			op := entry.(object)
			params, _ := op["parameters"].([]any)
			names := []string{}
			for _, p := range params {
				param := p.(object)
				if param["in"] == "path" && param["required"] == true {
					names = append(names, "{"+param["name"].(string)+"}")
				}
			}
			if !slices.Equal(names, template.FindAllString(path, -1)) {
				t.Errorf("%s %s path parameters %v", method, path, names)
			}
			if strings.HasPrefix(path, prefix) && !strings.HasPrefix(path, prefix+"/auth/") && op["security"].([]any)[0].(object)["bearerAuth"] == nil {
				t.Errorf("missing bearer auth %s", path)
			}
			responses := op["responses"].(object)
			for status, r := range responses {
				response := r.(object)
				if response["headers"].(object)["X-Request-ID"] == nil {
					t.Errorf("missing trace header %s %s", path, status)
				}
				if status != "200" && media(response, "application/json")["$ref"] != "#/components/schemas/Error" {
					t.Errorf("wrong error schema %s %s", path, status)
				}
			}
		}
	}
	if count != len(routes())+2 {
		t.Fatalf("unexpected operation count %d", count)
	}
	errFields := schemas["Error"].(object)["properties"].(object)
	for key := range result.ErrorBody(400, "VALIDATION_ERROR", "invalid", "id") {
		if errFields[key] == nil {
			t.Errorf("undocumented error field %s", key)
		}
	}
	get := paths[prefix+"/users/{id}/permissions"].(object)["get"].(object)
	if get["x-permission"] != "system:user:permissions" {
		t.Fatal(get["x-permission"])
	}
	props := media(get["responses"].(object)["200"].(object), "application/json")["properties"].(object)
	resolve := func(ref object) object {
		return schemas[strings.TrimPrefix(ref["$ref"].(string), "#/components/schemas/")].(object)["properties"].(object)
	}
	preview := resolve(props["data"].(object))
	if preview["id"].(object)["type"] != "string" || preview["username"].(object)["type"] != "string" || preview["status"].(object)["type"] != "integer" {
		t.Fatal(preview)
	}
	permission := resolve(preview["permissions"].(object)["items"].(object))
	for _, name := range []string{"permission", "name", "scopes", "departmentIds"} {
		field := permission[name].(object)
		if name == "scopes" || name == "departmentIds" {
			field = field["items"].(object)
		}
		if field["type"] != "string" {
			t.Errorf("invalid %s", name)
		}
	}
	upload := paths[prefix+"/files"].(object)["post"].(object)["requestBody"].(object)
	download := paths[prefix+"/files/{id}/download"].(object)["get"].(object)["responses"].(object)["200"].(object)
	if media(upload, "multipart/form-data")["properties"].(object)["file"].(object)["format"] != "binary" || media(download, "application/octet-stream")["format"] != "binary" {
		t.Error("missing binary file schemas")
	}
}

func media(value object, typ string) object {
	return value["content"].(object)[typ].(object)["schema"].(object)
}
