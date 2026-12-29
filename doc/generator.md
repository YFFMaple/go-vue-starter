# V1.4 离线 CRUD 生成器

在 `server` 目录用项目指定的 Go 工具链运行。命令和内嵌模板只依赖标准库，不读取数据库、网络、环境密钥或外部模板，不执行子命令。

```powershell
go run .\cmd\generate -resource product_category -title 商品分类 -migration 000020
```

成功后打印 `_generated_product_category\README.md`。先阅读这份接线说明。默认目录带下划线，Go 的 `./...` 会跳过未接线的代码。需要单独使用时，在 `server` 构建 `go build -o generate.exe .\cmd\generate`，可将生成器带到其他工作目录运行。

| 参数 | 约束 |
| --- | --- |
| `-resource` | 必填，单数小写 snake_case，最多 32 字节。每段以英文字母开头，其余为小写字母或数字 |
| `-title` | 必填，1–32 个汉字，原样用于菜单、页面和表说明 |
| `-migration` | 必填，1–6 位十进制正整数，左补零到六位。示例编号仅演示格式，合并前按最新迁移选择下一个未占用版本 |
| `-out` | 可选，如 `_review20`。只允许当前目录下的新目录，最多 64 个字母、数字、下划线或连字符，不能以连字符开头 |

不接受路径、SQL、命令或自定义字段表达式。先在内存渲染全套模板并格式化 Go，再独占新建目录。已有文件、目录（包括空目录）或同名链接均拒绝覆盖。写入失败时尝试清理本次新建目录。非零退出时检查标准错误。

## 产物与接入

- `server` 下生成 model、repository、service、controller 四个文件。例中的 `BizProductCategory` 对应单表 `biz_product_category`。编码唯一，沿用 `ValidSettingCode`，名称去除首尾空白后必填，均最多 64 个字符。ID 在 JSON 中为字符串。列表按 ID 倒序，通过 `query.Contains` 按编码或名称筛选，再用 `query.Paginate` 分页。更新和删除复用仓储的 `versionResult`，版本不匹配时返回冲突，数据库错误交由外层授权事务处理。
- `web/src` 下生成 API 模块和 Vue 单文件页面。`useList`、`ListTable`（内置分页和错误重试）及 `FormDialog` 提供列表、分页与新增编辑弹窗。登录态、错误反馈、样式沿用原项目。
- `doc/sql/mysql/migration` 下生成成对的 up/down SQL。页面 `/biz-product-category` 挂在 `/menus` 所在目录。先确认该页面存在。`biz:product_category:list` 用于查看，`biz:product_category:manage` 用于新增、全量修改和删除。两者默认仅授予 admin，范围为 ALL，不支持部门或本人范围。回滚先清菜单和授权，再删除权限及整张业务表，数据会丢失。
- **只合并三个子目录中的新文件**。生成目录的 README 提供对应的 `Register` 调用和 Vue `pages` 条目。生成器不会扫描目标项目检测重名、自动修改注册点、生成 OpenAPI 或演示数据，也不会执行迁移。合并前核对文件名、Go 符号、迁移号、表、权限和路径。接入后需同步 `server/cmd/openapi`、契约和 `web/demo.ts`。

## 验证

在 `server` 执行 `go test -count=1 ./cmd/generate` 和 `go vet ./cmd/generate`。要验证产物，在独立项目副本按生成说明合并并注册，后端执行 `go build ./...`、`go vet ./...`，前端执行 `pnpm typecheck`、`pnpm test`、`pnpm build`。确认构建包含生成页面。仅测试生成器无法验证框架接线。

后续在隔离测试库验收迁移与回滚。检查未授权用户不见菜单且直调返回 403，只读角色不能写入，重复编码及过期版本返回 409。修改和删除使用当前 `version`，成功变更各产生一条审计，审计失败应回滚。另检查窄屏表格滚动、键盘焦点、空态、搜索和最后一页删除。
