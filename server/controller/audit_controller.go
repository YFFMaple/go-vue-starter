package controller

import (
	"github.com/gin-gonic/gin"

	"starter/model"
	"starter/service"
)

func auditLogs(c *gin.Context, s service.SystemService) (any, error) {
	var q model.Query
	if err := bindQuery(c, &q); err != nil {
		return nil, err
	}
	return s.AuditLogs(c.Request.Context(), q)
}
