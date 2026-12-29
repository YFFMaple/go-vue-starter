# 权限控制台

使用 Node.js 22.12+ 和 pnpm 10。在 web 目录执行 `npx --yes pnpm@10 install --frozen-lockfile`，再执行 `npx --yes pnpm@10 dev`。使用终端显示的前端地址和后端已配置的账号登录。

开发代理将 `/api/v1` 转发至 `http://127.0.0.1:8080`，保留请求 Host。生产部署请将 `dist` 发布到静态站点，配置同源 API 反向代理及 SPA 路由回退至 `index.html`。访问令牌仅保存在内存中，页面重载时使用服务端 Cookie 恢复会话。

运行 `npx --yes pnpm@10 format:check`、`npx --yes pnpm@10 typecheck`、`npx --yes pnpm@10 test` 和 `npx --yes pnpm@10 build` 检查格式、类型、测试及构建。测试使用隔离的模拟请求。

分页列表使用 `useList<T>(url, filters)` 和 `ListTable`。需要调整每页条数时加 `resizable`，切换后保留已提交的条件并回到第一页。失败时点击“重试”会重新请求原页。查询调用 `filter()` 保存条件并回第一页，刷新调用 `refresh()` 保留已提交的条件，导出复用 `keyword` 和 `applied`。页面按需导入 `vPermission` 指令。
