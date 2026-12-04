package core

import (
	"os"
	"path/filepath"
)

const appDir = "promptbox"

type environment struct {
	getenv func(string) string
	home   func() (string, error)
}

func osEnvironment() environment {
	return environment{getenv: os.Getenv, home: os.UserHomeDir}
}

func resolvePath(env environment, xdgVar, fallbackDir, name string) (string, error) {
	if base := env.getenv(xdgVar); base != "" {
		return filepath.Join(base, appDir, name), nil
	}
	home, err := env.home()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, filepath.FromSlash(fallbackDir), appDir, name), nil
}

func DatabasePath() (string, error) {
	return resolvePath(osEnvironment(), "XDG_DATA_HOME", ".local/share", "promptbox.db")
}

func ConfigPath() (string, error) {
	return resolvePath(osEnvironment(), "XDG_CONFIG_HOME", ".config", "config.json")
}
