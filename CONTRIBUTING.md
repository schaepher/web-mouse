# Contributing

感谢你愿意改进 OpenMouth。这个项目专注于一个很小的目标：让带蓝牙鼠标的手机
通过局域网控制 Windows 光标。

## 开发环境

- Windows 10 / 11
- Python 3.9+
- 无第三方运行时依赖

```powershell
git clone https://github.com/schaepher/web-mouse.git
cd web-mouse
python -m unittest discover -s tests -v
```

测试使用假鼠标控制器，不会移动真实光标。CI 会在 Windows 上覆盖多个 Python
版本。

## 手工测试清单

涉及输入注入、浏览器兼容性或 UI 的改动，请尽量在真实设备上验证：

- [ ] 在交互式 Windows 桌面启动服务，`/api/info` 显示 `input.available: true`
- [ ] 手机与电脑在同一局域网，能打开页面
- [ ] 蓝牙鼠标移动时光标位置正确对应
- [ ] 左键、右键、中键、滚轮
- [ ] 右下角「右键」快捷按钮
- [ ] 全屏后横屏锁定（若浏览器支持）
- [ ] 旋转屏幕后坐标仍然正确
- [ ] 断开连接后，没有卡住的鼠标按键
- [ ] 手机浏览器刷新后可重新连接

## 代码约定

- 只使用 Python 标准库；新增依赖需要先讨论。
- 保持 Python 3.9 兼容。
- 服务端坐标一律使用 0..1 的归一化值，像素映射只在 `MouseController` 处理。
- 不要记录或提交真实的 IP、用户名、主机名、文件路径或设备信息。
- 涉及 WebSocket 协议或安全边界的改动，请补充测试。

## 提交与 Pull Request

1. 从 `main` 创建分支。
2. 保持改动聚焦；UI、服务端协议、输入注入尽量分 PR。
3. 在 PR 中说明测试方式，并勾选隐私检查。
4. 安全漏洞不要开公开 Issue，请按 [SECURITY.md](SECURITY.md) 私密报告。

## 隐私检查

提交前请确认没有包含：

- 真实局域网/公网 IP、主机名、用户名、邮箱、机器名
- 绝对路径、日志文件、浏览器测试 profile、缓存
- 带真实屏幕信息、IP 或设备名称的截图

预览截图请使用模拟数据。公开 Issue 和 PR 中的日志也请先脱敏。

## License

提交贡献即表示同意以本仓库的 MIT License 发布。
