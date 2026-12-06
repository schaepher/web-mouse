package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/egoist/mygo"
)

func main() {
	host := flag.String("host", "0.0.0.0", "interface to bind")
	port := flag.Int("port", 8080, "HTTP and WebSocket port")
	serverOnly := flag.Bool("server-only", false, "run without the tray icon (development)")
	noOpen := flag.Bool("no-open", false, "do not open the control page on manual start")
	probe := flag.Bool("probe", false, "print mouse diagnostics and exit")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("%s %s\n", appName, appVersion)
		return
	}
	if *probe {
		mouse, err := newMouseController()
		if err != nil {
			log.Fatalf("%s: %v", appName, err)
		}
		info := mouse.Info()
		fmt.Printf("%s %s\nscreen: %+v\ncursor: %+v\ninput: %+v\n",
			appName, appVersion, info.Screen, info.Cursor, info.Input)
		return
	}
	if *port < 1 || *port > 65535 {
		showError(appName, fmt.Sprintf("Invalid port: %d", *port))
		os.Exit(2)
	}
	if *host == "" {
		*host = "0.0.0.0"
	}

	if *serverOnly {
		runServerOnly(*host, *port)
		return
	}
	runTray(*host, *port, !*noOpen)
}

func runServerOnly(host string, port int) {
	mouse, err := newMouseController()
	if err != nil {
		log.Fatalf("%s: %v", appName, err)
	}
	server, err := newBridgeServer(mouse)
	if err != nil {
		log.Fatal(err)
	}
	if err := server.Start(host, port); err != nil {
		log.Fatalf("listen on %s:%d: %v", host, port, err)
	}
	log.Printf("%s %s", appName, appVersion)
	log.Printf("local:  %s", localURL(host, port))
	log.Printf("phone:  %s", phoneURL(host, port))
	log.Printf("screen: %dx%d", mouse.Bounds().Width, mouse.Bounds().Height)
	log.Printf("input available: %t", mouse.Info().Input.Available)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func runTray(host string, port int, openOnStart bool) {
	mygo.App.SetName(appName)
	mygo.App.SetVersion(appVersion)
	if !mygo.App.RequestSingleInstanceLock() {
		return // the running instance handles OnSecondInstance
	}
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.OnWindowAllClosed(func() {}) // tray-only app: keep running

	local := localURL(host, port)
	mygo.App.OnSecondInstance(func([]string, string) {
		_ = mygo.Shell.OpenExternal(local)
	})

	var server *bridgeServer
	var tray *mygo.Tray

	mygo.App.WhenReady(func() {
		mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
			if tray != nil {
				tray.Destroy()
			}
			if server != nil {
				server.CloseClients()
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				_ = server.Shutdown(ctx)
				cancel()
			}
		})

		mouse, err := newMouseController()
		if err != nil {
			showError(appName, "鼠标控制初始化失败：\n"+err.Error())
			mygo.App.Quit()
			return
		}
		server, err = newBridgeServer(mouse)
		if err != nil {
			showError(appName, "前端资源初始化失败：\n"+err.Error())
			mygo.App.Quit()
			return
		}
		if err := server.Start(host, port); err != nil {
			showError(appName, fmt.Sprintf("无法监听 %s:%d：\n%v", host, port, err))
			mygo.App.Quit()
			return
		}

		phone := phoneURL(host, port)
		icon, iconErr := embeddedStatic.ReadFile("static/tray-32.png")
		if iconErr != nil {
			log.Printf("tray icon: %v", iconErr)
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

		menu := mygo.NewMenu([]*mygo.MenuItem{
			{
				ID:    "open",
				Label: "打开控制页",
				Click: func(*mygo.MenuItem, *mygo.Window) {
					_ = mygo.Shell.OpenExternal(local)
				},
			},
			{
				ID:      "phone-address",
				Label:   "手机访问（点击复制）：" + phone,
				ToolTip: "复制手机访问地址",
				Click: func(*mygo.MenuItem, *mygo.Window) {
					mygo.Clipboard.WriteText(phone)
				},
			},
			mygo.Separator(),
			loginItem,
			mygo.Separator(),
			{Role: mygo.RoleQuit, Label: "退出"},
		})

		tray, err = mygo.NewTray(mygo.TrayOptions{
			ID:      "openmouth",
			Icon:    icon,
			ToolTip: appName + " · " + phone,
			Menu:    menu,
		})
		if err != nil {
			showError(appName, "创建托盘图标失败：\n"+err.Error())
			mygo.App.Quit()
			return
		}

		log.Printf("%s listening on %s (phone: %s)", appName, local, phone)
		if openOnStart && !mygo.App.WasOpenedAtLogin() {
			_ = mygo.Shell.OpenExternal(local)
		}
	})

	if err := mygo.App.Run(); err != nil {
		log.Printf("%s stopped: %v", appName, err)
		showError(appName, "OpenMouth 异常退出：\n"+err.Error())
	}
}
