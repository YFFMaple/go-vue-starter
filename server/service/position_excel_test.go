package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"starter/common/excel"
	"starter/model"
)

func TestPositionExcelValidation(t *testing.T) {
	for _, row := range [][]string{{" qa ", "开发", "2"}, {"dev", " 测试 ", "2"}, {"bad code", "开发", "1"}, {"dev", "开发", "10000"}, {"dev", "开发", ""}, {"dev", "开发", "1.5"}} {
		data, err := excel.Write(positionHeader, [][]string{{"QA", "测试", "1"}, row})
		if err != nil {
			t.Fatal(err)
		}
		_, err = SystemService{}.ImportPositions(t.Context(), data)
		var input excel.InputError
		if !errors.As(err, &input) || !strings.Contains(input.Error(), "第 3 行") {
			t.Errorf("%v: %v", row, err)
		}
	}
}

func TestPositionExcelAuditRollback(t *testing.T) {
	data, err := excel.Write(positionHeader, [][]string{{" QA ", "测试", "0"}, {"dev", "开发", "9999"}})
	if err != nil {
		t.Fatal(err)
	}
	files, m, _ := fileTestService(t)
	expectFileAccess(m, model.PositionManage)
	m.ExpectExec("INSERT INTO `sys_position`").WithArgs("QA", "测试", 0, 1, "dev", "开发", 9999, 1).WillReturnResult(sqlmock.NewResult(1, 2))
	failure := errors.New("audit unavailable")
	m.ExpectExec("INSERT INTO `sys_audit_log`").WillReturnError(failure)
	m.ExpectRollback()
	_, err = files.Access.Run(t.Context(), 1, model.PositionManage, true, func(s SystemService) (any, error) { return s.ImportPositions(t.Context(), data) })
	if !errors.Is(err, failure) {
		t.Fatal(err)
	}
}
