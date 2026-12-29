package router

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"starter/config"
)

func TestRequestContract(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	h, err := New(t.Context(), nil, "key", false, config.Files{})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, tc := range []struct {
		method, path, body string
		status             int
		code, message      string
	}{
		{"GET", "/health/live", "", 200, "", ""},
		{"GET", "/health/live/", "", 301, "", ""},
		{"GET", "/api/v1/files/private-marker/download", "", 401, "UNAUTHORIZED", "认证失败"},
		{"GET", "/private-marker", "", 404, "ROUTE_NOT_FOUND", "接口不存在"},
		{"POST", "/api/v1/auth/login", `{"password":"private-marker"}`, 400, "VALIDATION_ERROR", "用户名不能为空"},
		{"POST", "/api/v1/auth/login", `{"username":"private-marker"}`, 400, "VALIDATION_ERROR", "密码不能为空"},
		{"POST", "/api/v1/auth/login", `{"password":123}`, 400, "VALIDATION_ERROR", "密码类型不正确"},
		{"POST", "/api/v1/auth/login", `{`, 400, "VALIDATION_ERROR", "JSON"},
		{"POST", "/api/v1/auth/login", "", 403, "CROSS_ORIGIN_DENIED", "禁止跨站请求"},
	} {
		logs.Reset()
		r := httptest.NewRequest(tc.method, tc.path+"?key=private-marker", strings.NewReader(tc.body))
		r.Header.Set("X-Request-ID", "private-marker")
		r.Header.Set("Cookie", "refreshToken=private-marker")
		r.Header.Set("Authorization", "private-marker")
		if tc.status == 403 {
			r.Header.Set("Sec-Fetch-Site", "cross-site")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		id := w.Header().Get("X-Request-ID")
		if uuid.Validate(id) != nil || seen[id] || w.Code != tc.status {
			t.Fatalf("%s: %d %q %s", tc.path, w.Code, id, w.Body)
		}
		seen[id] = true
		var entry map[string]any
		if json.Unmarshal(logs.Bytes(), &entry) != nil || entry["requestId"] != id || entry["errorCode"] != tc.code || entry["status"] != float64(tc.status) || strings.Contains(logs.String(), "private-marker") {
			t.Fatalf("unexpected log %s", &logs)
		}
		if tc.status == 401 && entry["route"] != "/api/v1/files/:id/download" {
			t.Fatal(entry)
		}
		if tc.status < 400 {
			continue
		}
		var body struct {
			Code                          int
			RequestID, ErrorCode, Message string
			Data                          json.RawMessage
		}
		if json.Unmarshal(w.Body.Bytes(), &body) != nil || body.Code != tc.status || body.ErrorCode != tc.code || body.RequestID != id || string(body.Data) != "null" || !strings.Contains(body.Message, tc.message) || strings.Contains(w.Body.String(), "private-marker") {
			t.Fatalf("%s: %s", tc.path, w.Body)
		}
	}
}
