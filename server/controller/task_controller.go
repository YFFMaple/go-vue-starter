package controller

import (
	"github.com/gin-gonic/gin"

	"starter/model"
	"starter/service"
)

func registerTasks(api *gin.RouterGroup, handle func(string, endpoint) gin.HandlerFunc) {
	api.GET("/tasks", handle(model.TaskList, listTasks))
	api.GET("/tasks/:id/runs", handle(model.TaskList, listTaskRuns))
	api.PUT("/tasks/:id", handle(model.TaskManage, configureTask))
	api.POST("/tasks/:id/run", handle(model.TaskManage, runTask))
}

func listTasks(c *gin.Context, s service.SystemService) (any, error) {
	var q model.Query
	if err := bindQuery(c, &q); err != nil {
		return nil, err
	}
	return s.Tasks(c.Request.Context(), q)
}
func listTaskRuns(c *gin.Context, s service.SystemService) (any, error) {
	id := positionID(c)
	if id == 0 {
		return nil, inputError("任务编号必须是正整数")
	}
	var q model.Query
	if err := bindQuery(c, &q); err != nil {
		return nil, err
	}
	return s.TaskRuns(c.Request.Context(), id, q)
}
func configureTask(c *gin.Context, s service.SystemService) (any, error) {
	id := positionID(c)
	var b struct {
		Enabled         *bool  `json:"enabled"`
		IntervalSeconds int    `json:"intervalSeconds"`
		Version         uint32 `json:"version"`
	}
	if id == 0 || !positionBody(c, &b) || b.Enabled == nil || b.Version == 0 {
		return nil, inputError("请检查任务编号、启用状态和版本号")
	}
	if b.IntervalSeconds < model.MinTaskInterval || b.IntervalSeconds > model.MaxTaskInterval {
		return nil, inputError("执行间隔须为 10 至 86400 秒的整数")
	}
	return s.ConfigureTask(c.Request.Context(), id, b.Version, *b.Enabled, b.IntervalSeconds)
}
func runTask(c *gin.Context, s service.SystemService) (any, error) {
	id := positionID(c)
	var b struct {
		Version uint32 `json:"version"`
	}
	if id == 0 || !positionBody(c, &b) || b.Version == 0 {
		return nil, inputError("执行任务仅接受有效的任务编号和版本号")
	}
	return s.RunTask(c.Request.Context(), id, b.Version)
}
