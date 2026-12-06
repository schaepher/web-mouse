package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type appConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

func defaultAppConfig() appConfig {
	return appConfig{Host: "0.0.0.0", Port: 8080}
}

func configFilePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("user config directory: %w", err)
	}
	return filepath.Join(dir, appName, "config.json"), nil
}

func normalizeConfig(cfg appConfig) (appConfig, error) {
	cfg.Host = strings.TrimSpace(cfg.Host)
	if cfg.Host == "" {
		cfg.Host = "0.0.0.0"
	}
	if cfg.Port == 0 {
		cfg.Port = 8080
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return appConfig{}, fmt.Errorf("port %d is outside 1-65535", cfg.Port)
	}
	return cfg, nil
}

func loadConfig() (appConfig, error) {
	path, err := configFilePath()
	if err != nil {
		return defaultAppConfig(), err
	}
	return loadConfigFrom(path)
}

func loadConfigFrom(path string) (appConfig, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaultAppConfig(), nil
	}
	if err != nil {
		return defaultAppConfig(), fmt.Errorf("read config: %w", err)
	}
	var cfg appConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return defaultAppConfig(), fmt.Errorf("parse config: %w", err)
	}
	cfg, err = normalizeConfig(cfg)
	if err != nil {
		return defaultAppConfig(), err
	}
	return cfg, nil
}

func saveConfig(cfg appConfig) error {
	path, err := configFilePath()
	if err != nil {
		return err
	}
	return saveConfigTo(path, cfg)
}

func saveConfigTo(path string, cfg appConfig) error {
	cfg, err := normalizeConfig(cfg)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace config: %w", err)
	}
	return nil
}
