package controller

import (
	"errors"

	"github.com/gin-gonic/gin"

	"starter/common/result"
	"starter/model"
	"starter/service"
)

var BadInput = errors.New("参数格式不正确")

var businessErrors = []struct {
	cause  error
	status int
	code   string
}{
	{model.WrongPassword, 400, "WRONG_PASSWORD"},
	{model.SamePassword, 400, "SAME_PASSWORD"},
	{model.InvalidPassword, 400, "INVALID_PASSWORD"},
	{model.ExportLimit, 400, "EXPORT_LIMIT"},
	{model.Invalid, 400, "INVALID_GRANT"},
	{model.InvalidMenu, 400, "INVALID_MENU"},
	{model.MenuInUse, 400, "MENU_IN_USE"},
	{model.DepartmentInUse, 400, "DEPARTMENT_IN_USE"},
	{model.InvalidDepartment, 400, "INVALID_DEPARTMENT"},
	{service.Forbidden, 403, "FORBIDDEN"},
	{model.Protected, 403, "PROTECTED_ACCOUNT"},
	{model.CurrentSession, 403, "CURRENT_SESSION"},
	{model.SelfReset, 403, "SELF_RESET"},
	{model.Missing, 404, "NOT_FOUND"},
	{model.Conflict, 409, "CONFLICT"},
	{model.DepartmentDuplicate, 409, "DEPARTMENT_DUPLICATE"},
	{service.FileTooLarge, 413, "FILE_TOO_LARGE"},
}

func failure(c *gin.Context, err error) {
	if errors.Is(err, BadInput) {
		message := BadInput.Error()
		var input inputError
		if errors.As(err, &input) {
			message = string(input)
		}
		result.Fail(c, 400, "VALIDATION_ERROR", message)
		return
	}
	for _, item := range businessErrors {
		if errors.Is(err, item.cause) {
			result.Fail(c, item.status, item.code, item.cause.Error())
			return
		}
	}
	result.Internal(c)
}
