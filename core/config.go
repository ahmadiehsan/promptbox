package core

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type ThemeMode string

const (
	ThemeSystem ThemeMode = "system"
	ThemeLight  ThemeMode = "light"
	ThemeNight  ThemeMode = "night"
)

func (m ThemeMode) Label() string {
	switch m {
	case ThemeLight:
		return "Light"
	case ThemeNight:
		return "Night"
	}
	return "System"
}

func knownTheme(m ThemeMode) bool {
	return m == ThemeSystem || m == ThemeLight || m == ThemeNight
}

type Config struct {
	Theme ThemeMode `json:"theme"`
}

func DefaultConfig() Config { return Config{Theme: ThemeSystem} }

func LoadConfig(path string) Config {
	data, err := os.ReadFile(path)
	if err != nil {
		return DefaultConfig()
	}
	var config Config
	if err := json.Unmarshal(data, &config); err != nil || !knownTheme(config.Theme) {
		return DefaultConfig()
	}
	return config
}

func SaveConfig(path string, config Config) error {
	const op = "save settings"
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fail(op, "Couldn't save the settings.", err)
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fail(op, "Couldn't save the settings.", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fail(op, "Couldn't save the settings.", err)
	}
	return nil
}
