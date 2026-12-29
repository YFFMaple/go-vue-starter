package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"starter/model"
	"starter/service"
)

func TestFailureOnlyExposesKnownMessages(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		code   string
	}{
		{model.DepartmentDuplicate, 409, "DEPARTMENT_DUPLICATE"}, {model.Conflict, 409, "CONFLICT"},
		{model.InvalidPassword, 400, "INVALID_PASSWORD"}, {service.Forbidden, 403, "FORBIDDEN"},
		{model.Missing, 404, "NOT_FOUND"}, {service.FileTooLarge, 413, "FILE_TOO_LARGE"},
		{errors.New("sensitive SQL"), 500, "INTERNAL_ERROR"},
	} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		failure(c, fmt.Errorf("sensitive context: %w", tc.err))
		var b struct {
			Code                 int
			ErrorCode, RequestID string
		}
		if json.Unmarshal(w.Body.Bytes(), &b) != nil || w.Code != tc.status || b.Code != tc.status || b.ErrorCode != tc.code || b.RequestID == "" || strings.Contains(w.Body.String(), "sensitive") {
			t.Fatal(w.Body.String())
		}
	}
}

func TestQueryFeedback(t *testing.T) {
	for query, want := range map[string]string{"pageSize=101": "每页条数不能超过100", "pageNum=0": "页码不能小于1", "departmentId=0": "部门编号必须大于0", "pageNum=private-marker": "查询参数格式不正确"} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("GET", "/users?"+query, nil)
		_, err := users(c, service.SystemService{})
		if !errors.Is(err, BadInput) || !strings.Contains(err.Error(), want) || strings.Contains(err.Error(), "private-marker") {
			t.Errorf("%s: %v", query, err)
		}
	}
}
