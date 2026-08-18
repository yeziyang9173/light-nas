# Light NAS Web UI

当前 Web UI 仍以内嵌 HTML/JavaScript 的形式由 Go 服务端返回。

- `ui.go`：页面、响应式布局和浏览器 API 调用
- 构建时由 `server` 包导入 `webui.IndexHTML`
- 后续可以在这里拆出独立的 Vite/Svelte/React 工程，但不改变 `/api` 合约
