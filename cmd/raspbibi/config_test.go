package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	cfg, err := loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := time.Duration(cfg.Route.Timeout); got != 30*time.Second {
		t.Fatalf("default route timeout = %v, want 30s", got)
	}

	if err := os.WriteFile(path, []byte("[route]\ntimeout = \"42s\"\n"), 0644); err != nil {
		t.Fatal(err)
	}
	cfg, err = loadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := time.Duration(cfg.Route.Timeout); got != 42*time.Second {
		t.Errorf("configured route timeout = %v, want 42s", got)
	}
	if got := time.Duration(cfg.Prune.Timeout); got != 30*time.Second {
		t.Errorf("omitted prune timeout = %v, want 30s", got)
	}
}
