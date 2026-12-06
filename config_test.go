package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigDefaultsAndRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "OpenMouth", "config.json")

	missing, err := loadConfigFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if missing != defaultAppConfig() {
		t.Fatalf("missing config = %+v", missing)
	}

	want := appConfig{Host: "127.0.0.1", Port: 9090}
	if err := saveConfigTo(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := loadConfigFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("round trip = %+v, want %+v", got, want)
	}

	if err := saveConfigTo(path, appConfig{Host: "127.0.0.1", Port: 9091}); err != nil {
		t.Fatalf("replace existing config: %v", err)
	}
	got, err = loadConfigFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Port != 9091 || got.Host != "127.0.0.1" {
		t.Fatalf("replaced config = %+v", got)
	}
}

func TestConfigNormalizes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"host":"  ","port":0}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := loadConfigFrom(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Host != "0.0.0.0" || got.Port != 8080 {
		t.Fatalf("normalized = %+v", got)
	}
}

func TestConfigRejectsInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"host":"localhost","port":70000}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfigFrom(path); err == nil {
		t.Fatal("invalid port was accepted")
	}
	if err := saveConfigTo(path, appConfig{Host: "localhost", Port: 70000}); err == nil {
		t.Fatal("save accepted port 70000")
	}
}
