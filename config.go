package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"time"

	"github.com/pelletier/go-toml/v2"
)

type configDuration time.Duration

func (d *configDuration) UnmarshalText(text []byte) error {
	value, err := time.ParseDuration(string(text))
	if err != nil {
		return err
	}
	*d = configDuration(value)
	return nil
}

type config struct {
	Chown chownConfig `toml:"chown"`
	Mover moverConfig `toml:"mover"`
	Route rpcConfig   `toml:"route"`
	Prune rpcConfig   `toml:"prune"`
	Smart smartConfig `toml:"smart"`
}

type chownConfig struct {
	Path   string `toml:"path"`
	User   string `toml:"user"`
	Group  string `toml:"group"`
	DryRun bool   `toml:"dry-run"`
}

type moverConfig struct {
	Src    string `toml:"src"`
	Dst    string `toml:"dst"`
	Algo   string `toml:"algo"`
	DryRun bool   `toml:"dry-run"`
}

type rpcConfig struct {
	DryRun  bool           `toml:"dry-run"`
	Timeout configDuration `toml:"timeout"`
}

type smartConfig struct {
	Devices []string       `toml:"devices"`
	Timeout configDuration `toml:"timeout"`
}

func loadConfig() (config, error) {
	cfg := config{
		Chown: chownConfig{Path: ".", User: "jellyfin", Group: "jellyfin"},
		Mover: moverConfig{Src: ".", Dst: "/mnt/sdb/movies-hd", Algo: "sampling"},
		Route: rpcConfig{Timeout: configDuration(30 * time.Second)},
		Prune: rpcConfig{Timeout: configDuration(30 * time.Second)},
		Smart: smartConfig{
			Devices: []string{"/dev/sda", "/dev/sdb"},
			Timeout: configDuration(10 * time.Second),
		},
	}

	dir, err := os.UserConfigDir()
	if err != nil {
		// Cron and service accounts may run without HOME in the environment.
		account, lookupErr := user.Current()
		if lookupErr != nil || account.HomeDir == "" {
			return cfg, fmt.Errorf("locate user configuration directory: %w", err)
		}
		dir = filepath.Join(account.HomeDir, ".config")
	}
	path := filepath.Join(dir, "raspbibi", "config.toml")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	decoder := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return cfg, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}
