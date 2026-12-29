package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRecovery(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	t.Cleanup(func() { slog.SetDefault(old) })
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	e := gin.New()
	h := Requests(e)
	e.GET("/:id", func(c *gin.Context) {
		if c.Param("id") == "partial" {
			c.String(200, "started")
		} else {
			c.Header("Content-Disposition", "private-marker")
		}
		panic("private-marker")
	})
	for _, path := range []string{"/private-marker", "/partial"} {
		logs.Reset()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		var log map[string]any
		if json.Unmarshal(logs.Bytes(), &log) != nil || log["panic"] != true || log["level"] != "ERROR" || strings.Contains(logs.String(), "private-marker") {
			t.Fatal(logs.String())
		}
		if path == "/partial" {
			if w.Code != 200 || w.Body.String() != "started" {
				t.Fatal(w.Body.String())
			}
			continue
		}
		var body struct {
			Code                 int
			RequestID, ErrorCode string
		}
		if w.Code != 500 || json.Unmarshal(w.Body.Bytes(), &body) != nil || body.Code != 500 || body.ErrorCode != "INTERNAL_ERROR" || body.RequestID == "" || body.RequestID != log["requestId"] || body.RequestID != w.Header().Get("X-Request-ID") || strings.Contains(w.Body.String(), "private-marker") || w.Header().Get("Content-Disposition") != "" {
			t.Fatal(w.Body.String())
		}
	}
}
