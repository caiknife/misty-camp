# Misty Camp

Misty Camp 是一个 BandCamp 专辑 / 单曲下载工具：输入 BandCamp 链接，自动解析曲目、下载 MP3 并写入 ID3 标签与专辑封面。

现已从 Wails v2 迁移到 Wails v3，前端使用 Vue 3 + TypeScript。

<img alt="screenshot" src="screenshots/home.png">

<img alt="screenshot" src="screenshots/setting.png">

## 技术栈

- Wails v3（`github.com/wailsapp/wails/v3`）
- Go 1.27
- Vue 3 + TypeScript + Vite
- 仿 Misty View 的 mist / midnight 双主题界面（标题栏、侧栏、状态栏）

## 界面

- **主题**：标题栏按钮在「跟随系统 → 亮色 → 暗色」之间循环，切换后底部 Toast 会提示当前主题；选择保存在 `localStorage` 的 `misty.themeMode`。
- **语言（i18n）**：支持跟随系统，以及简体中文、繁體中文、English、日本語、Français、Deutsch、Español、Italiano、한국어；切换后 Toast 会以新语言显示当前语言，选择保存在 `misty.languageMode`。
- **窗口**：大小、位置与最大化 / 全屏状态会写入系统配置目录下的
  `misty-camp/window_state.json`（macOS 为 `~/Library/Application Support/misty-camp/window_state.json`），
  下次启动自动恢复；`MISTY_CONFIG_DIR` 可临时覆盖该目录。显示器变化后会先把窗口拉回可见区域。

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
