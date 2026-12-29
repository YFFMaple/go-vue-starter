# V1.1 错误响应与请求追踪

服务端为每次请求生成新的 UUID，忽略客户端传入的 `X-Request-ID`。成功、失败和重定向响应均返回 `X-Request-ID`。成功 JSON 仍为 `code: 0`、`message` 和 `data`，下载和探活成功响应保持原格式。

错误 HTTP 状态与数字 `code` 保持一致，`data` 为 `null`。客户端用 `errorCode` 判断原因，用 `message` 展示中文提示。反馈问题时提供 `requestId`，它与响应头和同次请求日志中的编号相同。

例如 `GET /api/v1/users?pageSize=101` 在认证和授权通过后返回 HTTP 400。

```json
{
  "code": 400,
  "errorCode": "VALIDATION_ERROR",
  "message": "每页条数不能超过100",
  "data": null,
  "requestId": "ecb6187e-4d53-47b8-85a2-42895461b858"
}
```

## 错误码

| HTTP / code | errorCode | 含义或处理方式 |
| --- | --- | --- |
| 400 | `VALIDATION_ERROR` | 检查 JSON、路径、查询参数及字段类型。字段校验显示首个错误 |
| 400 | `WRONG_PASSWORD` | 原密码错误 |
| 400 | `SAME_PASSWORD` | 新旧密码相同 |
| 400 | `INVALID_PASSWORD` | 新密码不符合长度要求 |
| 400 | `EXPORT_LIMIT` | 导出超过 5000 条，请缩小范围 |
| 400 | `INVALID_GRANT` | 检查角色和权限范围 |
| 400 | `INVALID_MENU` | 检查父目录和同级菜单名 |
| 400 | `MENU_IN_USE` | 先移走下级菜单 |
| 400 | `INVALID_DEPARTMENT` | 检查部门名称和上级关系 |
| 400 | `DEPARTMENT_IN_USE` | 先处理子部门、用户及角色引用 |
| 400 | `INVALID_FILE` | 检查文件编号、文件名及单文件上传格式 |
| 401 | `UNAUTHORIZED` | 登录凭据或会话无效 |
| 403 | `FORBIDDEN` | 缺少操作权限 |
| 403 | `PROTECTED_ACCOUNT` | 不能停用本人或移除本人的管理员角色 |
| 403 | `CURRENT_SESSION` | 当前会话请通过退出登录结束 |
| 403 | `SELF_RESET` | 本人请使用修改密码功能 |
| 403 | `CROSS_ORIGIN_DENIED` | 浏览器跨站写请求被拒绝 |
| 404 | `NOT_FOUND` | 记录不存在 |
| 404 | `ROUTE_NOT_FOUND` | 方法和路径未匹配接口 |
| 409 | `CONFLICT` | 记录冲突，请重新加载后检查 |
| 409 | `DEPARTMENT_DUPLICATE` | 同级部门重名 |
| 413 | `FILE_TOO_LARGE` | 文件超过配置上限 |
| 429 | `RATE_LIMITED` | 登录过于频繁，稍后重试 |
| 500 | `INTERNAL_ERROR` | 未知错误或处理请求时发生异常 |
| 503 | `SERVICE_UNAVAILABLE` | 就绪检查失败 |

## 日志和异常恢复

`cmd/server` 通过 `slog` 向标准输出写入 JSON。按 `requestId` 查找请求记录，查看 `method`、`route`、`status`、`durationMs`、`errorCode`、`panic`。`route` 只使用路由模板，例如 `/api/v1/users/:id/roles`。未匹配、跨站拒绝和自动重定向时为空。未知方法记为 `OTHER`。5xx 和异常使用 ERROR 级别。

请求日志不记录原始路径、查询串、请求和响应内容、认证头、Cookie、底层错误、SQL、异常值或堆栈。启动入口过滤 `error` 属性，数据库连接关闭 GORM 原始日志。业务审计和登录日志沿用原有规则。

处理器发生 panic 时，尚未发送响应则返回统一 500。若下载等响应已经开始，保留已发送状态，停止处理并记录 `panic: true`，不向流中追加 JSON。此时应检查下载是否完整。
