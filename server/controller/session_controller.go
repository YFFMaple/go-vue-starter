package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"starter/model"
	"starter/service"
)

func sessions(c *gin.Context, s service.SystemService) (any, error) {
	var q model.Query
	if err := bindQuery(c, &q); err != nil {
		return nil, err
	}
	return s.Sessions(c.Request.Context(), q, c.GetString("sessionID"))
}

func revokeSession(c *gin.Context, s service.SystemService) (any, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return nil, inputError("会话编号必须是有效的 UUID")
	}
	return nil, s.RevokeSession(c.Request.Context(), id.String(), c.GetString("sessionID"))
}
