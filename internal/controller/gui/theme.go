package gui

import (
	"image/color"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

var (
	colorAdditional  = color.NRGBA{R: 0x7F, G: 0xFF, B: 0x00, A: 0xFF}
	colorAccent      = color.NRGBA{R: 0x00, G: 0xFA, B: 0x9A, A: 0xFF}
	colorBigDiscount = color.NRGBA{R: 0x2E, G: 0x8B, B: 0x57, A: 0xFF}
	colorOutOfStock  = color.NRGBA{R: 0xAD, G: 0xD8, B: 0xE6, A: 0xFF}
	colorWhite       = color.White
	colorBlack       = color.Black
	colorRed         = color.NRGBA{R: 0xFF, A: 0xFF}
)

type styleTheme struct {
	fyne.Theme
	fonts map[fyne.TextStyle]fyne.Resource
}

func NewTheme() fyne.Theme {
	return &styleTheme{Theme: theme.DefaultTheme(), fonts: loadTimesNewRoman()}
}

func (t *styleTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNamePrimary:
		return colorAccent
	case theme.ColorNameForegroundOnPrimary:
		return colorBlack
	case theme.ColorNameBackground, theme.ColorNameInputBackground, theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return colorWhite
	case theme.ColorNameForeground:
		return colorBlack
	}
	return t.Theme.Color(name, theme.VariantLight)
}

func (t *styleTheme) Font(style fyne.TextStyle) fyne.Resource {
	if font, ok := t.fonts[fyne.TextStyle{Bold: style.Bold, Italic: style.Italic}]; ok {
		return font
	}
	return t.Theme.Font(style)
}

func loadTimesNewRoman() map[fyne.TextStyle]fyne.Resource {
	dir, files := fontFiles()
	fonts := make(map[fyne.TextStyle]fyne.Resource)
	for style, name := range files {
		if font, err := fyne.LoadResourceFromPath(filepath.Join(dir, name)); err == nil {
			fonts[style] = font
		}
	}
	return fonts
}

// The fonts ship with the system, so the application does not bundle Times New Roman.
func fontFiles() (string, map[fyne.TextStyle]string) {
	if windows := os.Getenv("WINDIR"); windows != "" {
		return filepath.Join(windows, "Fonts"), map[fyne.TextStyle]string{
			{}:                         "times.ttf",
			{Bold: true}:               "timesbd.ttf",
			{Italic: true}:             "timesi.ttf",
			{Bold: true, Italic: true}: "timesbi.ttf",
		}
	}
	return "/System/Library/Fonts/Supplemental", map[fyne.TextStyle]string{
		{}:                         "Times New Roman.ttf",
		{Bold: true}:               "Times New Roman Bold.ttf",
		{Italic: true}:             "Times New Roman Italic.ttf",
		{Bold: true, Italic: true}: "Times New Roman Bold Italic.ttf",
	}
}
