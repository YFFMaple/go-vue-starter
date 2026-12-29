# 管理后台接口索引

V1.4 增加[岗位模板、导入与导出](excel.md)、[定时任务和执行历史](tasks.md)、[通知发布和个人已读状态](notices.md)。[字典选项缓存](settings.md)保留原响应格式。

[OpenAPI 3.0.3](openapi.json) 包含业务接口和健康检查。路由或参数调整后，在 `server` 目录运行 `go run ./cmd/openapi` 更新文档，再执行 `go run ./cmd/openapi -check` 检查生成结果。

业务接口的公共前缀为 `/api/v1`。除登录、刷新和退出外，请求头需携带 `Authorization: Bearer <accessToken>`。浏览器使用同源代理并保留 Cookie。访问令牌过期后统一刷新一次，并发请求共享刷新结果。不要重复使用旧的刷新 Cookie。

响应头 `X-Request-ID` 用于定位服务端请求。错误体增加 `errorCode` 和 `requestId`，详见[错误处理](errors.md)。

JSON 响应包含 `code`、`message` 和 `data`，成功时 `code` 为 0。下载文件直接返回二进制。ID 使用十进制字符串，客户端不要转成 JavaScript 数字。分页接口使用 `pageNum`、`pageSize` 和 `keyword`，返回 `records`、`total`、`pageNum`、`pageSize`。页码从 1 开始，单页最多 100 条。版本冲突时重新加载数据，由用户确认后再提交。

| 请求 | 用途与输入 |
| --- | --- |
| `POST /auth/login` | 提交 `username` 和 `password`，读取 `data.accessToken`，浏览器保存 HttpOnly 刷新 Cookie |
| `POST /auth/refresh` | 通过 Cookie 轮换令牌 |
| `POST /auth/logout` | 注销当前会话 |
| `GET /auth/me` | 当前用户、角色、权限码和可见菜单 |
| `PUT /auth/me` | 登录后修改本人昵称，提交 `nickname`（最多 64 个字符，去除首尾空白后不能为空）。账号由会话确定，成功返回 `data: null`，已有会话继续有效 |
| `GET /users` | 分页查询用户，可传 `departmentId` 精确筛选直属部门 |
| `GET /users/:id/permissions` | 仅内置管理员。返回 `id`、`username`、`status`、`permissions`。每项包含 `permission`、`name`、`scopes`、`departmentIds`。指定部门按操作去重，全部范围覆盖其他范围，停用账号返回空数组 |
| `POST /users` | 提交 `username`、`nickname`、`password`、`roleIds` |
| `POST /users/export` | 提交 `keyword` 和可选 `departmentId`，按导出范围返回最多 5000 条数据 |
| `PATCH /users/:id/status` | 提交 `status`，0 为停用，1 为启用 |
| `PUT /users/:id/roles` | `roleIds` 全量替换角色 |
| `GET /roles`、`GET /permissions` | 查询角色和可分配操作 |
| `POST /roles`、`PUT /roles/:id` | 创建提交 `code`、`name`、`grants`，编辑使用 `version` 代替 `code`。指定部门范围另传 `departmentIds` |
| `GET /menus`、`POST /menus` | 查询管理树或创建一级目录 |
| `PUT /menus/:id`、`DELETE /menus/:id?version=…` | 编辑名称、父级、排序和版本，或删除空目录 |
| `GET /sessions`、`DELETE /sessions/:id` | 按完整账号查询，撤销其他会话 |
| `GET /audit-logs` | 按完整操作账号查询变更记录 |

## 各模块请求与权限

- [密码和登录日志](account.md)
- [部门与用户归属](../README.md#部门管理)
- [岗位与任职关系](positions.md)
- [字典、选项与参数](settings.md)
- [文件上传、下载、删除](files.md)

## 本机部署检查

从 [本地开发](../README.md#本地开发) 完成迁移和初始化。独立启动 API 后访问 `GET /health/live` 和 `GET /health/ready`，两者均不加业务前缀。前者确认进程可响应，后者会访问用户表，数据库不可用时返回 503。发布前确认迁移版本、静态站点的 SPA 路由回退、同源 API 转发、HTTPS 安全 Cookie、私有文件目录的写入权限和备份策略。

请求参数错误通常返回 400，认证失效返回 401，无操作权限返回 403，资源冲突返回 409，上传过大返回 413，登录限流返回 429。客户端展示服务端返回的错误信息，避免将密码、令牌或完整请求体写入日志。
