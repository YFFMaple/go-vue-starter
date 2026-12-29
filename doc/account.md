# 密码与登录日志

先执行 `migrate`。迁移 11 在 `/audit` 所属目录添加 `/login-logs`，两个新增管理权限仅授予内置管理员，范围为 `ALL`，不可转授。回滚会删除登录历史、该菜单和新增授权，已更新的密码和会话撤销状态保留。

以下接口均使用 `/api/v1` 前缀和 Bearer 认证。未登录或会话已撤销返回 401，权限不足返回 403。

| 接口 | 权限 | 参数 |
| --- | --- | --- |
| `PUT /auth/password` | 任意登录用户 | JSON `{"oldPassword":"…","newPassword":"…"}` |
| `PUT /users/:id/password` | `system:user:reset-password` | JSON `{"newPassword":"…"}`，禁止重置自己（403），目标不存在返回 404 |
| `GET /login-logs` | `system:login-log:list` | `pageNum` 默认 1，`pageSize` 默认 20，最大 100，`keyword` 精确匹配账号，`success` 可选 `true` 或 `false` |

新密码至少 8 个字符，最多 72 个 UTF-8 字节。参数错误、自助修改旧密码错误或新旧密码相同返回 400。成功返回 `{"code":0,"message":"操作成功","data":null}`。密码更新、撤销目标全部会话和写入操作日志在同一事务完成。自助修改成功会清除刷新 Cookie，客户端应清空访问令牌并返回登录页。管理员重置其他账号不影响自身会话。操作码分别为 `system:user:change-password` 和 `system:user:reset-password`。

登录日志按编号倒序，`data` 示例为

```json
{"records":[{"id":"12","username":"admin","ip":"127.0.0.1","success":true,"createdAt":"2026-12-15T09:00:00Z"}],"total":1,"pageNum":1,"pageSize":20}
```

记录通过请求校验后的登录成功和认证拒绝，包括未知账号、密码错误、停用账号。IP 取直连地址。格式错误、限流、刷新和系统故障不计入认证结果。成功记录与会话一起提交，写入失败返回 500。登录在创建会话前锁定用户行并复核密码摘要和账号状态，防止改密后旧凭据创建有效会话。

在独立 MySQL 测试实例配置 `STARTER_TEST_MYSQL` 后，从 `server` 执行 `go test -count=1 -v ./integration`，其中包含 `scripts/account.test.mjs`。
