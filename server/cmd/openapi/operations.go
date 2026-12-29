package main

import (
	"maps"
	"slices"

	"starter/model"
)

type operation struct {
	summary, permission  string
	body                 object
	data                 any
	paged, deleteVersion bool
}

func operations() map[string]operation {
	ops := map[string]operation{}
	add := func(route, summary, permission string, body object, data any) {
		ops[route] = operation{summary: summary, permission: permission, body: body, data: data}
	}
	page := func(path, summary, permission string, data any) {
		ops["GET "+path] = operation{summary: summary, permission: permission, data: data, paged: true}
	}
	password := object{"type": "string", "format": "password", "minLength": 8, "maxLength": 72, "description": "至少 8 个字符，最多 72 字节"}
	token := fields(object{"accessToken": str()}, "accessToken")
	add("POST /auth/login", "登录", "", fields(object{"username": text(64), "password": object{"type": "string", "format": "password", "minLength": 1}}, "username", "password"), token)
	add("POST /auth/refresh", "轮换刷新 Cookie 并获取访问令牌", "", nil, token)
	add("POST /auth/logout", "注销当前会话并清除 Cookie", "", nil, nil)
	add("GET /auth/me", "当前用户、菜单与权限", "", nil, model.Profile{})
	add("PUT /auth/me", "修改本人昵称", "", fields(object{"nickname": text(64)}, "nickname"), nil)
	add("PUT /auth/password", "修改本人密码并清除 Cookie", "", fields(object{"oldPassword": object{"type": "string", "format": "password", "minLength": 1}, "newPassword": password}, "oldPassword", "newPassword"), nil)
	page("/login-logs", "登录日志", model.LoginLogList, model.LoginPage{})
	page("/audit-logs", "操作日志", model.AuditList, model.AuditPage{})
	page("/sessions", "在线会话", model.SessionList, model.SessionPage{})
	add("DELETE /sessions/:id", "撤销其他会话", model.SessionRevoke, nil, nil)
	page("/users", "用户列表", model.Users, model.Page{})
	add("POST /users", "创建用户", model.CreateUser, fields(object{"username": text(64), "nickname": text(64), "password": password, "roleIds": array(id())}, "username", "nickname", "password"), nil)
	add("POST /users/export", "导出用户（最多 5000 条）", model.ExportUsers, fields(object{"keyword": object{"type": "string", "maxLength": 64}, "departmentId": id()}), []model.UserExport{})
	add("PATCH /users/:id/status", "停用或启用用户", model.ChangeStatus, fields(object{"status": object{"type": "integer", "enum": []int{0, 1}}}, "status"), nil)
	add("PUT /users/:id/password", "重置用户密码", model.ResetPassword, fields(object{"newPassword": password}, "newPassword"), nil)
	add("PUT /users/:id/roles", "替换用户角色", model.Assign, fields(object{"roleIds": array(id())}, "roleIds"), nil)
	add("GET /users/:id/permissions", "查看用户有效权限与数据范围", model.PreviewPermissions, nil, model.PermissionPreview{})
	add("PUT /users/:id/department", "分配直属部门", model.AssignDepartment, fields(object{"departmentId": id()}, "departmentId"), nil)
	add("DELETE /users/:id/department", "移除直属部门", model.AssignDepartment, nil, nil)
	add("GET /users/:id/positions", "查看用户岗位", model.AssignPosition, nil, model.UserPositions{})
	positions := array(id())
	positions["maxItems"] = 100
	positions["uniqueItems"] = true
	add("PUT /users/:id/positions", "替换用户岗位", model.AssignPosition, fields(object{"positionIds": positions, "version": version()}, "positionIds", "version"), model.UserPositions{})
	add("GET /roles", "角色列表", model.Roles, nil, []model.Role{})
	add("GET /permissions", "可分配权限", model.Roles, nil, []model.Permission{})
	scopes := []string{"ALL"}
	for _, p := range model.ScopedPermissions() {
		for _, scope := range p.Scopes {
			if !slices.Contains(scopes, scope) {
				scopes = append(scopes, scope)
			}
		}
	}
	grants := array(fields(object{"permission": str(), "scope": object{"type": "string", "enum": scopes}}, "permission", "scope"))
	departments := array(id())
	departments["description"] = "CUSTOM 范围须提供所选部门"
	departments["uniqueItems"] = true
	add("POST /roles", "创建角色", model.CreateRole, fields(object{"name": text(64), "code": text(64), "grants": grants, "departmentIds": departments}, "name", "code", "grants"), nil)
	add("PUT /roles/:id", "更新角色授权", model.EditRole, fields(object{"name": text(64), "version": version(), "grants": grants, "departmentIds": departments}, "name", "version", "grants"), nil)

	add("GET /menus", "菜单树", model.MenuList, nil, []model.Menu{})
	add("GET /departments", "部门树", model.DepartmentList, nil, []model.Department{})
	page("/positions", "岗位列表", model.PositionList, model.PositionPage[model.Position]{})
	page("/positions/:id/members", "岗位成员", model.PositionMembers, model.PositionPage[model.PositionMember]{})
	page("/dictionaries", "字典分类", model.DictionaryList, model.SettingsPage[model.Dictionary]{})
	page("/dictionaries/:id/items", "字典条目", model.DictionaryList, model.SettingsPage[model.DictionaryItem]{})
	add("GET /dictionary-options/:code", "启用的字典选项", "", nil, []model.DictionaryOption{})
	page("/parameters", "参数列表", model.ParameterList, model.SettingsPage[model.Parameter]{})
	add("GET /parameters/:key", "按键查询参数", model.ParameterList, nil, model.Parameter{})

	manage := func(path, name, permission string, props object, data any, required ...string) {
		item := path + "/:id"
		if path == "/dictionaries/:id/items" {
			item = path + "/:itemId"
		}
		create := maps.Clone(props)
		create["version"] = object{"type": "integer", "enum": []int{0}}
		add("POST "+path, "创建"+name, permission, fields(create, required...), data)
		props["version"] = version()
		add("PUT "+item, "更新"+name, permission, fields(props, append(required, "version")...), data)
		ops["DELETE "+item] = operation{summary: "删除" + name, permission: permission, deleteVersion: true}
	}
	sort := object{"type": "integer", "minimum": 0, "maximum": 9999, "default": 0}
	parent := id()
	parent["nullable"] = true
	enabled := object{"type": "boolean"}
	manage("/menus", "菜单", model.MenuManage, object{"title": text(32), "parentId": parent, "sortOrder": sort}, nil, "title")
	manage("/departments", "部门", model.DepartmentManage, object{"name": text(64), "parentId": parent, "sortOrder": sort}, model.Department{}, "name")
	manage("/positions", "岗位", model.PositionManage, object{"name": text(64), "code": object{"type": "string", "pattern": "^[A-Za-z0-9_-]{1,64}$"}, "sortOrder": sort}, model.Position{}, "code", "name")
	manage("/dictionaries", "字典分类", model.DictionaryManage, object{"code": settingCode(), "name": text(64), "enabled": enabled, "sortOrder": sort}, model.Dictionary{}, "code", "name", "enabled")
	manage("/dictionaries/:id/items", "字典条目", model.DictionaryManage, object{"label": text(64), "value": text(128), "enabled": enabled, "sortOrder": sort}, model.DictionaryItem{}, "label", "value", "enabled")
	manage("/parameters", "系统参数", model.ParameterManage, object{"key": settingCode(), "name": text(64), "type": object{"type": "string", "enum": []string{"string", "number", "integer", "boolean"}}, "value": text(1024)}, model.Parameter{}, "key", "name", "type", "value")
	page("/files", "文件列表", model.FileList, model.FilePage{})
	add("POST /files", "上传单个文件", model.FileUpload, fields(object{"file": binary()}, "file"), model.File{})
	add("GET /files/:id/download", "下载文件", model.FileDownload, nil, nil)
	add("DELETE /files/:id", "删除文件", model.FileDelete, nil, nil)
	excelOperations(ops)
	taskOperations(ops)
	noticeOperations(ops)
	return ops
}
