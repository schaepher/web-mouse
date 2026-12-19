# OpenMouth · 手机鼠标 / 键盘桥

[![tests](https://github.com/schaepher/web-mouse/actions/workflows/tests.yml/badge.svg)](https://github.com/schaepher/web-mouse/actions/workflows/tests.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

把一台连着蓝牙鼠标/键盘的手机，变成 Windows / macOS 的**绝对定位鼠标和键盘**。手机浏览器
打开网页后，移动蓝牙鼠标可移动电脑光标，开启键盘捕获后实体键盘按键会发送到电脑。

服务端使用 Go 编写，托盘由 [MyGo](https://github.com/egoist/mygo) 提供。
前端资源嵌入单个可执行文件，运行时不需要 Python、Node.js 或浏览器插件。

- Go + MyGo 原生托盘，常驻通知区域
- 托盘菜单支持：打开控制页、复制手机地址、监听设置、开机启动、退出
- MyGo 原生设置窗口，可修改监听地址与端口并立即重启服务
- 配置持久化到当前用户配置目录，下次启动自动使用
- 支持 Windows 10/11 与 macOS 11+（Apple Silicon 原生 arm64）
- Windows 使用 Win32，macOS 使用 CoreGraphics，共享同一套 WebSocket 协议
- 开机启动使用当前用户的系统登录项，可在菜单中随时开关
- HTTP 静态页面 + 同端口 WebSocket 实时坐标和键盘事件
- 手机端全屏绝对坐标映射，带自定义光标
- 全屏后自动请求锁定横屏；PWA manifest 声明 `orientation: landscape`
- 左键 / 右键 / 中键、垂直和水平滚轮同步
- 鼠标侧键（后退 X1 / 前进 X2）同步
- 配置页显示后退/前进侧键映射按钮，可直接触发，也会高亮实体侧键状态
- 配置页鼠标事件监视器：显示 `pointerdown/up`、`mousedown/up`、`click`、
  `auxclick`、`contextmenu`、`wheel` 的原始 button/buttons 值
- 断线自动重连：点过「开始控制」后意外断连会弹窗并自动重试
- 重连成功后自动恢复；键盘捕获开关状态会保留并在重连后重新开启
- 触控板模式：单指相对移动光标、单指轻点左键、快速双击发送两次单击、双指轻点右键、双指垂直/水平滑动滚轮、双击第二下长按拖动
- 左右边缘各保留 76px 滚动条，单指上下滑动触发垂直滚轮
- 连接后顶部状态和「配置」栏默认隐藏，触控区域覆盖整个屏幕；打开屏幕键盘时才显示顶部栏
- 配置页集中管理点击同步、键盘、触控板、速度、方向、快捷鼠标键、全屏、屏幕常亮和断开
- 配置页可开关「屏幕常亮」，默认开启，连接期间保持手机屏幕唤醒，设置保存在浏览器本地
- 网页内置屏幕键盘，参考 Windows 11 传统键盘布局
- 屏幕键盘包含功能键、数字、符号、Ctrl/Alt/Win、Caps、Shift、方向键
- 三/四指同时短按可开关屏幕键盘，无需开启触控板模式；键盘上三/四指短按可直接收起；配置页也可手动开关
- 触控板移动速度按钮，只保留 3.5x–8.0x 范围，提供 0.5x 步进十档
- 触控板滚轮方向可切换「自然 / 传统」，垂直和水平滚动都生效，设置保存在浏览器本地
- 单指短按为左键单击；快速双击按两次普通单击发送，不会进入拖动
- 只有双击的第二下按住约 0.4 秒才进入左键拖动，抬起结束
- 顶部独立控制区仅随屏幕键盘出现，鼠标移动区域不放置任何按钮
- 快捷「右键」按钮，兼容只触发 `contextmenu` 的移动浏览器
- **实体键盘捕获**：字母、数字、方向键、F1–F12、修饰键和常用快捷键
- 键盘捕获不弹出软键盘；关闭、失焦或断线时自动释放所有按键
- 同一时间只允许一个控制端，避免多台设备抢光标
- 服务端对输入限流并合并连续鼠标移动，异常客户端不会无限占用 CPU
- 静态资源支持 gzip 与 ETag 缓存
- 页面界面不使用持续动画、过渡、扫描线或背景模糊，减少 GPU 绘制和耗电
- 屏幕常亮优先使用系统 Wake Lock；HTTP 局域网不可用时自动使用带静音音轨的本地循环视频兼容
- 多显示器：映射 Windows 虚拟桌面或 macOS 多显示器全局坐标
- 服务端可执行文件内嵌前端，移动可执行文件后仍可运行（开机启动项需要重新设置）
- 跨站 WebSocket 防护、无遥测

> 灵感来源：[penput](https://docs.rs/crate/penput/latest)。

## 预览

<p>
  <img src="docs/preview-mobile.png" width="320" alt="手机端连接页">
  <img src="docs/preview-connected.png" width="320" alt="手机端已连接预览（旧版截图，当前默认隐藏顶部栏）">
  <img src="docs/preview-config.png" width="320" alt="弹窗配置页">
</p>

> 预览使用测试主机数据，不包含真实局域网地址或用户名。

---

## 快速开始

要求：

- Windows 10 / 11，或 macOS 11+（Apple Silicon / Intel）
- 构建需要 **Go 1.27.3+**（MyGo 的要求）
- 手机和电脑在同一个局域网（Wi-Fi）

### 构建并启动

```powershell
git clone https://github.com/schaepher/web-mouse.git
cd web-mouse
powershell -ExecutionPolicy Bypass -File .\run.ps1
```

也可以双击 `start.bat`；它会在需要时自动构建，然后启动托盘程序。

手动构建：

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1
.\dist\OpenMouth.exe
```

也可以双击 `build.bat`。如果 PowerShell 已经允许运行本地脚本，也可以直接
执行 `.\build.ps1` / `.\run.ps1`。

### 安装到本机

```powershell
powershell -ExecutionPolicy Bypass -File .\install.ps1
```

或双击 `install.bat`。脚本会先停止正在运行的实例、构建、复制到
`%LOCALAPPDATA%\Programs\OpenMouth\OpenMouth.exe`，创建开始菜单快捷方式并启动。
可用 `-NoStart` 只安装不启动，或用 `-SkipBuild` 安装已有的 `dist\OpenMouth.exe`。

`build.ps1` 使用 `CGO_ENABLED=0`、`-H=windowsgui` 和 `-trimpath` 生成
`dist\OpenMouth.exe`。应用启动后会常驻通知区域；手动启动时默认打开控制页。

### macOS（arm64）

在 macOS 上执行：

```bash
git clone https://github.com/schaepher/web-mouse.git
cd web-mouse
chmod +x build-macos.sh
./build-macos.sh
open dist/OpenMouth.app
```

脚本使用 `CGO_ENABLED=0` 和纯 Go 的 CoreGraphics 调用，默认生成 Apple Silicon
`arm64` 应用包；Intel Mac 可用 `GOARCH=amd64 ./build-macos.sh`。

首次运行后需要在 **系统设置 → 隐私与安全性 → 辅助功能** 中勾选 OpenMouth。
没有该权限时网页顶部会显示「无鼠标权限」，鼠标和键盘事件不会注入。
授予权限后重新启动 OpenMouth 或重新连接页面。

建议把 `dist/OpenMouth.app` 移到 `/Applications` 再授权；重新构建后如果权限丢失，
删除旧条目并重新添加。

macOS 配置文件位于：

```text
~/Library/Application Support/OpenMouth/config.json
```

macOS 的 `Meta`/`Win` 键映射为 Command，`Alt` 映射为 Option；屏幕键盘布局仍沿用
Windows 11 传统样式。

### 托盘菜单

| 菜单 | 作用 |
| --- | --- |
| 打开控制页 | 用默认浏览器打开本机控制页 |
| 手机访问（点击复制） | 复制手机可访问的局域网 URL |
| 监听设置… | 打开原生设置窗口，修改监听地址和端口 |
| 开机启动 | 开关当前用户的系统登录项；Windows 写入注册表 Run 项，macOS 使用系统登录项 |
| 退出 | 停止 HTTP/WebSocket 服务并退出托盘 |

### 监听设置

托盘菜单「监听设置…」会打开 MyGo 绘制的原生窗口。可以填写：

- **监听地址**：`0.0.0.0` 表示所有网卡，`127.0.0.1` 表示仅本机，也可以填指定网卡 IP
- **端口**：`1-65535`

点「保存并应用」后会保存配置并**立即重启 HTTP/WebSocket 服务**。已经连接的手机会
断开，需要用托盘里新的地址重新打开页面。若新端口无法监听，程序会尝试恢复原来的
监听并显示错误。

配置保存在：

```text
Windows: %APPDATA%\OpenMouth\config.json
macOS:   ~/Library/Application Support/OpenMouth/config.json
```

示例：

```json
{
  "host": "0.0.0.0",
  "port": 8080
}
```

启动时命令行 `--host` / `--port` 会覆盖配置文件中的值；在设置窗口保存后，当前值
会写回配置文件。

开机启动指向**当前可执行文件或 App 的绝对路径**。移动或重命名
`OpenMouth.exe` / `OpenMouth.app` 后，请在托盘中关闭再重新开启「开机启动」。
通过 `go run .` 启动的是临时构建产物，请勿使用该模式设置开机启动；日常使用请运行
`dist\OpenMouth.exe`（Windows）或 `/Applications/OpenMouth.app`（macOS）。

### 手机上使用

1. 手机连上蓝牙鼠标（Android / iPadOS / iOS 支持鼠标的设备均可）。
2. 在托盘菜单点「手机访问（点击复制）」，把地址发到手机，或直接在手机输入。
3. 手机浏览器访问终端/托盘显示的 `http://<电脑局域网 IP>:8080`。
4. 点「开始控制」。允许全屏后，页面会建立 WebSocket、尝试自动锁定横屏，并在连接期间保持屏幕常亮。
5. 移动蓝牙鼠标，电脑光标同步移动；点击/滚轮同步到电脑。此时顶部栏默认隐藏，触控区域覆盖全屏。
6. 三/四指短按打开屏幕键盘（触控板模式和普通触控模式均可），顶部「已连接 / 配置」栏会随键盘一起显示；关闭键盘后再次隐藏。
7. 手机连接实体键盘后，在屏幕键盘打开时点「配置」→「键盘」开启捕获，按键会发送到电脑。
8. 点「配置」里的「断开」结束控制；托盘菜单「退出」则会停止服务。

第一次启动时 Windows 防火墙可能弹窗，请允许**专用网络**。若没有弹窗但手机打不开，
以管理员身份运行：

```powershell
powershell -ExecutionPolicy Bypass -File .\tools\allow-firewall.ps1
# 自定义端口：
powershell -ExecutionPolicy Bypass -File .\tools\allow-firewall.ps1 -Port 8081
```

也可以手动添加：

```powershell
New-NetFirewallRule -DisplayName "OpenMouth" -Direction Inbound -Protocol TCP -LocalPort 8080 -Action Allow -Profile Private
```

---

## 原理与坐标

浏览器不能读取手机操作系统的全局鼠标坐标，但页面全屏后，蓝牙鼠标在**可移动区域**
的 `pointermove` 事件就是可用的位置来源。顶部栏默认隐藏，触控区域覆盖整个屏幕；
只有打开屏幕键盘时，顶部状态栏和底部键盘才占用空间。Go 服务端把移动区域归一化
坐标映射到目标系统的全局桌面，再调用 Win32 `SetCursorPos` / CoreGraphics
`CGEventCreateMouseEvent`：

```text
x = virtual_left + round(nx * (virtual_width  - 1))
y = virtual_top  + round(ny * (virtual_height - 1))
```

- `nx, ny`：移动区域内坐标除以移动区域宽高，范围 0..1。
- 移动区域左下角 → 虚拟桌面左下角；右上角 → 右上角。
- 屏幕键盘打开时，顶部控制栏和底部键盘不参与坐标映射；键盘关闭后移动区域覆盖整个屏幕，移动区域内没有按钮。
- 多显示器时使用虚拟桌面整体边界，而不是主屏；macOS 使用多显示器全局坐标。
- 页面坐标是**比例映射**，因此手机横竖屏、不同分辨率都能工作；手机与电脑的
  宽高比不同时会拉伸，但四个角和屏幕边缘保持对应。

```
 Phone browser                         Host PC
┌──────────────────┐   WebSocket   ┌───────────────────────┐
│ full-screen page │ ────────────▶ │ Go server             │
│ pointermove      │  normalized   │  ├─ gorilla/websocket │
│ (Bluetooth mouse)│  x/y, buttons │  ├─ net/http + embed  │
└──────────────────┘               │  └─ Win32 / CoreGraphics│
          ▲                         │     input injection    │
          └──── HTTP page ──────────┴───────────────────────┘
                                   MyGo tray: startup / exit
```

### 为什么要在“交互式桌面”里运行

Windows 的鼠标输入属于具体的登录会话。如果服务由 Session 0 服务、某些远程代理或
另一个 Windows 登录会话启动，`SetCursorPos` 可能没有权限，或只能操作那个不可见的
桌面。请像普通程序一样，在你正在看的桌面里启动 OpenMouth。

macOS 需要把 OpenMouth 加入 **系统设置 → 隐私与安全性 → 辅助功能**；未授权时
CoreGraphics 会丢弃注入事件，网页显示「无鼠标权限」。

服务启动时会检查输入可用性；失败或缺少 macOS 辅助功能权限时 `/api/info` 的
`input.available` 为 `false`，手机页面会显示「无鼠标权限」，托盘也会继续运行。
此时请检查：是否运行在同一登录会话、是否有安全软件阻止模拟输入、可执行文件是否
处于受限沙箱，或 macOS 辅助功能权限是否已授予。

---

## 命令行参数

```text
OpenMouth.exe [--host 0.0.0.0] [--port 8080] [--no-open] [--settings]
OpenMouth.exe --version

# 开发调试（有控制台输出）
go run . --server-only [--host ...] [--port ...]
go run . --probe
```

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--host` | 配置文件 / `0.0.0.0` | 监听地址；只允许本机可用 `127.0.0.1` |
| `--port` | 配置文件 / `8080` | HTTP 和 WebSocket 共用端口 |
| `--no-open` | 关闭 | 手动启动时不自动打开浏览器 |
| `--settings` | 关闭 | 启动时直接打开监听设置窗口 |
| `--server-only` | 关闭 | 不启动托盘/MyGo，前台运行服务，适合开发调试 |
| `--probe` | 关闭 | 打印屏幕、光标和输入权限诊断后退出 |
| `--version` | 关闭 | 打印版本 |

`build.ps1` 生成的是 `-H=windowsgui` 程序，没有控制台窗口；`--server-only`
和 `--probe` 的输出请通过 `go run .` 或自行构建控制台版本查看。

开发时建议：

```powershell
go run . --server-only
go run . --server-only --port 8081
go run . --probe
```

`--server-only` 模式会在当前控制台输出日志，按 Ctrl+C 退出。

---

## 操作说明

| 操作 | 效果 |
| --- | --- |
| 移动蓝牙鼠标 | 移动 Windows 光标 |
| 左键单击 | 同步左键按下 / 抬起 |
| 右键单击 | 同步右键；页面菜单已禁用 |
| 中键 | 同步中键 |
| 鼠标侧键 | 后退（X1）/ 前进（X2）同步到 Windows |
| 顶部连接状态（仅打开屏幕键盘时显示） | 显示连接和主机分辨率；键盘/触控板开启时显示状态标签 |
| 顶部「配置」（仅打开屏幕键盘时显示） | 打开弹窗配置页；默认隐藏，不占用触控区域；顶部不再放其他控制按钮 |
| 配置页「点击同步」 | 临时关闭/开启鼠标按键与滚轮同步 |
| 配置页「键盘」 | 开启/关闭实体键盘捕获，不弹出手机软键盘 |
| 配置页「触控板」 | 开启/关闭手机触控板手势 |
| 配置页「速度」 | 在 3.5x / 4.0x / 4.5x / 5.0x / 5.5x / 6.0x / 6.5x / 7.0x / 7.5x / 8.0x 间循环 |
| 配置页「滚轮 自然/传统」 | 切换触控板双指滚轮方向（垂直和水平） |
| 双指水平滑动 | 水平滚轮；方向跟随「自然/传统」设置 |
| 单指短按 | 左键单击 |
| 快速双击 | 发送两次普通左键单击，由系统识别为双击；不进入拖动 |
| 双击第二下按住约 0.4 秒 | 第二次按下后进入左键拖动；两次间隔 1 秒内有效，位置不限 |
| 左右边缘滚动条 | 单指上下滑动触发垂直滚轮；点击不触发鼠标点击 |
| 配置页「右键/后退/前进」 | 在当前光标位置触发对应鼠标键 |
| 配置页「全屏 / 断开」 | 切换全屏或断开连接 |
| 配置页「屏幕常亮」 | 开启/关闭连接期间保持屏幕唤醒；设置保存在浏览器本地 |
| 配置页「屏幕键盘」 | 显示/收起网页内置键盘 |
| 四指同时短按 | 开关屏幕键盘，无需触控板模式 |
| 三指同时短按 | 开关屏幕键盘，无需触控板模式；键盘上短按可收起 |
| 配置页鼠标事件 | 显示原始 `button` / `buttons` 事件，便于诊断映射 |
| 托盘「退出」 | 关闭 HTTP/WebSocket 服务并退出程序 |

页面连接后，顶部只保留最终连接状态和「配置」按钮，但整个顶部栏默认隐藏，让触控区域
覆盖整个屏幕。打开屏幕键盘时顶部栏才显示，关闭键盘后再次隐藏。所有设置在独立弹窗中
管理，鼠标移动区域只保留光标和十字准星。同一时间只允许一个控制端；第二台设备会收到
「另一台设备正在控制」的提示。

「点击同步」设置会保存在浏览器本地。建议进入全屏，否则手机地址栏会压缩可用映射区域。
iPhone Safari 不支持网页全屏 API，此时页面仍会自动占满浏览器视口。

### 自动重连

点过「开始控制」后，如果意外断线（网络抖动、服务重启、电脑休眠恢复等），页面会弹出
重连对话框，并按 1、2、4、8 秒逐步退避自动重试。可以点「立即重连」马上重试，或
「取消自动重连」回到连接页。

<p>
  <img src="docs/preview-reconnect.png" width="320" alt="断线自动重连弹窗">
</p>

- 断线时服务端会释放所有按下的鼠标键和键盘键
- 如果断线前键盘捕获处于开启状态，重连成功后会自动重新开启并恢复焦点
- 只保留键盘捕获开关状态，不保留断线瞬间按住的按键
- 重连仍受单控制端保护；如果另一台设备占用了控制权，会提示并继续重试

### 屏幕常亮

配置页「显示与连接」中的「屏幕常亮」默认开启，只影响已连接的页面，设置保存在浏览器本地。

- 在 HTTPS 或 localhost 等安全上下文中优先使用浏览器 Screen Wake Lock API
- 手机通常通过局域网 HTTP 打开页面，此时浏览器不会暴露 Wake Lock API；页面会自动播放
  一个很小、带静音音轨的本地循环视频来保持屏幕唤醒。该视频元素不能设为 `muted`，
  否则 iOS 13.4+ 会忽略它的唤醒作用；音轨本身是静音，不会发出声音
- 点击「开始控制」时会直接预启动兼容视频，以满足移动浏览器的用户手势要求
- 页面隐藏、断开连接或关闭开关时停止；页面重新可见或重连后，按开关状态恢复
- 自动播放被浏览器拦截时，下一次触摸页面会重试；仍失败会在页面顶部显示提示
- 手机系统省电模式、低电量策略或浏览器限制仍可能强制熄屏；打开该功能本身也会增加耗电，
  不需要时可在配置页关闭

### 触控板模式

在配置页开启触控板后，移动区域内支持手指手势；关闭时保持原有的触控/鼠标行为。

- **单指轻点**：左键单击，点击位置是当前电脑光标位置
- **快速双击**：两次快速短按会发送两次左键单击，由系统识别为双击；不会进入拖动
- **双击第二下长按**：第二次按下后按住约 0.4 秒才进入左键拖动；在此之前抬起仍算第二次单击
  - 两次点击间隔 **1 秒内**即可
  - 第二下不要求和第一下在同一位置
  - 第二下按住期间允许约 **40px** 的手指移动，超过后转为移动光标，不再触发点击或拖动
- **单指拖动**：相对移动电脑光标；手指移动多少，光标就按速度倍率移动多少，不做绝对坐标跳转
- **移动速度**：配置页「速度」按钮在 3.5x / 4.0x / 4.5x / 5.0x / 5.5x / 6.0x / 6.5x / 7.0x / 7.5x / 8.0x 间循环，默认 7.0x
- **双指轻点**：右键单击；两个手指需要短按且没有明显移动
- **双指上下滑动**：垂直滚轮
- **双指左右滑动**：水平滚轮
- **滚轮方向**：配置页「滚轮 自然 / 传统」同时切换垂直和水平方向
  - 自然：内容跟随手指方向移动
  - 传统：与自然相反
- 双指手势会锁定首次移动的主方向，避免斜向滑动时垂直/水平抖动

触控板使用相对位移，服务端在当前光标位置上累加位移，不使用绝对屏幕坐标。
移动速度和滚轮方向都会保存在浏览器本地。双指滑动超过阈值后会锁定主方向并进入滚轮状态，
不会再触发右键；双击第二下在 0.4 秒内抬起仍是第二次单击，只有按住约 0.4 秒才进入左键拖动，
抬起时发送左键抬起，不会额外触发轻点。点击同步关闭时，触控板的点击、拖动和滚轮同样暂停。

### 边缘滚动条

页面左右两侧各保留一条 **76px** 宽的滚动条。默认从屏幕顶部延伸到底部；打开屏幕键盘时
顶部让出状态栏，底部延伸到键盘上沿。单指在条内上下滑动会发送垂直滚轮，快速点一下不会触发点击，
也不会移动光标。滚动方向跟随「滚轮 自然 / 传统」设置。蓝牙鼠标在条内仍按普通绝对
坐标操作，不受影响。

### 屏幕键盘

配置页「屏幕键盘」或**三指/四指同时短按**可以开关网页内置键盘，触控板模式和普通触控模式均可。
普通触控模式下，单击会等到手指抬起或开始移动后再发送；三/四指换出键盘时不会误触发鼠标点击。
键盘打开后，顶部「已连接 / 配置」栏会一起显示；在键盘本身上三指/四指同时短按也可以直接收起，
收起后顶部栏再次隐藏。键盘位于页面底部，会压缩鼠标移动区域，不会把按键放进移动区域。

<p>
  <img src="docs/preview-osk.png" width="320" alt="Windows 11 风格传统屏幕键盘">
</p>

参考 Windows 11 屏幕键盘的传统布局，并交换 Del 与 Backspace 的位置：

- Esc、F1–F12、Backspace
- 数字行、符号键、Del
- Tab、字母行、`[ ] \`
- Caps、字母行、`; '`、Enter
- 左右 Shift、字母行、`, . /`
- Ctrl、Win、Alt、空格、Alt、Ctrl、方向键
- Shift 是一次性修饰键，显示数字行和标点符号的上档字符
- Ctrl / Alt / Win 是一次性修饰键，可组合 Ctrl+C、Alt+Tab、Win+D 等
- Caps 只对屏幕键盘生效，开启后字母发送大写
- 键盘收起按钮、触控区域三/四指短按、键盘上三/四指短按都可关闭
- 屏幕键盘不是手机系统软键盘，不会弹出手机输入法

### 键盘说明

- 需要手机已经连接实体蓝牙/USB 键盘；软件无法自动检测键盘是否存在
- 打开屏幕键盘后点「配置」里的「键盘」按钮开启捕获；屏幕键盘打开时顶部状态会显示键盘已开启
- 捕获期间页面不弹出软键盘，按键直接发送到 Windows
- 关闭捕获、页面失焦、切后台、退出全屏或 WebSocket 断开时，会发送
  `key_reset` 并释放所有按键
- 支持字母、数字、方向键、Home/End、PageUp/PageDown、Insert/Delete、
  Backspace、Tab、Enter、Esc、F1–F12、修饰键和常用 Ctrl 组合键
- Win、Alt+Tab、Ctrl+Alt+Del 等组合可能被手机系统或 Windows 安全机制拦截；
  本项目不承诺这些系统级快捷键
- 不支持手机软键盘、输入法组合和文本粘贴；中文输入由 Windows 自身输入法处理
- 字符最终遵循目标系统的键盘布局；手机与电脑布局不同时，标点/字符可能有差异

### 横屏说明

点击「开始控制」进入全屏后，页面会调用 Screen Orientation API 请求锁定为
`landscape`；PWA 清单中也声明了 `orientation: landscape`，支持该清单的浏览器
在添加到主屏幕后可使用。浏览器安全策略不允许在用户点击之前强制旋转页面；如果
浏览器不支持方向锁定（例如 iPhone Safari），页面会提示手动把手机横过来。

---

## 安全说明

- 服务默认监听 `0.0.0.0`，同一局域网内知道地址的设备都能打开页面并请求控制。
  仅建议在可信家庭/办公 Wi-Fi 使用，**不要暴露到公网**。
- 同一时间只接受一个 WebSocket 控制端；后连接者会立即被拒绝。
- WebSocket 会校验 `Origin` 与 `Host` 是否一致，阻止其他网站发起跨站 WebSocket
  连接（CSWSH）。
- 页面没有登录/PIN。需要更强隔离时，使用防火墙限制来源 IP，或改成只监听
  `127.0.0.1` 后通过 SSH 端口转发访问。
- 服务以当前用户权限运行；它不会也不能绕过 Windows 的 UAC/安全桌面或 macOS 辅助功能保护。
- 键盘捕获必须由页面上手动开启；关闭/失焦/断线会释放按键，不记录输入内容。
- 开机启动项写入当前用户的 `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`，
  仅影响当前用户，不请求管理员权限。
- 安全报告方式见 [SECURITY.md](SECURITY.md)。

## 隐私说明

- 本项目没有遥测、广告、统计脚本或外部 CDN，页面资源全部编译进 exe。
- 运行日志只输出到启动它的终端；项目不会上传日志、设备信息、鼠标或键盘数据。
- 键盘按键不会写入日志；WebSocket 断线时服务端只做按键释放。
- 开机启动设置只在当前用户的系统登录项中保存一条记录，可在托盘中关闭。
- 监听配置文件只包含地址和端口，保存在当前用户的 `%APPDATA%\OpenMouth\config.json`。
- 提交 Issue、截图或日志前，请删除真实局域网 IP、主机名、用户名、文件路径
  和其他可识别信息。预览截图使用模拟数据。

---

## WebSocket 协议（供二次开发）

连接：`ws://<host>:<port>/ws`。所有消息为 JSON 文本帧。服务端会校验
`Origin` 与 `Host` 一致。

客户端 → 服务端：

```json
{"type":"hello","viewport":{"width":390,"height":844},"devicePixelRatio":3}
{"type":"move","x":0.42,"y":0.71}
{"type":"move_rel","dx":12,"dy":-8}
{"type":"button","x":0.42,"y":0.71,"button":0,"action":"down"}
{"type":"button","x":0.42,"y":0.71,"button":0,"action":"up"}
{"type":"button","x":0.42,"y":0.71,"button":3,"action":"down"}
{"type":"button","x":0.42,"y":0.71,"button":4,"action":"up"}
{"type":"wheel","x":0.42,"y":0.71,"delta":-120,"horizontal":false}
{"type":"key","action":"down","code":"KeyA","repeat":false}
{"type":"key","action":"up","code":"KeyA"}
{"type":"key_reset"}
{"type":"ping","t":1730000000000}
```

- `x`, `y` 为 0..1 的归一化坐标；服务端会 clamp。
- `move` 是绝对坐标移动，`move_rel` 是相对位移（触控板使用）；`dx`/`dy` 为整数像素。
- `button` 的 `x`/`y` 可省略；省略时在当前光标位置点击，不会移动光标。
- `wheel` 的 `x`/`y` 可省略；省略时在当前光标位置滚动。
- `button`：`0` 左键、`1` 中键、`2` 右键、`3` 后退、`4` 前进。
- 侧键会阻止页面默认的浏览历史导航；手机浏览器或系统若在页面之前拦截侧键，
  则无法保证捕获。
- `delta`：Windows 滚轮增量，常规一格为 `±120`。
- `horizontal`：为 `true` 时发送水平滚轮（`WM_MOUSEHWHEEL`）。
- `key.code` 使用浏览器的 `KeyboardEvent.code`，由服务端映射为 Windows VK；
  未知 code 会被拒绝。`key_reset` 释放该连接所有键盘按键。
- 客户端定时发送 `ping`，服务端返回同 `t` 的 `pong`。
- 服务端欢迎消息：

```json
{"type":"welcome","name":"OpenMouth","version":"0.23.1","screen":{"left":0,"top":0,"width":2560,"height":1440},"input":{"available":true,"reason":""}}
```

- `input.available` 表示服务端当前会话是否允许注入输入；如果启动会话不对，
  手机端会显示「无鼠标权限」提示。
- 同一时间只允许一个控制端。第二个连接会收到 `{"type":"busy"}`，随后以
  WebSocket close code `4000` 断开。
- 连接断开时，服务端会自动释放该连接仍按下的鼠标键和键盘键，避免卡键。
- 服务端对每条连接限制输入消息速率，并合并短时间内的连续鼠标移动；键盘/鼠标
  按键不会被重排。

---

## HTTP 接口

| 路径 | 说明 |
| --- | --- |
| `/` | 手机控制页面 |
| `/api/info` | 主机屏幕、光标位置、输入权限、当前控制端数量 |
| `/health` | `ok` 健康检查 |
| `/ws` | WebSocket 控制通道 |

---

## 项目结构

```text
项目根目录/
├─ main.go                   # 托盘、命令行、应用生命周期
├─ tray.go                   # MyGo 托盘菜单、设置窗口、运行时重启
├─ config.go                 # 监听配置读写
├─ server.go                 # HTTP + WebSocket 服务
├─ input_queue.go            # 输入串行化、鼠标移动合并
├─ rate_limit.go             # 每连接输入限流
├─ static_server.go          # 静态资源 gzip + ETag 缓存
├─ mouse.go / mouse_windows.go / mouse_darwin.go / mouse_other.go
│                            # 坐标映射、Win32 / CoreGraphics 输入注入
├─ keymap.go                 # KeyboardEvent.code → Windows VK
├─ keymap_darwin.go          # KeyboardEvent.code → macOS 虚拟键码
├─ assets.go / version.go    # 内嵌前端与版本
├─ *_test.go                 # 单元与 WebSocket 协议测试
├─ static/
│  ├─ index.html
│  ├─ style.css
│  ├─ app.js
│  ├─ manifest.json
│  ├─ icon-192.png / icon-512.png
│  ├─ tray-32.png
│  └─ favicon.svg
├─ build.ps1 / build.bat / run.ps1 / start.bat
├─ build-macos.sh
├─ install.ps1 / install.bat
├─ tools/allow-firewall.ps1
├─ docs/                     # 页面预览截图
├─ .github/                  # CI 与 Issue/PR 模板
├─ CONTRIBUTING.md
├─ SECURITY.md
├─ CHANGELOG.md
├─ go.mod / go.sum
├─ LICENSE
└─ README.md
```

## 开发与测试

```powershell
go test ./...
go vet ./...
```

macOS arm64 交叉编译检查：

```powershell
$env:CGO_ENABLED="0"
$env:GOOS="darwin"
$env:GOARCH="arm64"
go vet ./...
go build -trimpath -buildvcs=false -o dist/OpenMouth-darwin-arm64 .
```

测试使用假的输入控制器，不会移动真实光标；覆盖归一化映射、静态资源/信息接口、
gzip/ETag 缓存、WebSocket 握手与 Origin 校验、单控制端拒绝、输入限流、鼠标/键盘
消息、断开时按键释放，以及监听配置的读写和校验。

开发约定、手工测试清单和提交注意事项见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 已知限制

- 支持 Windows 10/11 和 macOS 11+；Windows 使用 Win32，macOS 使用 CoreGraphics。
- macOS 必须授予「辅助功能」权限，否则只能打开页面但无法注入输入。
- 键盘捕获只支持手机已连接的实体键盘，不弹出软键盘；手机输入法组合不在支持范围内。
- Win、Alt+Tab、Ctrl+Alt+Del 等系统级快捷键可能无法捕获或注入；字符遵循目标系统的
  键盘布局。macOS 的 Win 映射为 Command，Alt 映射为 Option。
- 鼠标侧键可能被手机系统或浏览器保留为页面后退/前进；页面会阻止其默认行为，
  但无法覆盖页面之前的系统级拦截。
- 构建依赖 MyGo 当前要求的 Go 1.27.3+；运行时不需要 Go。
- 自动横屏依赖 Screen Orientation API：必须已进入全屏，且部分浏览器/系统不支持；
  不支持时请手动旋转手机。
- 浏览器只能拿到页面内的指针事件，不能拿到手机系统级全局坐标；页面必须在前台，
  且只有顶部控制栏以下的区域参与坐标映射。
- 同一时间只允许一个控制端；需要换设备时先断开当前设备。
- 不能控制以管理员身份运行的程序的安全桌面/UAC 界面（Windows 输入隔离）。
- 如果手机浏览器把蓝牙鼠标事件合并/降频，移动可能不如原生触控板跟手；本项目
  已用 `requestAnimationFrame` 合并发送，尽量降低延迟。
- 开机启动项保存的是当前可执行文件路径；移动程序后需要重新设置。
- 修改监听地址或端口会重启服务，已连接的手机会断开，需要重新访问新地址。
- 配置文件损坏或端口非法时，启动会回退到默认 `0.0.0.0:8080`。
- Windows 托盘应用使用 `-H=windowsgui` 构建，没有控制台窗口；调试请使用
  `go run . --server-only` 或 `go run . --probe`。macOS 可直接从终端运行二进制查看日志。

## License

MIT，详见 [LICENSE](LICENSE)。

## 参与贡献

欢迎提交 Issue 和 Pull Request。开发环境、手工测试清单、代码约定和隐私检查见
[CONTRIBUTING.md](CONTRIBUTING.md)；安全漏洞请按 [SECURITY.md](SECURITY.md)
私密报告。

## 致谢

- 托盘与开机启动：[MyGo](https://github.com/egoist/mygo)
- WebSocket：[gorilla/websocket](https://github.com/gorilla/websocket)
- 坐标映射思路参考了 [penput](https://docs.rs/crate/penput/latest)。
