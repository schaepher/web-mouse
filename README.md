# OpenMouth · 手机鼠标桥

[![tests](https://github.com/schaepher/web-mouse/actions/workflows/tests.yml/badge.svg)](https://github.com/schaepher/web-mouse/actions/workflows/tests.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

把一台连着蓝牙鼠标的手机，变成 Windows 的**绝对定位鼠标**。手机浏览器打开网页，
移动蓝牙鼠标，Windows 光标就会跳到虚拟桌面上的对应位置。

- 纯 Python 标准库，无第三方依赖
- HTTP 静态页面 + 同端口 WebSocket 实时坐标
- 手机端全屏绝对坐标映射，带自定义光标
- 全屏后自动请求锁定横屏；提供 PWA `orientation: landscape` 清单
- 左键 / 右键 / 中键、滚轮同步（可关闭）
- 右下角快捷「右键」按钮，兼容只触发 `contextmenu` 的移动浏览器
- 多显示器：映射整个 Windows 虚拟桌面
- 跨站 WebSocket 防护、单页轻量 UI

> 灵感来源：[penput](https://docs.rs/crate/penput/latest)。

## 预览

<p>
  <img src="docs/preview-mobile.png" width="320" alt="手机端连接页">
  <img src="docs/preview-connected.png" width="320" alt="手机端已连接，移动蓝牙鼠标控制 Windows 光标">
</p>

> 预览使用模拟主机数据，不包含真实机器信息。

---

## 快速开始

要求：

- Windows 10 / 11
- Python 3.9+
- 手机和电脑在同一个局域网（Wi-Fi）

下载或克隆仓库后，在项目根目录、**要被控制的 Windows 电脑的交互式桌面**上运行：

```powershell
git clone https://github.com/schaepher/web-mouse.git
cd web-mouse
python server.py
```

也可以双击 `start.bat`，或：

```powershell
.\run.ps1
.\run.ps1 -Port 8081
```

启动后终端会打印类似内容：

```text
  OpenMouth 0.1.0  |  phone -> Windows mouse
  ----------------------------------------------------
  Open on your phone : http://<PC-IP>:8080
                       http://127.0.0.1:8080
```

### 手机上使用

1. 手机连上蓝牙鼠标（Android / iPadOS / iOS 支持鼠标的设备均可）。
2. 手机浏览器访问终端打印的 `http://<电脑局域网 IP>:8080`。
3. 点「开始控制」。允许全屏后，页面会建立 WebSocket，并尝试自动锁定横屏。
4. 移动蓝牙鼠标，电脑光标同步移动；点击/滚轮默认同步到电脑。
5. 点右上角「断开」结束控制。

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

浏览器不能读取手机操作系统的全局鼠标坐标，但页面全屏后，蓝牙鼠标在页面上的
`pointermove` 事件就是可用的位置来源。服务端把视口归一化坐标映射到 Windows
虚拟桌面：

```text
x = virtual_left + round(nx * (virtual_width  - 1))
y = virtual_top  + round(ny * (virtual_height - 1))
```

- `nx, ny`：页面内坐标除以可视区域宽高，范围 0..1。
- 页面左下角 → 虚拟桌面左下角；右上角 → 右上角。
- 多显示器时使用虚拟桌面整体边界，而不是主屏。
- 页面坐标是**比例映射**，因此手机横竖屏、不同分辨率都能工作；手机与电脑的
  宽高比不同时会拉伸，但四个角和屏幕边缘保持对应。

```
 Phone browser                         Windows PC
┌──────────────────┐   WebSocket   ┌───────────────────────┐
│ full-screen page │ ────────────▶ │ server.py             │
│ pointermove      │  normalized   │  → SetCursorPos       │
│ (Bluetooth mouse)│  x/y, buttons │  → SendInput (clicks) │
└──────────────────┘               └───────────────────────┘
          ▲                                     │
          └──────────── HTTP page ──────────────┘
```

### 为什么要在“交互式桌面”里运行

Windows 的鼠标输入属于具体的登录会话。如果服务由 Session 0 服务、某些远程代理或
另一个 Windows 登录会话启动，`SetCursorPos` 可能没有权限，或只能操作那个不可见的
桌面。请像普通程序一样，在你正在看的桌面里通过 `start.bat` / `run.ps1` 启动。
服务启动时会做一次无位移的注入探测；失败时终端会显示警告，手机页面也会出现
「无鼠标权限」提示。日志出现 `SetCursorPos failed ... interactive desktop session?`
时，通常就是这个原因。

---

## 命令行参数

```text
python server.py [--host 0.0.0.0] [--port 8080] [--verbose]
```

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--host` | `0.0.0.0` | 监听地址；只允许本机可用 `127.0.0.1` |
| `--port` | `8080` | HTTP 和 WebSocket 共用端口 |
| `--verbose` | 关闭 | 输出 WebSocket / 静态资源调试日志 |

`run.ps1` 对应参数为 `-Port`、`-BindAddress`、`-VerboseLog`。

---

## 操作说明

| 操作 | 效果 |
| --- | --- |
| 移动蓝牙鼠标 | 移动 Windows 光标 |
| 左键单击 | 同步左键按下 / 抬起 |
| 右键单击 | 同步右键；页面菜单已禁用 |
| 右下角「右键」按钮 | 在最后光标位置发送一次右键单击，兼容只触发 `contextmenu` 的浏览器 |
| 中键 | 同步中键 |
| 滚轮 | 同步垂直滚动；横向滚轮也支持 |
| HUD「点击同步」 | 临时关闭/开启按键与滚轮同步 |
| HUD「断开」 | 断开 WebSocket，释放所有按下的按键 |

「点击同步」设置会保存在浏览器本地。建议进入全屏，否则手机地址栏会压缩可用映射区域。
iPhone Safari 不支持网页全屏 API，此时页面仍会自动占满浏览器视口。

### 横屏说明

点击「开始控制」进入全屏后，页面会调用 Screen Orientation API 请求锁定为
`landscape`；PWA 清单中也声明了 `orientation: landscape`，支持该清单的浏览器
在添加到主屏幕后可使用。浏览器安全策略不允许在用户点击之前强制旋转页面；如果
浏览器不支持方向锁定（例如 iPhone Safari），页面会提示手动把手机横过来。

---

## 安全说明

- 服务默认监听 `0.0.0.0`，同一局域网内知道地址的设备都能打开页面并请求控制。
  仅建议在可信家庭/办公 Wi-Fi 使用，**不要暴露到公网**。
- WebSocket 会校验 `Origin` 与 `Host` 是否一致，阻止其他网站发起跨站 WebSocket
  连接（CSWSH）。
- 页面没有登录/PIN。需要更强隔离时，使用防火墙限制来源 IP，或改成只监听
  `127.0.0.1` 后通过 SSH 端口转发访问。
- 服务以当前用户权限运行；它不会也不能绕过 Windows 的 UAC/安全桌面。
- 安全报告方式见 [SECURITY.md](SECURITY.md)。

## 隐私说明

- 本项目没有遥测、广告、统计脚本或外部 CDN，页面资源全部由本机 HTTP 服务提供。
- 运行日志只输出到启动它的终端；项目不会上传日志、设备信息或鼠标数据。
- 提交 Issue、截图或日志前，请删除真实局域网 IP、主机名、用户名、文件路径
  和其他可识别信息。预览截图使用模拟数据。

---

## WebSocket 协议（供二次开发）

连接：`ws://<host>:<port>/ws`。所有消息为 JSON 文本帧。

客户端 → 服务端：

```json
{"type":"hello","viewport":{"width":390,"height":844},"devicePixelRatio":3}
{"type":"move","x":0.42,"y":0.71}
{"type":"button","x":0.42,"y":0.71,"button":0,"action":"down"}
{"type":"button","x":0.42,"y":0.71,"button":0,"action":"up"}
{"type":"wheel","x":0.42,"y":0.71,"delta":-120,"horizontal":false}
{"type":"ping","t":1730000000000}
```

- `x`, `y` 为 0..1 的归一化坐标；服务端会 clamp。
- `button`：`0` 左键、`1` 中键、`2` 右键。
- `delta`：Windows 滚轮增量，常规一格为 `±120`。
- 客户端定时发送 `ping`，服务端返回同 `t` 的 `pong`。
- 服务端欢迎消息：

```json
{"type":"welcome","name":"OpenMouth","version":"0.1.0","screen":{"left":0,"top":0,"width":2560,"height":1440},"input":{"available":true,"reason":""}}
```

- `input.available` 表示服务端当前会话是否允许注入鼠标；如果启动会话不对，
  手机端会显示「无鼠标权限」提示。

- 连接断开时，服务端会自动释放该连接仍按下的鼠标键，避免“卡住左键”。

---

## HTTP 接口

| 路径 | 说明 |
| --- | --- |
| `/` | 手机控制页面 |
| `/api/info` | 主机屏幕、光标位置、当前控制端数量 |
| `/health` | `ok` 健康检查 |
| `/ws` | WebSocket 控制通道 |

---

## 项目结构

```text
项目根目录/
├─ server.py                 # HTTP + WebSocket + Win32 鼠标控制
├─ static/
│  ├─ index.html
│  ├─ style.css
│  ├─ app.js
│  ├─ manifest.json
│  ├─ icon-192.png / icon-512.png
│  └─ favicon.svg
├─ tests/test_server.py      # 坐标、WebSocket 帧、端到端协议测试
├─ run.ps1 / start.bat       # Windows 启动脚本
├─ tools/allow-firewall.ps1  # 可选防火墙规则
├─ docs/                     # 页面预览截图
├─ .github/                  # CI 与 Issue/PR 模板
├─ CONTRIBUTING.md
├─ SECURITY.md
├─ CHANGELOG.md
├─ LICENSE
└─ README.md
```

## 开发与测试

```powershell
python -m unittest discover -s tests -v
```

测试使用假的鼠标控制器，不会移动真实光标；覆盖归一化映射、路径穿越防护、
WebSocket 握手/帧解析、移动/按键/滚轮消息，以及断开时按键释放。

开发约定、手工测试清单和提交注意事项见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 已知限制

- 仅支持 Windows（使用 Win32 `SetCursorPos` / `SendInput`）。
- 自动横屏依赖 Screen Orientation API：必须已进入全屏，且部分浏览器/系统不支持；
  不支持时请手动旋转手机。
- 浏览器只能拿到页面内的指针事件，不能拿到手机系统级全局坐标；因此页面必须
  在前台，坐标范围就是页面视口。
- 不能控制以管理员身份运行的程序的安全桌面/UAC 界面（Windows 输入隔离）。
- 如果手机浏览器把蓝牙鼠标事件合并/降频，移动可能不如原生触控板跟手；本项目
  已用 `requestAnimationFrame` 合并发送，尽量降低延迟。
- 暂停/切后台后浏览器可能断开 WebSocket，回到页面点击重连即可。

## License

MIT，详见 [LICENSE](LICENSE)。

## 参与贡献

欢迎提交 Issue 和 Pull Request。开发环境、手工测试清单、代码约定和隐私检查见
[CONTRIBUTING.md](CONTRIBUTING.md)；安全漏洞请按 [SECURITY.md](SECURITY.md)
私密报告。

## 致谢

- 坐标映射思路参考了 [penput](https://docs.rs/crate/penput/latest)。
- 项目没有第三方运行时依赖。
