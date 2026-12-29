package controller

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"starter/model"
	"starter/service"
)

func updateNickname(c *gin.Context, s service.SystemService) (any, error) {
	var body struct {
		Nickname string `json:"nickname" binding:"required,max=64"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	if err := bindJSON(c, &body); err != nil {
		return nil, err
	}
	return nil, s.UpdateNickname(c.Request.Context(), body.Nickname)
}

func changePassword(c *gin.Context, s service.SystemService) (any, error) {
	var body struct {
		Old  string `json:"oldPassword" binding:"required"`
		Next string `json:"newPassword" binding:"required"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	if err := bindJSON(c, &body); err != nil {
		return nil, err
	}
	return nil, s.ChangePassword(c.Request.Context(), body.Old, body.Next)
}

func resetPassword(c *gin.Context, s service.SystemService) (any, error) {
	var body struct {
		Next string `json:"newPassword" binding:"required"`
	}
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	if err != nil || id == 0 {
		return nil, inputError("编号必须是正整数")
	}
	if err := bindJSON(c, &body); err != nil {
		return nil, err
	}
	return nil, s.ResetPassword(c.Request.Context(), id, body.Next)
}

func loginLogs(c *gin.Context, s service.SystemService) (any, error) {
	var q model.LoginQuery
	if err := bindQuery(c, &q); err != nil {
		return nil, err
	}
	return s.LoginLogs(c.Request.Context(), q)
}
