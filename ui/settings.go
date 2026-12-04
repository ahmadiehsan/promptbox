package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gioui.org/layout"
	"gioui.org/widget"

	"promptbox/core"
)

type settingsState struct {
	importPath widget.Editor
	notice     string
	failed     bool
}

var themeChoices = []core.ThemeMode{core.ThemeSystem, core.ThemeLight, core.ThemeNight}

func themeIcon(mode core.ThemeMode) Icon {
	switch mode {
	case core.ThemeLight:
		return iconThemeLight
	case core.ThemeNight:
		return iconThemeNight
	}
	return iconThemeSystem
}

func (w *Workspace) settingsView(gtx layout.Context) layout.Dimensions {
	t := w.theme
	p := t.Palette
	for _, mode := range themeChoices {
		if w.clicks.at("theme-%s", mode).Clicked(gtx) {
			w.setTheme(mode)
		}
	}
	export := w.clicks.at("export")
	if export.Clicked(gtx) {
		w.runExport()
	}
	importButton := w.clicks.at("import")
	if importButton.Clicked(gtx) {
		w.startImport()
	}
	w.settings.importPath.SingleLine = true

	return w.panelView(gtx, "Settings", "close-settings", func(gtx layout.Context) layout.Dimensions {
		return column(0,
			rigid(func(gtx layout.Context) layout.Dimensions {
				return w.settingsGroup(gtx, "Theme",
					func(gtx layout.Context) layout.Dimensions {
						options := make([]layout.FlexChild, 0, len(themeChoices))
						for _, mode := range themeChoices {
							options = append(options, rigid(func(gtx layout.Context) layout.Dimensions {
								return w.themeOption(gtx, mode)
							}))
						}
						return inset{top: 10}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
							return gapFlex{axis: layout.Horizontal, gap: 8, alignment: layout.Middle}.layout(gtx, options...)
						})
					},
					"System follows the operating system's light/dark preference. The choice is remembered between runs.",
				)
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return w.settingsGroup(gtx, "Data", nil,
					"Export writes a snapshot: every category, its prompts, their variable settings and Trash. Import replaces everything with a snapshot.")
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return inset{top: 12}.layout(gtx, row(8,
					rigid(func(gtx layout.Context) layout.Dimensions {
						return t.Button(gtx, Button{Label: "Export", Click: export})
					}),
					grow(),
				))
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				return inset{top: 8}.layout(gtx, row(8,
					layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						return w.importPathField(gtx)
					}),
					rigid(func(gtx layout.Context) layout.Dimensions {
						dims := t.Button(gtx, Button{Label: "Import", Click: importButton})
						w.deferPopoverAt(gtx, "import")
						return dims
					}),
				))
			}),
			rigid(func(gtx layout.Context) layout.Dimensions {
				if w.settings.notice == "" {
					return layout.Dimensions{}
				}
				colour := p.Muted2
				if w.settings.failed {
					colour = p.Danger
				}
				return inset{top: 6}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
					return t.Layout(gtx, t.text(12.5, colour).wrap(3, 1.5), w.settings.notice)
				})
			}),
		)(gtx)
	})
}

func (w *Workspace) importPathField(gtx layout.Context) layout.Dimensions {
	p := w.theme.Palette
	return w.textField(gtx, textFieldSpec{
		editor:      &w.settings.importPath,
		anchor:      "focus-import-path",
		hint:        "Path to a Promptbox export",
		size:        13,
		metrics:     fieldControl,
		background:  p.Surface,
		border:      p.Border2,
		borderWidth: 1,
	})
}

// settingsGroup is a `.set-group`: a quiet heading, the controls, and the note
// that explains them.
func (w *Workspace) settingsGroup(gtx layout.Context, title string, controls layout.Widget, note string) layout.Dimensions {
	t := w.theme
	p := t.Palette
	return inset{top: 26}.layout(gtx, column(0,
		rigid(func(gtx layout.Context) layout.Dimensions {
			return t.Layout(gtx, t.text(13, p.Muted).bold(true), title)
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			if controls == nil {
				return layout.Dimensions{}
			}
			return controls(gtx)
		}),
		rigid(func(gtx layout.Context) layout.Dimensions {
			return inset{top: 6}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
				return t.Layout(gtx, t.text(12.5, p.Muted2).wrap(4, 1.5), note)
			})
		}),
	))
}

func (w *Workspace) themeOption(gtx layout.Context, mode core.ThemeMode) layout.Dimensions {
	t := w.theme
	p := t.Palette
	click := w.clicks.at("theme-%s", mode)
	on := w.config.Theme == mode

	background, borderColor, label, marker := p.Surface, p.Border2, p.Text2, p.Muted
	switch {
	case on:
		background, borderColor, label, marker = p.AccentSoft, p.AccentBorder, p.Accent2, p.Accent
	case click.Hovered():
		background, borderColor = p.Hover2, p.Faint
	}
	icon := themeIcon(mode)
	return pressArea(gtx, click, func(gtx layout.Context) layout.Dimensions {
		gtx.Constraints.Min.X = 0
		return surface{
			background:  background,
			border:      borderColor,
			borderWidth: 1,
			radius:      9,
			height:      32,
			padding:     inset{left: 12 - 1, right: 12 - 1},
		}.layout(gtx, func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = 0
			return gapFlex{axis: layout.Horizontal, gap: 7, alignment: layout.Middle,
				spacing: layout.SpaceSides}.layout(gtx,
				rigid(iconWidget(icon, marker)),
				rigid(func(gtx layout.Context) layout.Dimensions {
					return t.Layout(gtx, t.text(13, label).bold(on), mode.Label())
				}),
			)
		})
	})
}

// setTheme records the choice and leaves the palette to the next frame, so a
// frame is never drawn half in one theme and half in the other.
func (w *Workspace) setTheme(mode core.ThemeMode) {
	w.config.Theme = mode
	w.mu.Lock()
	w.themeMode = mode
	w.mu.Unlock()
	w.touch()
	w.fail(core.SaveConfig(w.configPath, w.config))
}

func (w *Workspace) exportPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return core.ExportFileName(timeNow())
	}
	return filepath.Join(home, core.ExportFileName(timeNow()))
}

func (w *Workspace) runExport() {
	path := w.exportPath()
	file, err := os.Create(path)
	if err != nil {
		w.fail(err)
		return
	}
	exportErr := w.store.Export(file)
	closeErr := file.Close()
	if w.fail(errors.Join(exportErr, closeErr)) {
		return
	}
	w.settings.notice = "Exported to " + path
	w.settings.failed = false
}

func (w *Workspace) startImport() {
	path := strings.TrimSpace(w.settings.importPath.Text())
	if path == "" {
		w.settings.notice = "Name the snapshot to import."
		w.settings.failed = true
		return
	}
	counts, err := w.store.Counts()
	if w.fail(err) {
		return
	}
	if counts.Empty() {
		w.performImport(path)
		return
	}
	w.popover.openConfirm("import",
		fmt.Sprintf("Import replaces everything. %s and %s will be lost.",
			plural(counts.Categories, "category"), plural(counts.Prompts, "prompt")),
		"Import",
		func() { w.performImport(path) })
}

func (w *Workspace) performImport(path string) {
	file, err := os.Open(path)
	if err != nil {
		w.settings.notice = "That file is not a Promptbox export."
		w.settings.failed = true
		return
	}
	if err := w.store.Import(file); err != nil {
		_ = file.Close()
		w.settings.notice = "That file is not a Promptbox export."
		w.settings.failed = true
		return
	}
	if err := file.Close(); err != nil {
		w.fail(err)
		return
	}
	w.settings.notice = "Imported from " + path
	w.settings.failed = false
	w.goHome()
}

func plural(count int, noun string) string {
	if count == 1 {
		return fmt.Sprintf("1 %s", noun)
	}
	return fmt.Sprintf("%d %ss", count, noun)
}
