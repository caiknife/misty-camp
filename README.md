# Misty Camp

Misty Camp 是一个 BandCamp 专辑 / 单曲下载工具：输入 BandCamp 链接，自动解析曲目、下载 MP3 并写入 ID3 标签与专辑封面。

现已从 Wails v2 迁移到 Wails v3，前端使用 Vue 3 + TypeScript。

<img alt="screenshot" src="screenshots/home.png">

<img alt="screenshot" src="screenshots/setting.png">

## 技术栈

- Wails v3（`github.com/wailsapp/wails/v3`）
- Go 1.27
- Vue 3 + TypeScript + Vite
- Element Plus / WindiCSS

## 开发

需要 Go 1.27+、Node.js 22+ 与 Wails v3 CLI：

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

```bash
wails3 task dev       # 开发模式（热重载）
wails3 task build     # 编译前后端，生成 bin/misty-camp
wails3 task package   # 打包当前平台产物，macOS 为 bin/misty-camp.app
wails3 task build:server
wails3 task run:server
```

前端也可以单独检查和构建：

```bash
cd frontend
npm install
npm run typecheck
npm run build
```

Wails v3 的绑定由 `wails3 generate bindings -ts -i`（Taskfile 中为 `wails3 task common:generate:bindings`）生成到
`frontend/bindings/`，Go 服务签名变化后需要重新生成。应用事件通过 `application.RegisterEvent` 注册，
前端从 `@wailsio/runtime` 的 `Events` 订阅，事件名来自 `frontend/bindings/events`。

应用图标与品牌设计见 [docs/brand/README.md](docs/brand/README.md)。
