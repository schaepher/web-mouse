package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type trayApp struct {
	applyMu sync.Mutex

	mu     sync.Mutex
	host   string
	port   int
	mouse  inputController
	server *bridgeServer
	tray   *mygo.Tray

	listenItem  *mygo.MenuItem
	phoneItem   *mygo.MenuItem
	settingsWin *mygo.Window
	saveConfig  func(appConfig) error
}

func runTray(cfg appConfig, openOnStart, openSettings bool) {
	app := &trayApp{host: cfg.Host, port: cfg.Port, saveConfig: saveConfig}

	mygo.App.SetName(appName)
	mygo.App.SetVersion(appVersion)
	if !mygo.App.RequestSingleInstanceLock() {
		return // the running instance handles OnSecondInstance
	}
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {}) // tray-only app: keep running
	mygo.App.OnSecondInstance(func([]string, string) {
		_ = mygo.Shell.OpenExternal(app.localURL())
	})

	mygo.App.WhenReady(func() {
		mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
			app.applyMu.Lock()
			app.mu.Lock()
			server := app.server
			app.server = nil
			app.mu.Unlock()
			stopBridgeServer(server)
			app.applyMu.Unlock()
			if app.tray != nil {
				app.tray.Destroy()
			}
		})

		mouse, err := newInputController()
		if err != nil {
			showError(appName, "鼠标控制初始化失败：\n"+err.Error())
			mygo.App.Quit()
			return
		}
		app.mouse = mouse

		server, err := app.startServer(cfg.Host, cfg.Port)
		if err != nil {
			showError(appName, fmt.Sprintf("无法监听 %s:%d：\n%v", cfg.Host, cfg.Port, err))
			mygo.App.Quit()
			return
		}
		app.mu.Lock()
		app.server = server
		app.mu.Unlock()

		app.applyMu.Lock()
		menu := app.buildMenu()
		app.applyMu.Unlock()

		tray, err := mygo.NewTray(mygo.TrayOptions{
			ID:      "openmouth",
			Icon:    mustTrayIcon(),
			ToolTip: app.tooltip(),
			Menu:    menu,
		})
		if err != nil {
			showError(appName, "创建托盘图标失败：\n"+err.Error())
			mygo.App.Quit()
			return
		}
		app.tray = tray
		app.refreshTray()

		log.Printf("%s listening on %s (phone: %s)", appName, app.localURL(), app.phoneURL())
		if openSettings {
			app.showSettings()
		} else if openOnStart && !mygo.App.WasOpenedAtLogin() {
			_ = mygo.Shell.OpenExternal(app.localURL())
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Printf("%s stopped: %v", appName, err)
		showError(appName, "OpenMouth 异常退出：\n"+err.Error())
	}
}

func mustTrayIcon() []byte {
	icon, err := embeddedStatic.ReadFile("static/tray-32.png")
	if err != nil {
		log.Printf("tray icon: %v", err)
		return nil
	}
	return icon
}

func (a *trayApp) buildMenu() *mygo.Menu {
	a.listenItem = &mygo.MenuItem{
		ID:       "listen",
		Label:    a.listenLabel(),
		Disabled: true,
	}
	a.phoneItem = &mygo.MenuItem{
		ID:      "phone-address",
		Label:   a.phoneLabel(),
		ToolTip: "复制手机访问地址",
		Click: func(*mygo.MenuItem, *mygo.Window) {
			mygo.Clipboard.WriteText(a.phoneURL())
		},
	}
	loginItem := &mygo.MenuItem{
		ID:      "open-at-login",
		Label:   "开机启动",
		Type:    mygo.MenuItemCheckbox,
		Checked: mygo.App.OpenAtLogin(),
		Click: func(it *mygo.MenuItem, _ *mygo.Window) {
			if err := mygo.App.SetOpenAtLogin(it.Checked); err != nil {
				log.Printf("set open at login: %v", err)
				it.SetChecked(mygo.App.OpenAtLogin())
				showError(appName, "设置开机启动失败：\n"+err.Error())
			}
		},
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		a.listenItem,
		{
			ID:    "open",
			Label: "打开控制页",
			Click: func(*mygo.MenuItem, *mygo.Window) {
				_ = mygo.Shell.OpenExternal(a.localURL())
			},
		},
		a.phoneItem,
		mygo.Separator(),
		{
			ID:    "settings",
			Label: "监听设置…",
			Click: func(*mygo.MenuItem, *mygo.Window) {
				a.showSettings()
			},
		},
		loginItem,
		mygo.Separator(),
		{Role: mygo.RoleQuit, Label: "退出"},
	})
}

func (a *trayApp) showSettings() {
	if a.settingsWin != nil && !a.settingsWin.IsDestroyed() {
		a.settingsWin.Show()
		a.settingsWin.Focus()
		return
	}

	host, port := a.listenValues()
	portText := strconv.Itoa(port)
	var win *mygo.Window

	win = mygo.NewWindow(mygo.WindowOptions{
		Title:           appName + " 设置",
		Width:           480,
		Height:          440,
		UseContentSize:  true,
		DisableResize:   true,
		DisableMaximize: true,
		BackgroundColor: "light-dark(#f7f8f4, #111512)",
		Content: ui.View(func(c *ui.Context) {
			t := c.Theme()
			ui.Column(c).Fill().Padding(24).Gap(14).Children(func() {
				ui.Text(c, "监听设置").FontSize(24).Bold()
				ui.Text(c, "保存后立即重启 HTTP/WebSocket 服务，已连接的手机会断开。").
					FontSize(12).TextColor(t.TextMuted).Wrap()
				ui.Field(c, "监听地址", func() {
					ui.TextInput(c, &host).Placeholder("0.0.0.0").AutoFocus()
				})
				ui.Field(c, "端口", func() {
					ui.TextInput(c, &portText).Placeholder("8080")
				})
				ui.Text(c, "0.0.0.0 表示所有网卡；127.0.0.1 仅本机。").
					FontSize(11).TextColor(t.TextMuted)
				ui.Row(c).Gap(8).Children(func() {
					if ui.PrimaryButton(c, "保存并应用").Clicked() {
						portValue, err := strconv.Atoi(strings.TrimSpace(portText))
						if err != nil || portValue < 1 || portValue > 65535 {
							showError(appName, "端口必须是 1-65535 之间的整数。")
							return
						}
						if err := a.applyConfig(host, portValue); err != nil {
							showError(appName, "无法应用监听设置：\n"+err.Error())
							return
						}
						win.Close()
					}
					if ui.Button(c, "取消").Clicked() {
						win.Close()
					}
				})
			})
		}),
	})
	a.settingsWin = win
	win.OnClosed(func() {
		if a.settingsWin == win {
			a.settingsWin = nil
		}
	})
}

func (a *trayApp) applyConfig(host string, port int) error {
	host = strings.TrimSpace(host)
	if host == "" {
		return errors.New("监听地址不能为空")
	}
	if port < 1 || port > 65535 {
		return fmt.Errorf("端口 %d 超出 1-65535", port)
	}

	a.applyMu.Lock()
	defer a.applyMu.Unlock()

	a.mu.Lock()
	oldHost, oldPort := a.host, a.port
	oldServer := a.server
	a.mu.Unlock()

	if host == oldHost && port == oldPort {
		if err := a.save(appConfig{Host: host, Port: port}); err != nil {
			return fmt.Errorf("保存配置：%w", err)
		}
		a.refreshTray()
		return nil
	}

	stopBridgeServer(oldServer)
	newServer, err := a.startServer(host, port)
	if err != nil {
		rollback, rollbackErr := a.startServer(oldHost, oldPort)
		a.mu.Lock()
		a.server = rollback
		a.host = oldHost
		a.port = oldPort
		a.mu.Unlock()
		if rollbackErr != nil {
			return fmt.Errorf("无法监听 %s:%d：%v；恢复原监听 %s:%d 也失败：%v",
				host, port, err, oldHost, oldPort, rollbackErr)
		}
		return fmt.Errorf("无法监听 %s:%d：%v（已恢复原监听）", host, port, err)
	}

	a.mu.Lock()
	a.server = newServer
	a.host = host
	a.port = port
	a.mu.Unlock()

	if err := a.save(appConfig{Host: host, Port: port}); err != nil {
		log.Printf("save config: %v", err)
		showError(appName, "监听已更新，但保存配置失败：\n"+err.Error())
	}
	a.refreshTray()
	return nil
}

func (a *trayApp) save(cfg appConfig) error {
	if a.saveConfig != nil {
		return a.saveConfig(cfg)
	}
	return saveConfig(cfg)
}

func (a *trayApp) startServer(host string, port int) (*bridgeServer, error) {
	var lastErr error
	for range 8 {
		server, err := newBridgeServer(a.mouse)
		if err != nil {
			return nil, err
		}
		if err := server.Start(host, port); err == nil {
			return server, nil
		} else {
			server.releaseInput()
			lastErr = err
		}
		// A just-closed listener may need a moment on Windows.
		time.Sleep(50 * time.Millisecond)
	}
	return nil, lastErr
}

func stopBridgeServer(server *bridgeServer) {
	if server == nil {
		return
	}
	server.CloseClients()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	_ = server.Shutdown(ctx)
	cancel()
	server.releaseInput()
}

func (a *trayApp) refreshTray() {
	host, port := a.listenValues()
	phone := phoneURL(host, port)
	if a.listenItem != nil {
		a.listenItem.SetLabel(a.listenLabel())
	}
	if a.phoneItem != nil {
		a.phoneItem.SetLabel(a.phoneLabel())
	}
	if a.tray != nil {
		a.tray.SetToolTip(appName + " · " + phone)
	}
}

func (a *trayApp) listenValues() (string, int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.host, a.port
}

func (a *trayApp) listenLabel() string {
	host, port := a.listenValues()
	return fmt.Sprintf("监听：%s:%d", host, port)
}

func (a *trayApp) phoneLabel() string {
	return "手机访问（点击复制）：" + a.phoneURL()
}

func (a *trayApp) localURL() string {
	host, port := a.listenValues()
	return localURL(host, port)
}

func (a *trayApp) phoneURL() string {
	host, port := a.listenValues()
	return phoneURL(host, port)
}

func (a *trayApp) tooltip() string {
	return appName + " · " + a.phoneURL()
}
