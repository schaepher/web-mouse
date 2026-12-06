# Contributing

感谢你愿意改进 OpenMouth。这个项目专注于一个很小的目标：让带蓝牙鼠标的手机
通过局域网控制 Windows 光标。

## 开发环境

- Windows 10 / 11
- Go 1.27.3+（MyGo 的要求）
- 无第三方运行时依赖

```powershell
git clone https://github.com/schaepher/web-mouse.git
cd web-mouse
go test ./...
go vet ./...
```

开发时前台运行：

```powershell
go run . --server-only
go run . --probe
```

构建托盘程序：

```powershell
powershell -ExecutionPolicy Bypass -File .\build.ps1
.\dist\OpenMouth.exe
```

如果 PowerShell 已允许本地脚本，也可以直接运行 `.\build.ps1`。

测试使用假鼠标控制器，不会移动真实光标。

## 手工测试清单

涉及输入注入、托盘、浏览器兼容性或 UI 的改动，请尽量在真实设备上验证：

- [ ] 在交互式 Windows 桌面启动，`--probe` 显示 `input.available: true`
- [ ] 手机与电脑在同一局域网，能打开页面
- [ ] 蓝牙鼠标移动时光标位置正确对应
- [ ] 左键、右键、中键、滚轮
- [ ] 右下角「右键」快捷按钮
- [ ] 全屏后横屏锁定（若浏览器支持）
- [ ] 旋转屏幕后坐标仍然正确
- [ ] 断开连接后，没有卡住的鼠标按键
- [ ] 托盘图标存在，菜单可打开控制页、复制手机地址
- [ ] 「监听设置」窗口可修改地址/端口，保存后服务在新地址可用
- [ ] 非法端口会被拒绝，端口冲突时旧监听能恢复
- [ ] 重启程序后设置仍然生效，配置文件损坏时回退到默认值
- [ ] 「开机启动」可开启/关闭，状态在重新打开菜单后保持
- [ ] 托盘「退出」会停止 HTTP/WebSocket 服务并移除托盘图标
- [ ] 第二次启动不会产生第二个托盘图标，而是打开已运行实例的控制页

开机启动项指向当前 exe 路径；请使用构建后的 `dist\OpenMouth.exe` 测试，
不要用 `go run .` 的临时可执行文件设置开机启动。

## 代码约定

- 使用 Go 标准库优先；新增依赖需要先讨论。
- 提交前运行 `gofmt`、`go vet ./...`、`go test ./...`。
- 服务端坐标一律使用 0..1 的归一化值，像素映射只在鼠标控制层处理。
- 输入注入、WebSocket 协议或安全边界的改动必须补充测试。
- 不要记录或提交真实的 IP、用户名、主机名、文件路径或设备信息。
- 托盘应用使用 `-H=windowsgui` 构建；新增错误处理时请考虑没有控制台的情况。

## 提交与 Pull Request

1. 从 `main` 创建分支。
2. 保持改动聚焦；UI、服务端协议、输入注入、托盘尽量分 PR。
3. 在 PR 中说明测试方式，并勾选隐私检查。
4. 安全漏洞不要开公开 Issue，请按 [SECURITY.md](SECURITY.md) 私密报告。

## 隐私检查

提交前请确认没有包含：

- 真实局域网/公网 IP、主机名、用户名、邮箱、机器名
- 绝对路径、日志文件、浏览器测试 profile、缓存
- 带真实屏幕信息、IP 或设备名称的截图
- 构建产物（`dist/`、`*.exe`）或本地配置

预览截图请使用模拟数据。公开 Issue 和 PR 中的日志也请先脱敏。

## License

提交贡献即表示同意以本仓库的 MIT License 发布。
