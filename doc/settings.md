# 数据字典与系统参数

新版 API 需要迁移 16。每个服务实例最多缓存 128 份字典选项，写入后 5 分钟过期，超过 256 项的结果直接返回。每次查询先从数据库核对分类是否启用、分类 ID 和 `options_revision`，命中时省去条目查询与排序。权限、会话和系统参数始终从数据库读取。

新增、编辑、删除条目会在同一事务内递增分类的 `options_revision`，分类编辑用的 `version` 保持独立。离线 SQL 修改条目时也须在同一事务中递增受影响分类的 `options_revision`，否则旧结果可能保留到缓存过期。恢复备份或重建库后应重启 API 清除本地缓存。

应用 `doc/sql/mysql/migration/000009_settings.up.sql` 后，在 `controller.Register` 的 `handle` 定义之后调用 `registerSettings(api, handle)`。所有路径相对已认证的 `/api/v1`。迁移将 `/dictionaries`、`/parameters` 菜单放在 `/menus` 所属目录。回滚会移除菜单、授权、权限及三张业务表，清空字典和参数，保留历史审计。

| 资源 | 查看 | 新增、更新、删除 |
| --- | --- | --- |
| 分类、条目 | `system:dictionary:list` | `system:dictionary:manage` |
| 参数 | `system:parameter:list` | `system:parameter:manage` |

四项权限独立，仅支持 `ALL`，初始仅授予 admin，允许按需授予自定义角色。管理权限不自动授予列表权限。未登录返回 401，缺少权限返回 403。

## 管理接口

| 集合路径 | POST 和 PUT 字段 | 列表顺序 |
| --- | --- | --- |
| `/dictionaries` | `code`、`name`、`enabled`、`sortOrder` | 排序值、ID 升序 |
| `/dictionaries/{dictionaryId}/items` | `label`、`value`、`enabled`、`sortOrder` | 排序值、ID 升序 |
| `/parameters` | `key`、`name`、`type`、`value` | 键升序 |

- GET 集合支持 `pageNum`（默认 1）、`pageSize`（默认 20，最大 100）、`keyword`（最多 64 字符）。按名称和编码、标签和值或名称和键进行子串搜索。`data` 包含 `records`、`total`、`pageNum`、`pageSize`。ID 为十进制字符串。
- POST 集合创建，返回新记录，`version` 从 1 开始。PUT 集合路径追加 `/{id}`，提交完整字段和当前 `version`，返回版本加一的记录。DELETE 集合路径追加 `/{id}?version=当前版本`。条目同时匹配所属分类。删除分类前须清空条目。
- 名称、标签非空且最多 64 字符。`enabled` 必须为布尔值，`sortOrder` 为 0 至 9999 的整数，省略为 0。条目值非空，最多 128 字符，同一分类内区分大小写且唯一。分类编码与参数键各自唯一，最多 64 个字符，以小写英文字母开头，使用小写字母和数字，允许用单个点、下划线或连字符分段。
- 格式或类型无效返回 400。重复键、版本过期、修改不存在的记录、外键冲突返回 409。重新查询后再提交。写入和审计共用授权事务，每次成功写入一条操作日志，仅记录操作者、权限、目标 ID、动作和资源类型等元数据。拒绝和冲突不写日志，审计失败则回滚业务写入。

## 业务读取

登录用户可 GET `/dictionary-options/{code}`，仅返回启用分类下的启用条目，按排序值和 ID 升序排列，如 `[{"label":"正常","value":"active"}]`。分类停用、不存在或无启用条目均返回空数组。

持参数查看权限可 GET `/parameters/{key}`，不存在返回 404。每次直接读数据库，提交后下一次请求即生效。示例请求体为 `{"key":"ui.page_size","name":"默认页大小","type":"integer","value":"20"}`。键和类型创建后固定，修改返回 409。值统一用非空白字符串传输，最多 1024 字符。

| type | 值规则 |
| --- | --- |
| `string` | 普通文本 |
| `integer` | 规范十进制有符号 64 位整数，无前导零、正号或负零 |
| `number` | 有限的十进制浮点数，允许科学计数法 |
| `boolean` | `true` 或 `false` 小写字符串 |

参数仅存放可明文展示的业务配置，不覆盖环境变量、启动配置、认证或授权。接口拦截密码、令牌、密钥、连接配置等常见敏感键名，无法判断任意文本是否含秘密。禁止写入凭据。字典选项对所有登录用户可见。

## 验证

在 `server` 目录运行 `go test ./...`、`go vet ./...`、`go build ./...`。真实集成使用已迁移且无其他并行写入的独立测试库。设置 `STARTER_API`（包含 `/api/v1`）、`ADMIN_PASSWORD`、`STARTER_TEST_DB=disposable`，在项目根目录运行 `node scripts\settings.test.mjs`。脚本创建测试用户、角色和审计记录，验证拒绝、排序、启停、类型边界、并发冲突、审计数量和撤权。仅在可销毁库另行验证审计失败回滚，可临时禁止应用账号写入 `sys_audit_log`，确认创建返回 500 且恢复授权后查不到该记录。
