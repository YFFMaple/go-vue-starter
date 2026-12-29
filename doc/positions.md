# 岗位管理

执行 `000008_position.up.sql` 迁移，在 `controller.Register` 内调用 `registerPositions(api, handle)`。接口前缀为 `/api/v1`。岗位仅表示任职关系，不改变角色、部门或数据范围。四项权限仅授予内置管理员角色，范围为 `ALL`，不可通过自定义角色转授。未授权返回 403。

| 接口 | 权限 | 请求与返回 |
| --- | --- | --- |
| `GET /positions` | `system:position:list` | 按编码或名称搜索，按顺序和 ID 升序分页 |
| `POST /positions` | `system:position:manage` | 提交 `{"code":"QA","name":"测试","sortOrder":10}`，返回岗位及初始 `version` 1 |
| `PUT /positions/:id` | `system:position:manage` | 全量提交编码、名称、顺序和当前 `version`，返回新版本 |
| `DELETE /positions/:id?version=2` | `system:position:manage` | 只能删除未关联用户的岗位 |
| `GET /positions/:id/members` | `system:position:members` | 按账号或昵称搜索，按用户 ID 升序分页，仅返回 `id`、`username`、`nickname`、`status` |
| `GET /users/:id/positions` | `system:user:position` | 返回用户的 `positionIds` 和独立的集合 `version`，初始为空数组和 1 |
| `PUT /users/:id/positions` | `system:user:position` | 提交 `{"positionIds":["1","2"],"version":1}` 全量替换，返回按 ID 升序的集合和新版本。显式传 `[]` 清空 |

分页参数为 `keyword`、`pageNum`（默认 1）、`pageSize`（默认 20，最多 100），响应 `data` 包含 `records`、`total`、`pageNum`、`pageSize`。ID 使用十进制正整数字符串。编码限 1 至 64 个英文字母、数字、下划线或连字符，名称去除首尾空白后限 1 至 64 字且不含控制字符。顺序默认 0，范围 0 至 9999。每名用户最多关联 100 个不同岗位。

输入不合法返回 400，用户或岗位不存在返回 404。编码重复、名称重复、版本冲突或删除在用岗位返回 409。先解除全部关联再删除，停用用户仍保留任职关系。每次成功写入同事务记录一条审计，岗位变更以岗位为目标，分配以用户为目标。失败时业务和审计一起回滚。

在 `server` 下执行 `go test ./model ./controller ./service ./repository -run Position -count=1`。真实库脚本仅限已迁移并接入路由的独占一次性实例，设置 `STARTER_API`（含 `/api/v1`）、`ADMIN_PASSWORD`、`STARTER_TEST_DB=disposable` 后在项目根目录运行 `node .\scripts\positions.test.mjs`。脚本保留测试用户和审计。回滚 `000008_position.down.sql` 将删除岗位、任职关系、集合版本及对应授权，保留用户和历史审计。
