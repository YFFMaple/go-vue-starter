# 文件管理后端

在 `server` 目录执行 `go run .\cmd\server migrate` 应用 `000010_file`。在 `controller.Register` 的 `handle` 定义之后调用一次 `registerFiles(api, handle)`。启动入口为受认证的路由组注入文件服务。默认仅内置管理员拥有四项 `ALL` 权限，普通成员返回 403，未登录返回 401。文件没有公开 URL。

## 接口

以下路径相对于 `/api/v1`，请求携带 `Authorization: Bearer <accessToken>`。

| 请求 | 权限 | 输入与响应 |
| --- | --- | --- |
| `POST /files` | `system:file:upload` | `multipart/form-data` 中仅一个非空 `file`，返回文件元数据 |
| `GET /files?pageNum=1&pageSize=20&keyword=报告` | `system:file:list` | 文件名包含关键词，按 ID 倒序，单页最多 100 条，返回 `records`、`total`、`pageNum`、`pageSize` |
| `GET /files/:id/download` | `system:file:download` | 返回二进制附件，禁止缓存和 MIME 嗅探 |
| `DELETE /files/:id` | `system:file:delete` | 成功返回 `data: null`，再次访问返回 404 |

元数据包括字符串 `id`、`uploaderId`，原始 `name`、字节数 `size` 和 `createdAt`。原名最多 255 个 UTF-8 字节，禁止路径、控制字符、首尾空白、尾点和保留设备名。非法输入返回 400，文件超限返回 413。允许同名文件，实际存储键为随机 UUID。

## 配置和存储

- `FILE_MAX_BYTES` 默认 10485760，范围 1 到 67108864。每个并发上传在内存中缓冲，按并发量预留内存。请求体另留 64 KiB 表单空间，同步配置反向代理大小限制及超时。
- 默认 `FILE_DRIVER=local`，`FILE_DIR` 默认为工作目录下的 `data\files`。使用专用私有目录，容器需挂载 UID 65532 可写的持久卷，多实例需共享存储。
- 设置 `FILE_DRIVER=s3` 时必须提供 `FILE_S3_ENDPOINT`（含协议的服务地址）、`FILE_S3_REGION`、`FILE_S3_BUCKET`、`FILE_S3_ACCESS_KEY`、`FILE_S3_SECRET_KEY`。使用 AWS SDK for Go v2、路径式寻址和签名请求。生产环境使用 HTTPS，预建私有桶，仅授予对象读写删除权限。开启版本控制时另行设置历史版本生命周期。密钥由环境注入。
- 自定义存储实现 `service.FileStorage` 的 `Put`、`Open`、幂等 `Delete`，在 `router.New` 装配。所有实例使用同一存储配置。切换目录、桶或驱动前停写并按原键迁移对象。

## Docker Compose 部署

配置项目要求的 `DB_PASSWORD`、`ADMIN_PASSWORD` 和 `JWT_SECRET` 后，在项目根目录执行 `docker compose up -d --build`。仅 `server` 服务挂载命名卷 `file-data` 到 `/app/server/data`。首次挂载空卷时 Docker 从镜像复制 `files` 子目录及其权限，运行用户 `65532:65532` 可以读写该目录，权限为 `0700`。已有卷不会重新初始化，恢复备份时需保留子目录的属主和权限。

Compose 固定 `FILE_DIR=/app/server/data/files`，其余变量沿用上节默认值。默认本地上传在重建容器和普通 `docker compose down` 后保留。`docker compose down -v` 会删除文件卷和数据库卷，请同时备份两者。默认本地上传目录已从 Git 和后端构建上下文排除。

切换 S3 时将 `FILE_DRIVER` 设为 `s3` 并注入五个 `FILE_S3_*` 变量，五项均无默认值。运行镜像安装 `ca-certificates` 以校验公共 HTTPS 证书，使用私有 CA 时还需单独配置信任链。S3 模式下对象写入桶，命名卷仍保留。

Web 容器的 Nginx 仅在 `location = /api/v1/files` 中设置 `client_max_body_size 11m`，为默认最大 10 MiB 的文件和 `multipart/form-data` 表单开销留出空间。其他路径沿用 Nginx 默认的 1 MiB 请求体上限。

## 一致性和审计

上传先校验权限，再登记不可见的 `pending` 记录。对象写入后重新授权，将状态改为 `ready` 并在同一数据库事务中写审计。失败时只回收仍未发布的对象。下载取得共享锁并打开对象，审计提交后才发送内容，日志表示已授权下载，无法确认客户端收完。删除加排他锁，状态变为 `removed` 和审计同时提交，提交后清理对象。列表只读 `ready`，不写日志。审计只含操作者、操作码、目标编号、时间及固定摘要。

每分钟重试清理已删除对象及超过一小时的未完成上传，每批最多 100 条。清理失败保留记录并写服务日志。回滚前停止服务，备份元数据与对象。`000010_file.down.sql` 删除文件表和对应授权，保留既有审计，不会删除存储中的对象。

## 验证

在 `server` 执行 `go test ./...`、`go vet ./...`、`go build ./...`。测试使用模拟 SQL 和本机 HTTP 模拟 S3，无需数据库及云端凭据。

真实联调仅在已迁移并初始化的隔离库上执行。设置 `STARTER_API`（例如 `http://127.0.0.1:8080/api/v1`）、`ADMIN_PASSWORD`、`STARTER_TEST_DB=disposable` 后，在项目根目录运行 `node .\scripts\files.test.mjs`。脚本创建普通成员，检查授权拒绝、非法输入、上传、分页、下载字节、删除和审计。测试账号及审计留在隔离库中。
