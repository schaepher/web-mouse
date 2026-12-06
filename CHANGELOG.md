# Changelog

本项目的重要变更记录在此。格式参考 [Keep a Changelog](https://keepachangelog.com/)，
版本号遵循 [Semantic Versioning](https://semver.org/)。

## [Unreleased]

## [0.8.0] - 2026-12-06

### Added

- 点击「开始控制」后的自动重连，断线弹窗提示
- 指数退避重试（1/2/4/8 秒），支持立即重连和取消
- 重连成功后恢复键盘捕获开关和焦点
- 断线时释放按键，但不丢失键盘模式

## [0.7.0] - 2026-12-06

### Added

- 顶部鼠标事件监视器，捕获并显示鼠标按键和滚轮原始事件
- 显示 `pointerdown/up`、`mousedown/up`、`click`、`auxclick`、`contextmenu`、`wheel`
- 显示 `button` 编号和 `buttons` 位掩码，便于识别侧键
- 顶部侧键按钮触发时写入 `send X1/X2` 诊断事件

## [0.6.1] - 2026-12-06

### Added

- 顶部控制栏展示后退/前进侧键映射按钮
- 顶部侧键按钮可点击触发；实体侧键按下/抬起时同步高亮

## [0.6.0] - 2026-12-06

### Added

- 鼠标后退 / 前进侧键（X1 / X2）捕获，映射为 Windows `XBUTTON1` / `XBUTTON2`
- 侧键按下/抬起、超时释放、失焦释放和断线释放
- 浏览器只暴露 `auxclick` 时的侧键单击兜底
- 侧键映射与 WebSocket 按钮协议测试

### Changed

- 按钮协议扩展为 `0` 左键、`1` 中键、`2` 右键、`3` 后退、`4` 前进

## [0.5.0] - 2026-12-06

### Added

- 顶部独立控制栏；鼠标移动区域不再放置任何按钮
- 单控制端保护：第二台设备收到忙碌提示，避免抢光标
- 服务端输入令牌桶限流与连续鼠标移动合并
- 静态资源 gzip 压缩与 ETag 条件缓存
- `install.ps1` / `install.bat` 安装脚本与开始菜单快捷方式

### Changed

- 鼠标映射区域调整为顶部控制栏以下的页面区域
- 键盘状态和横屏提示移入顶部控制栏
- 页面样式和操作说明适配顶部控制栏

## [0.4.0] - 2026-12-06

### Added

- 实体键盘捕获：字母、数字、方向键、导航键、F1–F12 和修饰键
- 键盘按钮与「键盘捕获中」状态提示，不弹出手机软键盘
- WebSocket `key` / `key_reset` 消息，服务端按连接跟踪并释放按键
- Win32 `SendInput` 键盘注入与 `KeyboardEvent.code` → VK 映射
- 失焦、切后台、退出全屏和断线时自动释放键盘按键
- 键盘映射、WebSocket 协议和断线释放测试

### Changed

- 输入接口从鼠标扩展为鼠标 + 键盘
- 托盘和页面说明补充实体键盘支持与系统快捷键限制

## [0.3.0] - 2026-12-06

### Added

- MyGo 原生「监听设置」窗口，可修改监听地址和端口
- 保存设置后立即重启 HTTP/WebSocket 服务，失败时自动尝试恢复原监听
- 监听配置持久化到 `%APPDATA%\OpenMouth\config.json`
- `--settings` 启动参数，可直接打开设置窗口
- 配置文件读写与校验测试

### Changed

- 托盘菜单显示当前监听地址，并在设置变化后更新手机访问地址和工具提示
- CLI `--host` / `--port` 默认值改为读取配置文件

## [0.2.0] - 2026-12-06

### Changed

- 服务端从 Python 重写为 Go，前端资源通过 `embed` 编入单个可执行文件
- HTTP/WebSocket 协议保持兼容，前端页面无需改动
- 使用 MyGo 提供 Windows 原生托盘图标与菜单
- 使用 MyGo 的 `SetOpenAtLogin` / `OpenAtLogin` 管理当前用户的登录启动项
- 新增托盘「打开控制页」「复制手机访问地址」「开机启动」「退出」
- 新增 `--server-only`、`--no-open`、`--probe`、`--version` 命令行参数
- 构建与 CI 切换到 Go 1.27.3+，增加 Go 单元测试与 WebSocket 测试
- 更新 README、贡献指南、Issue/PR 模板和项目脚本

### Removed

- Python 服务端、Python 测试和 Python 启动脚本

## [0.1.0] - 2026-12-01

### Added

- Windows HTTP 静态页面与同端口 WebSocket 鼠标控制服务
- 手机页面归一化绝对坐标到 Windows 虚拟桌面的映射
- 左键、右键、中键、垂直/横向滚轮同步
- 右下角快捷右键按钮，以及仅触发 `contextmenu` 浏览器的兼容兜底
- 全屏后自动请求横屏、PWA manifest 与竖屏提示
- 多显示器虚拟桌面支持、断线按键释放、心跳与重连提示
- Origin/Host 校验、鼠标注入可用性探测
- 单元测试与端到端 WebSocket 协议测试
- 防火墙辅助脚本、启动脚本和项目文档
