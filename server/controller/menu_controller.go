package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"starter/model"
	"starter/service"
)

func menus(c *gin.Context, s service.SystemService) (any, error) {
	return s.Menus(c.Request.Context())
}

func saveMenu(c *gin.Context, s service.SystemService) (any, error) {
	var body struct {
		ParentID  *uint64 `json:"parentId,string"`
		Title     string  `binding:"required,max=32"`
		SortOrder int     `binding:"min=0,max=9999"`
		Version   uint
	}
	if err := bindJSON(c, &body); err != nil {
		return nil, err
	}
	m := model.Menu{ParentID: body.ParentID, Title: body.Title, SortOrder: body.SortOrder, Version: body.Version}
	if c.Request.Method == "PUT" {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil || id == 0 || m.Version == 0 {
			return nil, inputError("菜单编号和版本号必须是正整数")
		}
		m.ID = id
	}
	return nil, s.SaveMenu(c.Request.Context(), m)
}

func deleteGroup(c *gin.Context, s service.SystemService) (any, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return nil, inputError("菜单编号必须是正整数")
	}
	version, err := strconv.ParseUint(c.Query("version"), 10, 32)
	if err != nil || version == 0 {
		return nil, inputError("版本号必须是正整数")
	}
	return nil, s.DeleteGroup(c.Request.Context(), id, uint(version))
}
