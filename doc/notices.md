# V1.4 站内通知

`000015_notices.up.sql` 在 `/menus` 所属目录（默认系统管理）增加 `/notices`。`system:notice:list` 可分配，默认授予 admin 和 member，范围为 ALL。`system:notice:publish` 仅授予 admin，不开放角色分配。所有有查看权限的账号都能看到历史通知，包括发布后才创建或获授权的账号。

## HTTP 契约

所有接口位于 `/api/v1`，使用 Bearer 认证和统一响应。下表描述成功时的 `data`。

| 方法与路径 | 权限 | 输入与结果 |
| --- | --- | --- |
| `GET /notices` | `system:notice:list` | `pageNum` 默认 1，`pageSize` 默认 20、最大 100，`keyword` 最多 64 字，匹配标题或正文。按 ID 降序返回 `records,total,pageNum,pageSize` |
| `POST /notices` | `system:notice:publish` | JSON 仅含 `title`、`content` 两个字符串，去除首尾空白后分别为 1–120 和 1–2000 个 Unicode 字符。返回新通知 |
| `PUT /notices/:id/read` | `system:notice:list` | 无需请求体，按当前登录用户标记已读。重复请求成功，返回 `null` |

通知字段为字符串 `id`、`publisherId`、`title`、`content`、UTC 时间 `createdAt` 和布尔值 `isRead`。全员初始未读，含发布人。页面按纯文本显示并保留换行，不执行 HTML。列表读取不改变状态。`sys_notice_read` 仅保存已读用户与通知的唯一组合，客户端无法指定其他用户。

发布与操作审计共用现有授权事务。审计记录操作者、发布权限码、通知 ID 和固定摘要，不记录标题或正文。参数错误、未认证、越权、通知不存在分别返回 400、401、403、404。失败响应的 `requestId` 与 `X-Request-ID` 一致。

## 接入与验收

- 在 `controller.Register` 调用 `registerNotices(api, handle)`，在 OpenAPI 的 `operations()` 返回前调用 `noticeOperations(ops)`，随后从 server 运行 `go run ./cmd/openapi` 和 `go run ./cmd/openapi -check`。
- 前端为 `/notices` 注册 `Notices.vue` 和 `P.notices`，发布按钮使用 `P.publishNotices`。演示中间件与 `demoSettings(ctx)` 并列调用 `demoNotices(ctx)`。演示使用现有 `users[0]` 登录账号及内存数据，重启清空。
- 在独立测试库完成迁移并启动测试 API 后，设置 `STARTER_API`（含 `/api/v1`）、`ADMIN_PASSWORD`、`STARTER_TEST_DB=disposable`，从项目根目录运行 `node scripts/notices.test.mjs`。脚本自行创建随机普通账号、角色和两条通知，验证分页、纯文本、越权、个人已读、重复请求、审计及旧令牌撤权和重新授权。请串行运行，脚本会校验审计总数增量并保留测试数据。
- `000015_notices.down.sql` 删除通知菜单、关联授权、权限和两张通知表，历史操作日志保留。回滚会丢失通知及阅读状态，仅在独立测试库验证。
