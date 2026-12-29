# Go Vue Starter

前后端分离管理模板，提供账号、组织、权限、会话、审计、数据字典、系统参数和文件管理接口。后端使用 Gin、GORM、MySQL 8.4、Casbin 和 JWT。前端使用 Vue 3、TypeScript、Pinia、Element Plus 和 Axios。

[本地开发](#本地开发) · [接口索引](doc/api.md) · [集成测试](#验证)

## 工程结构

`web` 和 `server` 有独立的依赖清单、启动入口和 Docker 构建上下文。Go 只提供 API，前端开发时由 Vite 代理 `/api/v1`，部署时由 [Nginx](web/nginx/default.conf) 代理。Compose 只给迁移容器只读挂载 [SQL 目录](doc/sql/mysql/migration)。

| 后端目录 | 职责 |
| --- | --- |
| [config](server/config) | 加载配置、读取环境变量 |
| [cmd/server](server/cmd/server)、[bootstrap](server/bootstrap) | 启动服务、连接数据库、执行迁移和初始化 |
| [router](server/router)、[middleware](server/middleware) | 装配路由、验证登录状态 |
| [controller](server/controller) | 解析 HTTP 请求、校验输入、输出统一响应 |
| [service](server/service) | 登录与会话、业务规则、授权及事务编排 |
| [repository](server/repository) | GORM 查询、数据范围过滤、事务和锁 |
| [model](server/model) | 用户、角色、会话模型和权限范围合并规则 |

以用户列表为例，从 [用户控制器](server/controller/user_controller.go) 进入 [用户服务](server/service/user_service.go)，根据操作者权限确定查询范围，由 [用户仓储](server/repository/user_repository.go) 在数据库分页前过滤数据。用户与角色共用同一授权事务，写入前加锁并重新读取权限。

[application.yaml](server/config/application.yaml) 的默认值随程序编译。运行时可通过 `APP_CONFIG` 指定覆盖文件，`HTTP_ADDR`、`COOKIE_SECURE` 优先级最高。数据库连接、签名密钥和初始密码只从环境变量读取。前端启动前可单独设置 `$env:API_PROXY_TARGET = 'http://127.0.0.1:8090'`，默认代理到 `http://127.0.0.1:8080`。

## 无数据库预览

在 `web` 目录安装依赖后运行 `pnpm demo`，打开 `http://127.0.0.1:5197`，演示账号为 `admin`，密码为 `demo1234`。预览仅监听本机，使用独立的内存数据，重启后清空。请勿输入真实密码。`pnpm dev` 和生产构建均使用真实 API。

右上角齿轮可切换左侧栏、顶部栏，以及浅色、夜间、跟随系统三种外观。偏好保存在当前浏览器。选择左侧栏后，用左上角按钮收起或展开。窗口宽度不超过 720px 时，左侧栏以抽屉打开，选择页面后自动关闭。顶部栏在各宽度下均保持顶部导航。

## 管理员分配权限

1. 在「菜单管理」调整页面所属目录、名称和顺序。有查看角色权限时，每个页面下方会列出可访问的角色。移动菜单不会更改授权。
2. 在「角色管理」输入名称，按目录勾选页面。角色编码由前端自动生成。目录全选仅勾选可查看页面，导出需要单独勾选。首次勾选用户管理默认仅查看本人，查看全部用户需要单独选择。取消勾选再选会恢复默认范围。
3. 在「用户管理 → 分配角色」按权限摘要选择一个或多个角色。多个角色的授权合并生效。

## 模块菜单

已有数据库在启动新版 API 前执行 `migrate`，升级到版本 16。默认「系统管理」包含用户、角色、菜单、部门、岗位、字典、参数、文件和站内通知，「系统监控」包含操作日志、在线会话、登录日志和定时任务。管理员可在 `/menus` 新建一级目录，修改名称和排序，移动二级页面或删除空目录。排序值从小到大，同值按编号排列。保存后当前导航立即更新，其他会话刷新页面后生效。

`GET /api/v1/auth/me` 只返回有权访问的页面和对应目录。`GET /api/v1/menus` 返回包含空目录的管理树。`POST /api/v1/menus` 创建目录，`PUT /api/v1/menus/:id` 提交名称、排序、父目录和当前版本，`DELETE /api/v1/menus/:id?version=...` 删除空目录。配置读取和维护分别需要 `system:menu:list` 和 `system:menu:manage`，默认仅管理员拥有。并发更新返回 409，重新加载后再编辑。

新增页面时，在增量 SQL 中注册权限并授权，写入 `sys_menu` 的 `parent_id`、`title`、`sort_order`、`path` 和 `permission`。在[前端路由](web/src/router/index.ts)注册相同路径、权限、图标和组件，同步[无库演示](web/demo.ts)。菜单编辑器只调整已注册页面的展示和归属，接口独立校验权限。

### 搜索模块

点击顶栏的搜索框或放大镜，也可按 `Ctrl+K` 或 `⌘K`。空输入或只有空格时不显示下拉列表。直接在顶栏输入目录名、菜单名或路径，下拉结果按匹配度排序。支持按顺序跳字（如“角管”）、空格分词（如“监控 日志”），忽略英文大小写。用方向键选择，回车进入，Esc 收起。搜索只使用当前已授权的导航树。业务图标从 `@lucide/vue` 按需导入。

## 部门管理

[部门迁移](doc/sql/mysql/migration/000006_department.up.sql) 保留已有用户的原授权，初始 `departmentId` 为 `null`。应用部门迁移后，在「部门管理」维护组织树，在「用户管理」选择部门或调整归属。三项权限默认仅内置管理员持有。

| 方法与路径（前缀 `/api/v1`） | 权限 | 用法 |
|---|---|---|
| `GET /departments` | `system:department:list` | 返回多级树，同层按 `sortOrder`、`id` 排序 |
| `POST /departments` | `system:department:manage` | 提交 `{"name":"研发部","parentId":null,"sortOrder":10}`，返回创建的部门 |
| `PUT /departments/:id` | `system:department:manage` | 全量提交名称、上级、顺序与当前 `version`，返回更新后的部门。上级为空表示顶级 |
| `DELETE /departments/:id?version=1` | `system:department:manage` | 仅能删除无子部门且无用户的部门 |
| `PUT /users/:id/department` | `system:user:department` | 提交 `{"departmentId":"12"}` 调入或转移，一人最多归属一个部门 |
| `DELETE /users/:id/department` | `system:user:department` | 移出部门，保留用户与角色 |

ID 使用字符串。同级重名和版本冲突返回 409，非法上级、循环移动和删除非空部门返回 400。部门变更与审计在同一事务提交。回滚第六次迁移会删除部门和归属关系。

`GET /users?departmentId=12` 与 `POST /users/export` 的 `{"departmentId":"12"}` 均按直属部门过滤，支持与 `keyword` 同时使用。筛选在每项操作已有的数据范围内生效，不包含下级部门，也不会根据所属部门自动授权。

## 角色数据范围

[第七次迁移](doc/sql/mysql/migration/000007_scope.up.sql) 保留原有授权。管理员在角色编辑页勾选用户管理后选择范围。无数据库预览可编辑五种范围，实际授权隔离需用真实 API 验证。角色创建与修改提交 `grants`，同一角色内查看与导出范围必须一致。

| `scope` | 可访问的用户 |
|---|---|
| `SELF` | 本人 |
| `DEPT` | 本人所在部门的直属成员 |
| `DEPT_TREE` | 本人所在部门及所有下级成员 |
| `CUSTOM` | 角色 `departmentIds` 指定的直属成员，不含下级 |
| `ALL` | 全部用户，包含尚未分配部门的用户 |

未分配部门时，`DEPT` 和 `DEPT_TREE` 返回空集。多个角色按操作取并集，随后叠加查询条件。例如一个角色可查看全部，另一个角色可查看并导出本部门，最终只能导出本部门。调动、移动部门或撤销角色后，下次请求直接读取最新授权。自定义范围保存示例为 `{"name":"分部主管","code":"division_lead","grants":[{"permission":"system:user:list","scope":"CUSTOM"}],"departmentIds":["12","35"]}`。其他范围不传 `departmentIds`。删除部门前须解除相关角色引用。回滚第七次迁移会撤销新增范围的授权并移除指定部门关联，请先备份。

## 岗位、字典、参数与文件

- [岗位管理](doc/positions.md) 支持多岗位分配和成员查询。岗位与授权角色独立。
- [数据字典和系统参数](doc/settings.md) 提供业务选项和动态参数。敏感凭据继续使用环境变量。
- [文件管理](doc/files.md) 支持本地目录与 S3 兼容存储。默认单文件上限 10 MiB，反向代理为表单预留 1 MiB。

上述模块随迁移 8 至 10 安装。[迁移 12](doc/sql/mysql/migration/000012_module_menus.up.sql) 在菜单管理所属目录中补充部门、岗位和文件入口。用户管理页可调整部门及岗位。回滚版本 12 只移除这三个菜单，继续回滚业务表前需备份数据和文件。

## 密码管理与登录日志

[密码管理与登录日志](doc/account.md) 使用迁移 11。用户点击右上角头像，选择“修改密码”，管理员可在用户列表重置其他用户密码。修改成功后目标账号的所有会话失效。无数据库演示使用固定密码，改密和重置仅在连接真实 API 后可用。演示上传的文件保存在进程内存中，单文件最多 10 MiB，合计最多 40 MiB，请勿上传敏感文件。

## 用户导出

运行 `migrate` 应用[第五次迁移](doc/sql/mysql/migration/000005_user_export.up.sql)。仅内置管理员默认具备 `system:user:export`。在角色权限树的「用户管理」下单独勾选「导出用户」，同一角色的导出和查看范围须一致。多角色按操作分别合并，额外的查看权限不会扩大导出范围。回滚会移除该权限及全部关联授权。

在用户页查询后点击「导出」，包含所有匹配页。`POST /api/v1/users/export` 接收 JSON `{"keyword":""}`，只返回用户名、昵称和状态，前端生成 UTF-8 CSV。单次超过 5000 条时需缩小查询范围。服务端记录操作者和返回数，审计记录不代表文件已在浏览器保存。

## 在线会话

先执行 `migrate` 应用[第四次迁移](doc/sql/mysql/migration/000004_session.up.sql)。管理员可通过「系统监控 → 在线会话」按完整账号查询，或撤销指定登录。列表表示仍然有效的登录会话，不能据此判断用户此刻是否正在浏览网页。演示环境使用内存模拟会话。

- `GET /api/v1/sessions?pageNum=1&pageSize=10&keyword=admin` 需要 `system:session:list`。
- `DELETE /api/v1/sessions/:id` 需要 `system:session:revoke`。当前会话受保护，主动退出请用退出登录。撤销后该会话后续请求认证失败，其他登录不受影响。审计对象为所属用户。

## 操作日志

已有数据库先执行 `migrate` 应用 [第二次迁移](doc/sql/mysql/migration/000002_audit.up.sql)，再启动新版 API。管理员通过 `GET /api/v1/audit-logs?pageNum=1&pageSize=10&keyword=admin` 按操作账号精确查询，结果按编号倒序返回。`system:audit:list` 仅授予内置管理员。

创建用户、启停账号、分配角色、新增和编辑角色、变更菜单、撤销会话时，业务写入与审计记录共用事务。日志保存操作人、时间、操作码、目标编号和摘要，不保存请求体、密码或令牌。失败请求、登录和读取操作不记入此表。回滚第二次迁移会删除该表及其记录。

## 本地开发

准备 Go 1.26.5 或兼容版本、Node 22.12+、pnpm 10 和 MySQL 8.4。使用独立的空库 `starter`，字符集选 `utf8mb4`。请勿对现有业务库执行初始化。

在项目根目录打开 PowerShell 7，设置数据库连接及本次开发使用的密钥。请使用本地账号的 Go MySQL DSN，连接地址后填写 `/starter?parseTime=true`。部署时保留固定密钥，避免每次重启导致登录失效。

```powershell
Set-Location server
$env:MYSQL_DSN = Read-Host 'MySQL DSN' -MaskInput
$env:JWT_SECRET = [Convert]::ToHexString([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))
$env:COOKIE_SECURE = 'false'
$env:ADMIN_PASSWORD = Read-Host 'admin 初始密码，12 到 72 字节' -MaskInput
$dsn = $env:MYSQL_DSN
$env:MYSQL_DSN = "$dsn&multiStatements=true"
go run .\cmd\server migrate
$env:MYSQL_DSN = $dsn
go run .\cmd\server seed
Remove-Item Env:ADMIN_PASSWORD
go run .\cmd\server
```

迁移从 [doc/sql/mysql/migration](doc/sql/mysql/migration) 加载。必须在 `server` 目录执行。初始化命令仅在尚无管理员时创建 `admin`，重复执行不会重置密码。默认接口监听 `127.0.0.1:8080`，可通过 `HTTP_ADDR` 修改。前端开发代理在 [vite.config.ts](web/vite.config.ts) 配置。

另开一个终端，从项目根目录启动前端。

```powershell
Set-Location web
npx --yes pnpm@10.34.10 install --frozen-lockfile
npx --yes pnpm@10.34.10 dev
```

访问 Vite 输出的本地地址，用 `admin` 和刚设置的密码登录。新建用户后可分配“普通成员”角色验证本人数据范围。

## Docker Compose 本地部署

复制 `.env.example` 为 `.env`，用独立随机值填写三项，建议使用至少 32 字节随机数对应的十六进制字符串。执行 `docker compose up -d --build`，访问 `http://127.0.0.1:5180`。MySQL 使用命名卷，结构迁移及首次初始化在服务启动前执行。`docker compose down` 保留数据。此配置面向本机 HTTP 开发，公网环境需配置同源 HTTPS 并启用 `COOKIE_SECURE=true`。

## V1.5 批量写入与通知分页

- 用户角色、角色部门、角色权限和岗位导入统一使用 [query.BatchSize](server/common/query/batch.go)，每批最多写入 500 条。
- [通知列表](server/repository/notice_repository.go) 统计总数时只查询公告表。读取列表时，`query.Paginate` 将当前用户 ID 绑定到 `EXISTS` 表达式，判断每条通知是否已读。

## V1.4 通用服务与开发工具

先备份数据，执行 `migrate` 到版本 16，再启动新版 API。降级会移除任务历史、通知、阅读状态和相关授权。

- [定时任务](doc/tasks.md)随迁移 14 安装。内置管理员可启停账号统计、修改间隔、立即执行和查看历史。默认停用，演示模式只模拟手动执行。
- [站内通知](doc/notices.md)随迁移 15 安装。管理员发布全员通知，默认管理员和普通成员可读，其他角色可在权限树勾选查看权限。每个账号单独记录已读状态。
- [字典选项](doc/settings.md)随迁移 16 增加版本号。服务端使用[本地缓存](server/common/cache)，无需额外进程。
- [岗位 Excel](doc/excel.md)支持下载模板、批量新增和按关键词导出，需连接真实 API。其他模块可复用 [Excel 读写包](server/common/excel)。
- [离线生成器](doc/generator.md)提供编码和名称两字段的 CRUD 起点，输出到独立目录。按生成说明接入路由、权限和迁移，核对业务规则后再应用。

## V1.3 通用组件与个人中心

本版沿用数据库版本 13。点击顶栏头像，可选择个人资料、修改密码或退出登录。个人资料中可修改昵称，登录账号只读。昵称变更会写入操作日志，保存后顶栏立即更新。演示模式的昵称保存在内存中。

面包屑显示授权目录和当前页面。访问第二个页面后，可通过“最近访问”切换页面、关闭单页或关闭其他页面。关闭当前页面会进入相邻页面。撤权后移除对应记录，切换账号或刷新后只保留当前模块。切换页面时重新加载数据，未提交的表单不会缓存。

- 后端使用 [pagination](server/common/pagination) 的 `Query` 和 `Page[T]`。仓储先叠加权限及筛选条件，再调用 [query.Paginate](server/common/query/pagination.go)，投影列和排序由仓储指定。空页保留总数并返回 `records: []`。MySQL 子串搜索使用 [query.Contains](server/common/query/keyword.go)，例如 `db = query.Contains(db, q.Keyword, "name", "code")`。字段名由仓储指定，关键词通过参数绑定，空字符串跳过筛选。是否去除首尾空格由调用方决定。
- 前端 [common/list](web/src/common/list) 提供 `useList<T>(url)` 和内置分页的 `ListTable`。表格列由页面定义，可参考[登录日志](web/src/views/LoginLogs.vue)。
- [FormDialog](web/src/common/dialog/FormDialog.vue) 统一表单提交、错误提示与提交中关闭限制。业务校验和请求由[个人中心](web/src/PersonalCenter.vue)等调用方处理。

## 权限预览与问题定位

先执行 `migrate` 应用[迁移 13](doc/sql/mysql/migration/000013_permission_preview.up.sql)。内置管理员在「用户管理」查看某个账号合并后的权限。查看与导出分别计算，停用账号没有生效权限。角色管理可复制普通角色的授权与指定部门，确认后新建角色，原角色及其成员保持不变。内置管理员不能复制。

遇到服务异常时，页面提示中的请求编号可用于查找后端 JSON 日志。详见[错误说明](doc/errors.md)、[接口索引](doc/api.md)和 [OpenAPI 描述](doc/openapi.json)。

## 权限边界

新增带数据范围的业务操作时，在 [scope.go](server/model/scope.go) 注册允许的范围。仓储调用 [WithDataScope](server/repository/scope.go) 并传入当前操作权限、表别名、所属用户列和部门列。角色校验和 Casbin 共享注册信息。仅配置实际支持的范围，未授权默认查不到记录。

登录后访问令牌有效期 10 分钟。刷新令牌保存在 HttpOnly、SameSite=Strict 的 Cookie 中，7 天内轮换。退出、停用用户、复用旧刷新令牌会撤销相应会话。开发代理保持原始 Host，便于同源检查。登录限流按进程和直连地址计数，部署反向代理时需评估共享限额。

- `sys_permission` 定义操作。`sys_role_permission` 给每个操作指定范围。授予角色前后端都使用字符串 ID。
- `admin` 由迁移写入所有初始权限。内置管理员角色不可编辑，管理员不能操作自己的启停状态或角色。修改授权前锁定管理员角色行，再查操作者当前权限，避免并发撤掉全部管理员。
- 自定义角色可分配查看用户（五种数据范围）、导出用户、查看角色、字典与参数的查看和管理权限。字典和参数的管理权限独立于查看权限，要在页面上编辑需同时勾选两项。用户和角色的管理权限保留给管理员。
- 每次请求读 MySQL 当前授权，按操作合并范围，Casbin 判定范围是否适用。用户查询在计数和分页前通过 SQL 应用数据范围。数据库中没有权限时默认拒绝。导航基于登录资料，权限改变后刷新页面更新导航。

## 验证

在 `server` 下运行 `go test ./...`、`go vet ./...`、`go build ./...`。在 `web` 下运行 `pnpm typecheck`、`pnpm test`、`pnpm build`。

推荐通过 [MySQL 集成测试](server/integration/mysql_test.go) 验收。需要 Node.js、MySQL 8.4 独立测试实例和可在该实例创建、删除临时库及创建触发器的测试账号。在 `server` 下执行以下命令，输入不含数据库名的 Go MySQL DSN，连接地址后保留斜杠 `/`。未设置变量时 Go 会跳过此项。

```powershell
$env:STARTER_TEST_MYSQL = Read-Host '独立测试实例 DSN' -MaskInput
try {
  go test -count=1 -v ./integration
  if ($LASTEXITCODE) { throw '集成测试失败' }
} finally {
  Remove-Item Env:STARTER_TEST_MYSQL
}
```

测试创建随机库，先初始化版本 6 并写入管理员，再升级到最新版本。各组 HTTP 脚本分别启动临时服务，独立计数登录频率。测试还会让审计写入失败以验证事务回滚，再降级到版本 6 并重新升级。退出时删除本次创建的库。已有 C 编译器且启用 CGO 时，可同时使用 `go test -race -count=1 ./...` 检查并发访问。

单独运行 [RBAC 脚本](scripts/rbac.test.mjs) 会创建测试账号和角色，仅在独立临时数据库上运行。先按本地方式启动 API，再从项目根目录执行下面的命令。

```powershell
$env:STARTER_TEST_DB = 'disposable'
$env:ADMIN_PASSWORD = Read-Host '测试库 admin 密码' -MaskInput
node .\scripts\rbac.test.mjs
Remove-Item Env:ADMIN_PASSWORD, Env:STARTER_TEST_DB
```

## 本地质量检查

安装 Go、Node.js 和前端依赖后，在项目根目录使用 PowerShell 7.3 或更高版本运行 `pwsh -File .\scripts\check.ps1`。脚本依次检查 Go 格式、静态分析、OpenAPI 契约、Go 测试和构建，再运行前端及接口测试脚本的格式检查、Vue 类型检查、组件测试和生产构建。任一步失败即停止，不自动改写源码。

未配置 `STARTER_TEST_MYSQL` 时会明确提示跳过真实数据库验收。需要验证迁移与 HTTP 行为时，使用独立测试实例，连接串不含库名。
