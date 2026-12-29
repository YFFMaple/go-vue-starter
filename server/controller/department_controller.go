package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"starter/model"
	"starter/service"
)

func departments(c *gin.Context, s service.SystemService) (any, error) {
	return s.Departments(c.Request.Context())
}

func saveDepartment(c *gin.Context, s service.SystemService) (any, error) {
	var body struct {
		ParentID  *uint64 `json:"parentId,string"`
		Name      string  `json:"name" binding:"required,max=64"`
		SortOrder int     `json:"sortOrder" binding:"min=0,max=9999"`
		Version   uint    `json:"version"`
	}
	if err := bindJSON(c, &body); err != nil {
		return nil, err
	}
	d := model.Department{Name: body.Name, ParentID: body.ParentID, SortOrder: body.SortOrder, Version: body.Version}
	if c.Request.Method == "PUT" {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil || id == 0 || body.Version == 0 {
			return nil, inputError("部门编号和版本号必须是正整数")
		}
		d.ID = id
	}
	return s.SaveDepartment(c.Request.Context(), d)
}

func deleteDepartment(c *gin.Context, s service.SystemService) (any, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	version, vErr := strconv.ParseUint(c.Query("version"), 10, 32)
	if err != nil || id == 0 || vErr != nil || version == 0 {
		return nil, inputError("部门编号和版本号必须是正整数")
	}
	return nil, s.DeleteDepartment(c.Request.Context(), id, uint(version))
}

func assignDepartment(c *gin.Context, s service.SystemService) (any, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return nil, inputError("用户编号必须是正整数")
	}
	var body struct {
		DepartmentID *uint64 `json:"departmentId,string" binding:"required,gt=0"`
	}
	if c.Request.Method == "PUT" {
		if err := bindJSON(c, &body); err != nil {
			return nil, err
		}
	}
	return nil, s.AssignDepartment(c.Request.Context(), id, body.DepartmentID)
}
