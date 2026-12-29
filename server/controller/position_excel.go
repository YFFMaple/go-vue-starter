package controller

import (
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"starter/common/excel"
	"starter/common/result"
	"starter/model"
	"starter/service"
)

func registerExcel(api *gin.RouterGroup, access *service.AccessService) {
	api.GET("/positions/template", func(c *gin.Context) {
		data, err := access.Run(c.Request.Context(), c.GetUint64("userID"), model.PositionManage, false, func(service.SystemService) (any, error) { return service.PositionTemplate() })
		sendExcel(c, "positions-template.xlsx", data, err)
	})
	api.GET("/positions/export", func(c *gin.Context) {
		ctx := c.Request.Context()
		data, err := access.Run(ctx, c.GetUint64("userID"), model.PositionList, false, func(s service.SystemService) (any, error) {
			var q struct {
				Keyword string `form:"keyword" binding:"max=64"`
			}
			if err := bindQuery(c, &q); err != nil {
				return nil, err
			}
			return s.ExportPositions(ctx, q.Keyword)
		})
		sendExcel(c, "positions.xlsx", data, err)
	})
	api.POST("/positions/import", func(c *gin.Context) {
		ctx := c.Request.Context()
		data, err := access.Run(ctx, c.GetUint64("userID"), model.PositionManage, true, func(s service.SystemService) (any, error) {
			name, body, err := readFile(c, excel.MaxBytes)
			if err != nil {
				return nil, err
			}
			if !strings.EqualFold(filepath.Ext(name), ".xlsx") {
				return nil, inputError("请选择 .xlsx 文件")
			}
			return s.ImportPositions(ctx, body)
		})
		var input excel.InputError
		switch {
		case errors.As(err, &input):
			failure(c, inputError(input))
		case errors.Is(err, model.Conflict):
			result.Fail(c, http.StatusConflict, "CONFLICT", "岗位编码或名称已存在，未导入任何岗位")
		case err != nil:
			failure(c, err)
		default:
			result.OK(c, data)
		}
	})
}

func sendExcel(c *gin.Context, name string, data any, err error) {
	if err != nil {
		failure(c, err)
		return
	}
	c.Header("Content-Disposition", "attachment; filename="+name)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")
	c.Data(http.StatusOK, excel.MIME, data.([]byte))
}
