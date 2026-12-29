# V1.4 定时任务

迁移 `000014_tasks.up.sql` 将 `/tasks` 放在「操作日志」所在目录，默认是「系统监控」。`system:task:list` 和 `system:task:manage` 仅授权内置 `admin` 角色，均不可分配给自定义角色。前端分别使用 `P.tasks` 和 `P.manageTasks`。普通成员看不到菜单，直接访问四个接口均返回 403。

内置 `user_counts` 执行一条固定的只读聚合查询，统计账号总数和启用数。默认停用，间隔 3600 秒。不接受自定义任务、命令、脚本、SQL 或外部地址。任务配置、历史和审计会写入数据库。

## HTTP 契约

路径前缀为 `/api/v1`。两个 GET 需要查看权限，写请求需要管理权限。ID 为十进制字符串，版本为正整数，时间为 UTC。写入只接受表中列出的字段。

| 方法与路径 | 请求 | 成功响应的 data |
| --- | --- | --- |
| `GET /tasks` | `keyword` 匹配名称或编码 | 任务分页 |
| `PUT /tasks/:id` | `{"enabled":true,"intervalSeconds":3600,"version":1}` | 保存后的任务 |
| `POST /tasks/:id/run` | `{"version":2}` | 本次执行记录 |
| `GET /tasks/:id/runs` | `keyword` 匹配操作人或结果 | 按 ID 倒序的执行记录分页 |

分页使用 `pageNum`、`pageSize`，默认 1、20，最多每页 100 条。响应含 `records`、`total`、`pageNum`、`pageSize`。没有记录的历史返回空页。

任务含 `id`、`code`、`name`、`enabled`、`intervalSeconds`、`version`、`nextRunAt`、`lastRunAt`、`lastSuccess`、`lastResult`。未执行时最近时间和成功标志为 `null`，结果为空字符串。执行记录含 `id`、`taskId`、`source`（`manual` 或 `scheduled`）、`username`、`finishedAt`、`success`、`result`。手动调用同步返回，HTTP 200 表示执行记录已提交，巡检是否成功看 `success`。查询失败只记录固定摘要。

## 调度与并发

- 间隔为 10 至 86400 整秒。启用或重新保存后从数据库当前时间计时。停用清空 `nextRunAt`，仍可手动执行。已启用任务从每次执行完成时重新计时，包括手动执行和已记录的失败。服务停机期间错过多个周期，恢复后只执行一次。
- 每个实例每秒最多领取一项到期任务，使用 MySQL 8 的 `FOR UPDATE SKIP LOCKED`。同一事务持有任务行锁直到结果、历史、下次时间和审计一起提交。定时执行的审计账号为 `scheduler`，`actorId` 为 `"0"`。手动执行和设置记录实际操作人。
- 设置和每次执行都会递增版本。手动执行加锁后核对版本，并发提交同一版本只有一次可成功。版本过期返回 409，刷新列表后再操作。非法输入返回 400。审计或持久化失败会回滚整次变更，到期任务随后可重试。该机制保证同一轮只提交一次，回滚后只读查询可能再次运行。
- 页面通过刷新读取最新结果。演示模式只在内存中保存设置，手动执行统计演示账号，`nextRunAt` 始终为空，无自动调度。历史不自动清理。回滚前停止调度实例，`000014_tasks.down.sql` 会删除任务、历史、菜单和授权，保留操作日志。

## 验证

在 `server` 运行 `go test -count=1 -run '^TestTask' ./service`，使用 SQL 模拟验证调度、空轮询、查询失败、审计回滚和过期版本。实际锁竞争需在共享同一测试库的多个 API 实例上验证。

在项目根目录运行 `node scripts/tasks.test.mjs`。需预先准备已迁移的独立测试服务，设置 `STARTER_API`（含 `/api/v1`）、`ADMIN_PASSWORD`、`STARTER_TEST_DB=disposable`，确保任务初始停用。脚本会创建测试成员，检查越权、严格输入、同版本并发手动执行、真实自动执行及审计，最后停用任务并恢复原间隔。测试账号、历史和日志留在一次性测试库中。
