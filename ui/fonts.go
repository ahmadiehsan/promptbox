package ui

import (
	"os"
	"path/filepath"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/font/opentype"
)

const (
	faceUI   = font.Typeface("UI")
	faceMono = font.Typeface("Mono")
)

// The font stack is walked until a family is installed. These lists are that
// walk, expressed as the file names the families ship under, so the application
// picks the first face that is present.
var sansCandidates = [][2]string{
	{"Inter-Regular", "Inter-Bold"},
	{"InterVariable", "InterVariable"},
	{"Roboto-Regular", "Roboto-Bold"},
	{"LiberationSans-Regular", "LiberationSans-Bold"},
	{"Arimo-Regular", "Arimo-Bold"},
	{"DejaVuSans", "DejaVuSans-Bold"},
}

var monoCandidates = [][2]string{
	{"DejaVuSansMono", "DejaVuSansMono-Bold"},
	{"LiberationMono-Regular", "LiberationMono-Bold"},
}

var fontDirectories = []string{
	"/usr/share/fonts",
	"/usr/local/share/fonts",
	filepath.Join(os.Getenv("HOME"), ".local/share/fonts"),
	filepath.Join(os.Getenv("HOME"), ".fonts"),
}

func collection() []font.FontFace {
	faces := pair(faceUI, sansCandidates)
	faces = append(faces, pair(faceMono, monoCandidates)...)
	if len(faces) == 0 {
		return gofont.Collection()
	}
	return faces
}

func pair(typeface font.Typeface, candidates [][2]string) []font.FontFace {
	index := fontIndex()
	for _, candidate := range candidates {
		regular, ok := index[candidate[0]]
		if !ok {
			continue
		}
		faces := []font.FontFace{}
		if face, ok := loadFace(regular, typeface, font.Normal); ok {
			faces = append(faces, face)
		}
		if bold, ok := index[candidate[1]]; ok {
			if face, ok := loadFace(bold, typeface, font.Bold); ok {
				faces = append(faces, face)
			}
		}
		if len(faces) > 0 {
			return faces
		}
	}
	return nil
}

func loadFace(path string, typeface font.Typeface, weight font.Weight) (font.FontFace, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return font.FontFace{}, false
	}
	face, err := opentype.Parse(data)
	if err != nil {
		return font.FontFace{}, false
	}
	return font.FontFace{
		Font: font.Font{Typeface: typeface, Weight: weight},
		Face: face,
	}, true
}

var fontFiles map[string]string

func fontIndex() map[string]string {
	if fontFiles != nil {
		return fontFiles
	}
	fontFiles = map[string]string{}
	for _, root := range fontDirectories {
		_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return nil
			}
			extension := filepath.Ext(path)
			if extension != ".ttf" && extension != ".otf" {
				return nil
			}
			name := filepath.Base(path)
			name = name[:len(name)-len(extension)]
			if _, taken := fontFiles[name]; !taken {
				fontFiles[name] = path
			}
			return nil
		})
	}
	return fontFiles
}
