package controller

import (
	"github.com/gin-gonic/gin"

	"starter/common/result"
	"starter/model"
	"starter/service"
)

type endpoint func(*gin.Context, service.SystemService) (any, error)

func Register(api *gin.RouterGroup, access *service.AccessService, auth *AuthController) {
	handleAfter := func(permission string, fn endpoint, after gin.HandlerFunc) gin.HandlerFunc {
		return func(c *gin.Context) {
			data, err := access.Run(c.Request.Context(), c.GetUint64("userID"), permission, c.Request.Method != "GET", func(s service.SystemService) (any, error) { return fn(c, s) })
			if err != nil {
				failure(c, err)
				return
			}
			if after != nil {
				after(c)
			}
			result.OK(c, data)
		}
	}
	handle := func(permission string, fn endpoint) gin.HandlerFunc { return handleAfter(permission, fn, nil) }
	api.PUT("/auth/me", handle("", updateNickname))
	api.PUT("/auth/password", handleAfter("", changePassword, func(c *gin.Context) { auth.cookie(c, service.Tokens{}) }))
	api.PUT("/users/:id/password", handle(model.ResetPassword, resetPassword))
	api.GET("/login-logs", handle(model.LoginLogList, loginLogs))
	registerPositions(api, handle)
	registerExcel(api, access)
	registerTasks(api, handle)
	registerNotices(api, handle)
	registerSettings(api, handle)
	registerFiles(api, handle)
	api.GET("/auth/me", handle("", func(c *gin.Context, s service.SystemService) (any, error) {
		return s.Profile(c.Request.Context())
	}))
	api.GET("/menus", handle(model.MenuList, menus))
	api.POST("/menus", handle(model.MenuManage, saveMenu))
	api.PUT("/menus/:id", handle(model.MenuManage, saveMenu))
	api.DELETE("/menus/:id", handle(model.MenuManage, deleteGroup))
	api.GET("/audit-logs", handle(model.AuditList, auditLogs))
	api.GET("/sessions", handle(model.SessionList, sessions))
	api.DELETE("/sessions/:id", handle(model.SessionRevoke, revokeSession))
	api.GET("/departments", handle(model.DepartmentList, departments))
	api.POST("/departments", handle(model.DepartmentManage, saveDepartment))
	api.PUT("/departments/:id", handle(model.DepartmentManage, saveDepartment))
	api.DELETE("/departments/:id", handle(model.DepartmentManage, deleteDepartment))
	api.PUT("/users/:id/department", handle(model.AssignDepartment, assignDepartment))
	api.DELETE("/users/:id/department", handle(model.AssignDepartment, assignDepartment))
	api.GET("/users", handle(model.Users, users))
	api.POST("/users/export", handle(model.ExportUsers, exportUsers))
	api.POST("/users", handle(model.CreateUser, create))
	api.PATCH("/users/:id/status", handle(model.ChangeStatus, status))
	api.PUT("/users/:id/roles", handle(model.Assign, assign))
	api.GET("/roles", handle(model.Roles, roles))
	api.GET("/permissions", handle(model.Roles, permissions))
	api.POST("/roles", handle(model.CreateRole, role))
	api.PUT("/roles/:id", handle(model.EditRole, role))
	api.GET("/users/:id/permissions", handle(model.PreviewPermissions, previewPermissions))
}
