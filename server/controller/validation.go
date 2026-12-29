package controller

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type inputError string

func (e inputError) Error() string { return string(e) }
func (e inputError) Unwrap() error { return BadInput }

var labels = map[string]string{
	"username": "用户名", "nickname": "昵称", "password": "密码", "old": "原密码", "next": "新密码",
	"oldpassword": "原密码", "newpassword": "新密码", "status": "状态", "roleids": "角色编号列表",
	"name": "名称", "code": "编码", "title": "标题", "sortorder": "排序值", "grants": "权限列表",
	"departmentid": "部门编号", "departmentids": "部门编号列表", "parentid": "上级编号", "version": "版本号",
	"enabled": "启用状态", "label": "标签", "value": "值", "key": "参数键", "type": "类型",
	"pagenum": "页码", "pagesize": "每页条数", "keyword": "关键词", "success": "登录结果",
}

func bindJSON(c *gin.Context, dst any) error {
	return bindingError(c.ShouldBindJSON(dst), "请求体必须是格式正确的 JSON，编号请使用字符串")
}

func bindQuery(c *gin.Context, dst any) error {
	return bindingError(c.ShouldBindQuery(dst), "查询参数格式不正确，请检查分页、编号或筛选条件")
}

func bindingError(err error, fallback string) error {
	if err == nil {
		return nil
	}
	var fields validator.ValidationErrors
	var mismatch *json.UnmarshalTypeError
	var size *http.MaxBytesError
	switch {
	case errors.As(err, &fields) && len(fields) > 0:
		f := fields[0]
		name := labels[strings.ToLower(f.StructField())]
		if name == "" {
			return BadInput
		}
		switch f.Tag() {
		case "required":
			return inputError(name + "不能为空")
		case "oneof":
			return inputError(name + "只能为" + strings.ReplaceAll(f.Param(), " ", "或"))
		case "gt":
			return inputError(name + "必须大于" + f.Param())
		case "min":
			if f.Kind() == reflect.String {
				return inputError(name + "至少需要" + f.Param() + "个字符")
			}
			return inputError(name + "不能小于" + f.Param())
		case "max":
			if f.Kind() == reflect.String {
				return inputError(name + "最多允许" + f.Param() + "个字符")
			}
			return inputError(name + "不能超过" + f.Param())
		}
	case errors.As(err, &mismatch):
		if name := labels[strings.ToLower(mismatch.Field)]; name != "" {
			return inputError(name + "类型不正确")
		}
	case errors.As(err, &size):
		return inputError("请求体超过大小限制")
	case errors.Is(err, io.EOF):
		return inputError("请求体不能为空")
	}
	return inputError(fallback)
}
