package main

import (
	"starter/model"
	"starter/service"
)

func excelOperations(ops map[string]operation) {
	ops["GET /positions/template"] = operation{summary: "下载岗位导入模板（xlsx）", permission: model.PositionManage}
	ops["GET /positions/export"] = operation{summary: "按关键词导出岗位（xlsx，最多 5000 行）", permission: model.PositionList}
	ops["POST /positions/import"] = operation{summary: "批量新增岗位（单个 xlsx，最多 2 MiB、解压 16 MiB、5000 行）", permission: model.PositionManage, body: fields(object{"file": binary()}, "file"), data: service.PositionImportResult{}}
}
