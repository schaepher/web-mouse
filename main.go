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
)

func main() {
	cfg, cfgErr := loadConfig()
	if cfgErr != nil {
		log.Printf("config: %v", cfgErr)
		cfg = defaultAppConfig()
	}

	host := flag.String("host", cfg.Host, "interface to bind")
	port := flag.Int("port", cfg.Port, "HTTP and WebSocket port")
	serverOnly := flag.Bool("server-only", false, "run without the tray icon (development)")
	noOpen := flag.Bool("no-open", false, "do not open the control page on manual start")
	openSettings := flag.Bool("settings", false, "open the listen settings window on startup")
	probe := flag.Bool("probe", false, "print mouse diagnostics and exit")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("%s %s\n", appName, appVersion)
		return
	}
	if *probe {
		mouse, err := newInputController()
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

	cfg = appConfig{Host: *host, Port: *port}
	if *serverOnly {
		runServerOnly(cfg)
		return
	}
	runTray(cfg, !*noOpen, *openSettings)
}

func runServerOnly(cfg appConfig) {
	mouse, err := newInputController()
	if err != nil {
		log.Fatalf("%s: %v", appName, err)
	}
	server, err := newBridgeServer(mouse)
	if err != nil {
		log.Fatal(err)
	}
	if err := server.Start(cfg.Host, cfg.Port); err != nil {
		server.releaseInput()
		log.Fatalf("listen on %s:%d: %v", cfg.Host, cfg.Port, err)
	}
	log.Printf("%s %s", appName, appVersion)
	log.Printf("local:  %s", localURL(cfg.Host, cfg.Port))
	log.Printf("phone:  %s", phoneURL(cfg.Host, cfg.Port))
	log.Printf("screen: %dx%d", mouse.Bounds().Width, mouse.Bounds().Height)
	log.Printf("input available: %t", mouse.Info().Input.Available)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
	server.releaseInput()
}
