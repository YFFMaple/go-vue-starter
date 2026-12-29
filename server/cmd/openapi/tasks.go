package main

import (
	"starter/common/pagination"
	"starter/model"
)

func taskOperations(ops map[string]operation) {
	ops["GET /tasks"] = operation{summary: "定时任务列表", permission: model.TaskList, paged: true, data: pagination.Page[model.Task]{}}
	ops["GET /tasks/:id/runs"] = operation{summary: "任务执行历史", permission: model.TaskList, paged: true, data: pagination.Page[model.TaskRun]{}}
	config := fields(object{"enabled": object{"type": "boolean"}, "intervalSeconds": object{"type": "integer", "minimum": model.MinTaskInterval, "maximum": model.MaxTaskInterval}, "version": version()}, "enabled", "intervalSeconds", "version")
	config["additionalProperties"] = false
	run := fields(object{"version": version()}, "version")
	run["additionalProperties"] = false
	ops["PUT /tasks/:id"] = operation{summary: "更新任务状态与间隔", permission: model.TaskManage, body: config, data: model.Task{}}
	ops["POST /tasks/:id/run"] = operation{summary: "立即执行一次内置任务", permission: model.TaskManage, body: run, data: model.TaskRun{}}
}
