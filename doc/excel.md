# V1.4 岗位 Excel 导入与导出

在岗位管理页下载模板，填写后选择「导入新增」。整批只新增岗位，不修改已有岗位、成员或授权。导出使用最近一次查询生效的关键词，覆盖全部匹配页。演示模式提示需连接真实 API。

## 工作簿

仅接收单工作表、未加密的 `.xlsx`，文件上限 2 MiB，ZIP 最多 256 项，累计解压上限 16 MiB。模板第 1 行按下表顺序填写表头，最多再填 5000 行，空行跳过但占用行号。请删除模板列外的单元格及多余工作表，公式须先粘贴为值。仅表头的文件不能导入。

| 岗位编码 | 岗位名称 | 排序 |
| --- | --- | --- |
| qa_01 | 质量工程师 | 10 |

三列必填，去除首尾空白。编码为 1 至 64 位英文字母、数字、下划线或短横线。纯数字编码请设为文本以保留前导零。名称最多 64 个字符且不能包含控制字符。排序填写 0 至 9999 的十进制整数。首个业务错误返回工作表行号。编码和名称分别按小写值检查文件内重复，最终以数据库唯一索引为准。导出用文本单元格保留 `=`、`+`、`-`、`@` 等开头的字面值。

## HTTP 接口

统一使用 `/api/v1` 前缀和 Bearer 认证。沿用迁移 8 的岗位权限，无新增授权或表结构。

| 请求 | 权限 | 成功结果 |
| --- | --- | --- |
| `GET /positions/template` | `system:position:manage` | `positions-template.xlsx`，仅表头 |
| `POST /positions/import` | `system:position:manage` | `multipart/form-data` 仅一个 `file` 文件，JSON 的 `data.imported` 为新增数量 |
| `GET /positions/export?keyword=qa` | `system:position:list` | `positions.xlsx`，关键词可省略，最多 64 字符，按排序及编号升序，空结果仅表头 |

下载响应为 `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet` 附件。错误返回项目统一 JSON，含 `errorCode` 与对应 `X-Request-ID` 的 `requestId`。格式、表内重复和业务校验失败返回 400 `VALIDATION_ERROR`，导出超过 5000 条返回 400 `EXPORT_LIMIT`，无权限为 403 `FORBIDDEN`，已有编码或名称冲突为 409 `CONFLICT`，上传文件过大为 413 `FILE_TOO_LARGE`。

导入在授权事务内每 500 条一批写入，初始版本为 1。任一批或审计失败均整批回滚。导入、导出成功各记录一次审计，使用相应权限码和操作人编号，摘要仅含操作和条数。模板下载不写审计。

## 复用与验证

`server/common/excel` 的 `Write` 接收表头及等宽字符串行，传空记录即可生成模板。`Read` 返回带原始行号的 `Row`，缺失的末尾列补空字符串。业务层负责字段转换、模型校验、去重和事务审计。通用包不执行公式。

在 `server` 运行 `go test ./common/excel ./service -run 'Excel|Workbook|RoundTrip|ArchiveLimits'`。HTTP 验收使用独立测试库及临时服务，在项目根目录设置 `STARTER_TEST_DB=disposable`、以 `/api/v1` 结尾的 `STARTER_API` 和 `ADMIN_PASSWORD` 后运行 `node scripts\excel.test.mjs`。脚本创建测试用户和岗位，校验越权拒绝、下载、错误响应、回导、冲突回滚与审计。
