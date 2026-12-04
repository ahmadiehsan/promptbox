package ui

import (
	"os/exec"
	"strings"
	"time"

	"promptbox/core"
)

const systemThemeInterval = 10 * time.Second

func systemPrefersDark() bool {
	out, err := exec.Command("gsettings", "get", "org.gnome.desktop.interface", "color-scheme").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "dark")
}

func (w *Workspace) watchSystemTheme() {
	go func() {
		for range time.Tick(systemThemeInterval) {
			if !w.followingSystemTheme() {
				continue
			}
			w.setSystemDark(systemPrefersDark())
		}
	}()
}

func (w *Workspace) followingSystemTheme() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.themeMode == core.ThemeSystem && w.focused
}

func (w *Workspace) setSystemDark(dark bool) {
	w.mu.Lock()
	changed := w.systemDark != dark
	w.systemDark = dark
	w.mu.Unlock()
	if changed {
		w.window.Invalidate()
	}
}

func (w *Workspace) systemIsDark() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.systemDark
}

func (w *Workspace) setFocused(focused bool) {
	w.mu.Lock()
	w.focused = focused
	w.mu.Unlock()
}

func (w *Workspace) isFocused() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.focused
}
