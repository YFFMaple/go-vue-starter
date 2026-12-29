package controller

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"starter/service"
)

func TestPositionPermissions(t *testing.T) {
	r := gin.New()
	registerPositions(r.Group("/api/v1"), func(permission string, _ endpoint) gin.HandlerFunc {
		return func(c *gin.Context) { c.String(200, permission) }
	})
	for path, permission := range map[string]string{
		"GET /positions": "system:position:list", "POST /positions": "system:position:manage", "PUT /positions/2": "system:position:manage", "DELETE /positions/2": "system:position:manage", "GET /positions/2/members": "system:position:members", "GET /users/3/positions": "system:user:position", "PUT /users/3/positions": "system:user:position",
	} {
		method, url, _ := strings.Cut(path, " ")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(method, "/api/v1"+url, nil))
		if w.Code != 200 || w.Body.String() != permission {
			t.Errorf("%s: %d %q", path, w.Code, w.Body.String())
		}
	}
}

func TestPositionRejectInvalidRequests(t *testing.T) {
	r := gin.New()
	registerPositions(r.Group(""), func(_ string, fn endpoint) gin.HandlerFunc {
		return func(c *gin.Context) {
			_, err := fn(c, service.SystemService{})
			if !errors.Is(err, BadInput) {
				t.Errorf("expected bad input, got %v", err)
			}
			c.Status(400)
		}
	})
	for _, tc := range []struct{ method, path, body string }{
		{"POST", "/positions", `{"name":"  ","code":"dev"}`},
		{"POST", "/positions", `{"name":"开发","code":"dev","id":"2"}`},
		{"POST", "/positions", `{"name":"开发","code":"dev"} {}`},
		{"PUT", "/positions/1", `{"name":"开发","code":"dev"}`},
		{"DELETE", "/positions/1?version=4294967296", ""},
		{"GET", "/positions/1/members?pageNum=0", ""},
		{"GET", "/positions?pageSize=101", ""},
		{"GET", "/users/18446744073709551616/positions", ""},
		{"PUT", "/users/1/positions", `{"positionIds":[]}`},
		{"PUT", "/users/1/positions", `{"version":1}`},
		{"PUT", "/users/1/positions", `{"version":1,"positionIds":null}`},
		{"PUT", "/users/1/positions", `{"version":1,"positionIds":[1]}`},
		{"PUT", "/users/1/positions", `{"version":1,"positionIds":["0"]}`},
		{"PUT", "/users/1/positions", `{"version":1,"positionIds":["1","01"]}`},
	} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		if w.Code != 400 {
			t.Errorf("%+v: %d", tc, w.Code)
		}
	}
}
