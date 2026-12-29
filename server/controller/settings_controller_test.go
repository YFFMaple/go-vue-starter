package controller

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"starter/service"
)

func TestSettingsRejectInvalidRequests(t *testing.T) {
	router := gin.New()
	registerSettings(&router.RouterGroup, func(_ string, fn endpoint) gin.HandlerFunc {
		return func(c *gin.Context) {
			_, err := fn(c, service.SystemService{})
			if !errors.Is(err, BadInput) {
				t.Errorf("%s: got %v", c.Request.URL, err)
			}
			c.Status(400)
		}
	})
	for _, tc := range []struct{ method, path, body string }{
		{"POST", "/dictionaries", `{"name":"字典","code":"dict"}`},
		{"PUT", "/dictionaries/1", `{"name":"字典","code":"dict","enabled":false}`},
		{"POST", "/dictionaries/1/items", `{"label":"a","value":"  ","enabled":true}`},
		{"DELETE", "/dictionaries/1/items/0?version=1", ""},
		{"DELETE", "/parameters/1?version=4294967296", ""},
		{"GET", "/parameters?pageSize=101", ""},
		{"POST", "/parameters", `{"key":"app.password","name":"名称","type":"string","value":"x"}`},
		{"POST", "/parameters", `{"key":"ui.flag","name":"名称","type":"boolean","value":"1"}`},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		if w.Code != 400 {
			t.Errorf("%s: status %d", tc.path, w.Code)
		}
	}
}
