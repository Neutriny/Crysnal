# AGENTS.md

Crysnal —— Minecraft 服务器管理面板。Go 后端 + Vue 3 SPA，单仓库。

## 目录

- `main.go`：入口。业务代码放在 `internal/<domain>/`。
- `web/`：前端（Vue 3 + TS + Vite + Pinia + Vue Router），产物由 Go `embed` 提供。

## 命令

- 后端：`go build ./...`、`go test ./...`、`go vet ./...`、`gofmt -l .`
- 前端（`web/` 下）：`pnpm install`、`pnpm dev`、`pnpm build`、`pnpm format`
- 包管理器只用 pnpm。

## 后端约定

- 优先使用标准库。
- 不得调用依赖 CGO 的库。整个项目要求能在 `CGO_ENABLED=0` 的条件下编译通过并顺利运行。

## 前端约定

- 路由组件存放在`web/views`目录下，使用大驼峰命名，以“View”结尾。
- 可复用组件在`web/components`目录，同样使用大驼峰命名。

## 通用

- 遵循 `.editorconfig`：Go 用 tab，其余用 2 空格，LF 换行。
