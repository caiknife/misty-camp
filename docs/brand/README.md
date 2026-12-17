# Misty · App Icon System — Misty Camp

**One mist. Three lights.**

Misty Camp（BandCamp 下载器）沿用 Misty View（图片查看器）与 Misty Hub（音乐曲库）的同一套
午夜雾面剪影：沉静的深色 squircle、柔化的雾带、细薄的玻璃边光，以及右上角同一颗四角微光。
新的成员用「营帐 + 营火」作为中央焦点，并用第三种光色与两位前辈区分。

![Misty icon family](misty-icon-family.png)

| | Misty View | Misty Hub | Misty Camp |
|---|---|---|---|
| 核心隐喻 | 镜头 / 光圈（Aperture） | 黑胶唱片 / 均衡器（Record） | 交叉帐杆营帐 / 营火（Campfire） |
| 光色 | Glacier Blue · 冰川蓝 | Dawn Coral · 晨霞珊瑚 | Firefly Gold · 萤火金 |
| 气质 | 清冷、专注、通透 | 温暖、收藏、夜晚的收音机 | 深夜营地的一盏萤火 |
| 品牌签名 | 右上四角星 | 右上四角星 | 右上四角星（萤火金） |

## 文件

| 文件 | 说明 |
|---|---|
| `misty-camp-icon.svg` / `.png` | Misty Camp 1024 px 矢量源 / 透明 PNG |
| `misty-icon-family.svg` / `.png` | 三枚图标的家族展示板（1800 × 1100） |
| `misty-camp-icon-sizes.png` | 256 / 128 / 64 / 32 / 16 px 可读性检查 |
| `misty-view-icon.png`、`misty-hub-icon.png` | 家族展示用的既有图标（来自 `misty-hub/docs/brand`） |
| `LUCIDE-LICENSE.txt` | 帐篷路径的 Lucide Attribution / ISC License |

生产文件已同步到工程：

- `build/appicon.png`（1024 PNG）、`build/darwin/icons.icns`、`build/windows/icon.ico`
- `build/appicon.icon/`（Icon Composer 图层源：`Assets/misty-camp-icon.png` + `icon.json`）
- 本机没有 `actool`，`.app` 通过 `icons.icns` 提供图标；`Info.plist` 已移除
  `CFBundleIconName`，避免引用并不存在的 `Assets.car`。

## 设计规格

- **画布**：1024 × 1024，透明圆角外区域，带柔和投影。
- **squircle**：824 × 824，圆角 186，四周 100 px 安全留白（与 View / Hub 完全一致）。
- **家族 DNA**：同一组雾带曲线、同一颗右上四角星（`translate(760 294)`，同一轮廓）、
  同一条玻璃边光，只更改色温与中央图形。
- **Misty Camp**：
  - 营地徽章：`r = 266` 的深色圆盘 + 薄荷色边光，`r = 228` 的圆点绣线环（营地布章的缝线）。
  - 营帐：交叉帐杆的 A 字营帐，帐杆与地线加粗到 29 px，薄荷渐变描边。
  - 营火：帐门中间的萤火金火焰，`#FFFAD2 → #FFE27A → #F4B765` 渐变 + 奶白内焰。
  - 右上四角星改用萤火金，与帐中营火呼应。

### 色板

| Token | Hex | 用法 |
|---|---|---|
| Midnight Pines | `#071518` | 最深的夜林底色 |
| Spruce | `#3E6F62` | 左上角背景、雾面 |
| Pine | `#1B3D3A` | 背景中段 |
| Aurora Mint | `#CCFFE0` | 营帐描边、边光、缝线 |
| Firefly Gold | `#FFE27A` | 营火、四角星 |
| Cream | `#FFFBDF` | 火焰内芯、高光 |

### 使用

- 只使用整张图标，不单独裁切或添加外框。
- 不更改家族相对色温、圆角、右上星位置与雾带曲线。
- 小尺寸（16 px）以形状识别为主； Glacier 蓝 / 晨霞珊瑚 / 萤火金负责快速区分三款应用。
- 需要矢量输出时以 SVG 为源，不要从低分辨率 PNG 放大。

## Attribution

帐篷的交叉帐杆 / 地线几何来自 Lucide 的 `tent` 图标（ISC License），经过缩放、重新上色，
并与原创营火、圆形营地徽章组合。许可证原文见 `LUCIDE-LICENSE.txt`。
