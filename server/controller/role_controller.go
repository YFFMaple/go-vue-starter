package controller

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"starter/model"
	"starter/service"
)

func role(c *gin.Context, s service.SystemService) (any, error) {
	var body struct {
		DepartmentIDs []string `json:"departmentIds"`
		Code          string   `binding:"max=64"`
		Name          string   `binding:"required,max=64"`
		Version       uint
		Grants        []model.Grant `binding:"required"`
	}
	if err := bindJSON(c, &body); err != nil {
		return nil, err
	}
	r := model.Role{DepartmentIDs: body.DepartmentIDs, Name: body.Name, Code: strings.TrimSpace(body.Code), Version: body.Version, Grants: body.Grants}
	if c.Request.Method == "PUT" {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil || id == 0 {
			return nil, inputError("角色编号必须是正整数")
		}
		r.ID = id
	} else if r.Code == "" {
		return nil, inputError("角色编码不能为空")
	}
	return nil, s.SaveRole(c.Request.Context(), r)
}

func roles(c *gin.Context, s service.SystemService) (any, error) {
	return s.Roles(c.Request.Context())
}

func permissions(c *gin.Context, s service.SystemService) (any, error) {
	return s.Permissions(c.Request.Context())
}
