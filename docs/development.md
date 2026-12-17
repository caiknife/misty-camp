# Misty Camp 开发文档

本文面向开发者，记录 Misty Camp 的技术栈、代码结构、运行方式与实现细节。日常使用请查看[使用说明（简体中文）](i18n/README.zh-Hans.md)（[English](../README.md)），其他语言版本见[文档索引](README.md)。

## 项目概览

Misty Camp 是一个 BandCamp 专辑 / 单曲下载工具：输入 BandCamp 页面链接，自动解析曲目、并发下载 MP3，并写入 ID3v2 标签与专辑封面。

项目已从 Wails v2 迁移到 Wails v3，前端使用 Vue 3 + TypeScript + Vite。

![Misty Camp 下载页面](screenshots/home.png)

![Misty Camp 设置页面](screenshots/setting.png)

## 技术栈

- Wails v3（`github.com/wailsapp/wails/v3` v3.1.0）
- Go 1.27
- Vue 3 + TypeScript + Vite
- `github.com/PuerkitoBio/goquery`：解析 BandCamp 页面
- `github.com/go-resty/resty/v2`：页面、封面与音频 HTTP 请求
- `github.com/bogem/id3v2/v2`：写入 MP3 的 ID3v2 标签
- 仿 Misty View 的 mist / midnight 双主题界面（标题栏、侧栏、状态栏）

## 目录结构

```text
.
├── main.go                  # Wails v3 入口、嵌入前端资源、窗口选项
├── version.go               # 从嵌入的 build/config.yml 读取版本号
├── window_state.go          # 窗口几何状态保存、恢复与多屏适配
├── backend/
│   ├── enums/               # 下载 / 错误事件名
│   ├── services/            # 链接校验、页面解析、下载任务、封面缓存、绑定服务
│   ├── storages/            # pref.json 的共享锁与原子读写
│   └── types/               # Preference、Message 等类型
├── frontend/
│   ├── bindings/            # Wails 自动生成的 TS 绑定
│   └── src/
│       ├── layout.vue       # 标题栏 / 侧栏 / 状态栏 / Toast
│       ├── pages/           # 下载页与设置页
│       ├── components/      # Header / Menu / AppIcon / UpdateDialog
│       ├── lib/             # theme / toast / downloads / preferences / errors / updates
│       ├── i18n/            # 9 种语言的 locales.json
│       └── styles.css       # 主题变量与公共样式
├── docs/
│   ├── README.md            # 文档索引
│   ├── development.md       # 本文件
│   ├── i18n/                # 九种语言的 README 使用说明
│   ├── screenshots/         # 界面截图
│   └── brand/               # 品牌规范与图标资源
└── build/                   # Wails 各平台构建资源
```

## 界面实现

- **主题**：标题栏按钮在「跟随系统 → 亮色 → 暗色」之间循环，切换后底部 Toast 会提示当前主题；选择保存在 `localStorage` 的 `misty.themeMode`。`frontend/index.html` 在首屏渲染前应用主题，避免闪烁。
- **语言（i18n）**：支持跟随系统，以及简体中文、繁體中文、English、日本語、Français、Deutsch、Español、Italiano、한국어；切换后 Toast 会以新语言显示当前语言，选择保存在 `misty.languageMode`。所有文案集中在 `frontend/src/i18n/locales.json`。
- **下载完成提示**：下载成功后底部提示显示「下载成功」、打开下载目录按钮与 10 秒倒计时；首页的当前下载路径卡片也提供打开目录按钮。
- **Toast**：`frontend/src/lib/toast.ts` 支持 tone、duration、action 与逐秒倒计时；新提示出现或关闭时会清理旧计时器。
- **下载日志**：`frontend/src/lib/downloads.ts` 中的 `downloadLogs` 只在当前会话内存中保存；后端返回的已知中文日志文案会在显示时本地化。
- **窗口**：大小、位置与最大化 / 全屏状态会写入系统配置目录下的 `misty-camp/window_state.json`（macOS 为 `~/Library/Application Support/misty-camp/window_state.json`），下次启动自动恢复；`MISTY_CONFIG_DIR` 可临时覆盖该目录。显示器变化后会先把窗口拉回可见区域。

## 后端实现

### 模块职责

| 文件 | 职责 |
| --- | --- |
| `backend/services/link.go` | 使用 `net/url` 校验协议、主机、子域名和路径；区分专辑与单曲链接 |
| `backend/services/fetch.go` | 请求页面，结合 DOM 与 `data-tralbum` JSON 生成下载条目；去重并跳过空链接 |
| `backend/services/task.go` | 创建 HTTP 客户端、并发调度下载、流式写盘、写 ID3v2 标签、错误汇总 |
| `backend/services/cover_cache.go` | 按封面 URL 做 single-flight 缓存，同专辑只请求一次封面 |
| `backend/services/download.go` | `DownloadService` 绑定：开始下载、单任务互斥、打开下载目录 |
| `backend/services/update.go` | 自动更新：平台识别、GitHub Releases provider、资源匹配、SHA-256 与 `UpdateService` 绑定 |
| `backend/services/preference.go` | `PreferenceService` 绑定：读取、保存、恢复默认、选择目录 |
| `backend/services/download_item.go` | 文件名校验、Windows 保留名处理、安全路径拼接 |
| `backend/services/events.go` | 通过 `application.Event.Emit` 发送下载日志 / 错误事件 |
| `backend/storages/` | `pref.json` 的加载、损坏回退、共享锁与原子替换 |
| `backend/types/` | `Preference` 归一化、`Message` JSON 载荷 |

### 请求与下载流程

1. `NewTask` 校验并规范化链接，读取一次偏好快照，创建带超时、重试、User-Agent 与代理设置的 `resty.Client`。
2. `fetchDownloadItems` 发出「解析」事件，抓取 BandCamp 页面（30 秒上下文超时、8 MiB 响应体上限），从 DOM 读取标题、艺人、封面、专辑名，并从 `script[data-tralbum]` 的 JSON 读取曲目列表。
3. 按 `maxDownloads` 创建 worker（限制在 1–10）。每个 worker 执行 `downloadFile`：校验目标路径 → 创建目录 → 跳过已有非空文件 → 通过临时文件下载 → 写入标签 / 封面 → 原子重命名。
4. 单条失败不会中断其他曲目；全部完成后按结果返回 `ErrDownloadFailed` 或 `ErrPartialDownloadFailed`。`DownloadService.StartDownload` 同一时间只允许一个任务运行。
5. 音频下载使用 resty 的流式输出，不会把整首 MP3 读入内存；下载和封面请求失败时会清理 `.misty-download-*.part` 临时文件。

### 可靠的下载细节

- 页面抓取：30 秒上下文超时，响应体上限 8 MiB。
- 下载 / 封面请求：5 分钟超时；网络错误、429、5xx 自动重试 2 次。
- 临时文件：`.misty-download-*.part`，完成标签写入后改名为最终 `.mp3`；失败或中断不会留下会被误判为完成的文件。
- 同名文件：目标路径已存在且大小大于 0 时跳过，并发出「文件已存在」日志；零字节文件会被清理后重新下载。
- 路径安全：元数据里的 `..`、路径分隔符、控制字符与 Windows 保留名都会被清理；额外使用 `safeJoin` 确保目标始终位于下载目录内。
- ID3 标签：标题、艺人、专辑、曲目序号 `TRCK` 与 Front Cover 封面；优先使用响应的 Content-Type 作为封面 MIME。
- 代理：支持 HTTP / HTTPS / SOCKS5，格式为 `协议://地址:端口`；启动任务前会校验代理 URL。

### 自动更新

- 版本号由 `version.go` 从嵌入的 `build/config.yml` 读取，和发布工作流写入的版本保持一致。
- 使用 Wails v3 的 `app.Updater` 与 GitHub Releases provider（仓库 `caiknife/misty-camp`），通过 `updater.WindowNone` 关闭框架默认窗口并由应用自己的 `update-dialog.vue` 展示流程。
- 前端 `frontend/src/lib/updates.ts` 在启动后自动调用 `UpdateService.CheckForUpdate()`；设置页的「软件更新」也可以手动检查。发现新版本后，用户确认才会下载，完成后点击「重启并更新」由 helper 替换程序并重启。
- 按平台匹配发布资源：macOS 选 `*_mac_arm64.tar.gz` / `*_mac_intel.tar.gz`，Windows 选 `*_windows_arm64.zip` / `*_windows_x64.zip`，Linux 选 `*_linux_arm64.AppImage` / `*_linux_x64.AppImage`。
- 每条发布工作流都会为当前平台生成 `SHA256SUMS_<platform>`（例如 `SHA256SUMS_mac_arm64`），并作为 GitHub provider 的 `ChecksumAsset`；下载后按其中的 SHA-256 摘要校验。
- 下载与校验进度通过 `wails:updater:download-progress`、`verifying`、`installing` 等事件更新界面。
- Linux 的自动更新只对 AppImage 版本启用（通过 `$APPIMAGE` 判断）；`.deb`、`.rpm` 与 Arch 包应通过发行版包管理器更新。

### 事件

Wails v3 通过 `application.RegisterEvent[string]` 注册事件，前端使用 `@wailsio/runtime` 的 `Events.On` 订阅；事件名来自 `frontend/bindings/events`。

- `download`：正常下载日志
- `errors`：下载错误

## 数据文件

| 文件 | 内容 |
| --- | --- |
| `~/.misty/pref.json` | 下载路径、最大并发数、代理开关与代理地址 |
| `os.UserConfigDir()/misty-camp/window_state.json` | 窗口位置、大小、最大化 / 全屏状态；macOS 为 `~/Library/Application Support/misty-camp/window_state.json` |

`pref.json` 的字段会被 `Preference.Normalize` 归一化：空路径回退默认目录，`maxDownloads` 限制在 1–10，代理地址去除首尾空白。写文件使用同目录临时文件加原子重命名，通过 `NewPreferenceStorage` 获取的共享实例使用同一把锁；文件缺失或损坏时回退到默认配置。

下载日志只在当前运行期间保存在内存中，退出应用后清空。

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

### 测试与检查

```bash
go test ./...
go test -race ./backend/...
go vet ./...
cd frontend && npm run typecheck
```

后端测试覆盖链接校验、页面解析、文件名校验、封面缓存、HTTP 重试、并发 worker、下载互斥、更新平台映射与资源匹配、偏好存储与窗口状态等。前端当前以 TypeScript 类型检查和生产构建作为验证。

## 发布

GitHub Actions（`.github/workflows/release-macos.yml`、`.github/workflows/release-windows.yml`、`.github/workflows/release-linux.yml`）在推送形如 `v1.0.0` 的标签时生成各平台产物并上传到 GitHub Release：

- **macOS**（Intel / Apple Silicon）：`Misty_Camp_Portable_<version>_mac_*.tar.gz`
- **Windows**（x64 / ARM64）：`Misty_Camp_Portable_<version>_windows_*.zip`
- **Linux**（x64 / ARM64）：在 Ubuntu 24.04（x64 使用 `ubuntu-24.04`，ARM64 使用 `ubuntu-24.04-arm`）安装 GTK4 / WebKitGTK 6.0 开发依赖后运行 `wails3 task package`，输出并上传 `Misty_Camp_<version>_linux_*.AppImage`、`.deb`、`.rpm` 与 `.pkg.tar.zst`。

各工作流还会生成与平台对应的 `SHA256SUMS_<platform>` 校验文件，供应用内自动更新使用。

应用图标与品牌设计见 [docs/brand/README.md](brand/README.md)。
