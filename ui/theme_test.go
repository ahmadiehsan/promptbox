package ui

import (
	"image/color"
	"reflect"
	"testing"

	"promptbox/core"
)

// Both themes must be complete: no screen may fall back to a colour that only
// works in one of them.
func TestBothThemesDefineEveryColour(t *testing.T) {
	for _, palette := range []struct {
		name    string
		palette Palette
	}{{"light", lightPalette}, {"night", nightPalette}} {
		value := reflect.ValueOf(palette.palette)
		for i := 0; i < value.NumField(); i++ {
			colour := value.Field(i).Interface().(color.NRGBA)
			if colour == (color.NRGBA{}) {
				t.Errorf("%s theme leaves %s undefined", palette.name, value.Type().Field(i).Name)
			}
		}
	}
}

func TestThemesDifferFromEachOther(t *testing.T) {
	if lightPalette.Surface == nightPalette.Surface {
		t.Fatal("the two themes share a background")
	}
}

func TestSystemFollowsTheDesktopAndTheOthersIgnoreIt(t *testing.T) {
	if NewTheme(core.ThemeSystem, true).Dark != true {
		t.Error("System did not follow a dark desktop")
	}
	if NewTheme(core.ThemeSystem, false).Dark != false {
		t.Error("System did not follow a light desktop")
	}
	if NewTheme(core.ThemeLight, true).Dark != false {
		t.Error("Light followed the desktop")
	}
	if NewTheme(core.ThemeNight, false).Dark != true {
		t.Error("Night followed the desktop")
	}
}
