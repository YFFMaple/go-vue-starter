package controller

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"starter/service"
)

func previewPermissions(c *gin.Context, s service.SystemService) (any, error) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return nil, BadInput
	}
	return s.PreviewPermissions(c.Request.Context(), id)
}
