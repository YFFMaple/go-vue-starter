package controller

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"starter/model"
	"starter/service"
)

func users(c *gin.Context, s service.SystemService) (any, error) {
	var q model.UserQuery
	if err := bindQuery(c, &q); err != nil {
		return nil, err
	}
	return s.Users(c.Request.Context(), q)
}

func ids(values []string) ([]uint64, error) {
	out := make([]uint64, len(values))
	for i, v := range values {
		id, err := strconv.ParseUint(v, 10, 64)
		if err != nil || id == 0 {
			return nil, inputError("编号必须是正整数")
		}
		out[i] = id
	}
	return out, nil
}

func create(c *gin.Context, s service.SystemService) (any, error) {
	var body struct {
		Username string   `binding:"required,max=64"`
		Nickname string   `binding:"required,max=64"`
		Password string   `binding:"min=8"`
		RoleIDs  []string `json:"roleIds"`
	}
	if err := bindJSON(c, &body); err != nil {
		return nil, err
	}
	if len(body.Password) > 72 {
		return nil, inputError("密码不能超过72字节")
	}
	if strings.TrimSpace(body.Username) == "" {
		return nil, inputError("用户名不能为空")
	}
	roles, err := ids(body.RoleIDs)
	if err != nil {
		return nil, err
	}
	return nil, s.Create(c.Request.Context(), model.User{Username: strings.TrimSpace(body.Username), Nickname: body.Nickname}, body.Password, roles)
}

func status(c *gin.Context, s service.SystemService) (any, error) {
	var body struct {
		Status *int `binding:"required,oneof=0 1"`
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return nil, inputError("编号必须是正整数")
	}
	if err := bindJSON(c, &body); err != nil {
		return nil, err
	}
	return nil, s.SetStatus(c.Request.Context(), id, *body.Status)
}

func assign(c *gin.Context, s service.SystemService) (any, error) {
	var body struct {
		RoleIDs []string `json:"roleIds" binding:"required"`
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return nil, inputError("编号必须是正整数")
	}
	if err := bindJSON(c, &body); err != nil {
		return nil, err
	}
	roles, err := ids(body.RoleIDs)
	if err != nil {
		return nil, err
	}
	return nil, s.Assign(c.Request.Context(), id, roles)
}

func exportUsers(c *gin.Context, s service.SystemService) (any, error) {
	var body struct {
		DepartmentID *uint64 `json:"departmentId,string" binding:"omitempty,gt=0"`
		Keyword      string  `json:"keyword" binding:"max=64"`
	}
	if err := bindJSON(c, &body); err != nil {
		return nil, err
	}
	return s.ExportUsers(c.Request.Context(), model.UserQuery{Query: model.Query{Keyword: strings.TrimSpace(body.Keyword)}, DepartmentID: body.DepartmentID})
}
