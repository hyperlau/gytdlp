package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// 默认沿用 Fyne 对系统主题变化的监听；手动选择时只固定调色板，
// 不改动系统外观，也不阻断字体、缩放等设置的更新。
type appearanceTheme struct {
	fyne.Theme
	mode string
}

func (t appearanceTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch t.mode {
	case "light":
		variant = theme.VariantLight
	case "dark":
		variant = theme.VariantDark
	}
	return t.Theme.Color(name, variant)
}

func normalizeThemeMode(mode string) string {
	switch mode {
	case "light", "dark":
		return mode
	default:
		return "system"
	}
}

func applyAppearance(app fyne.App, mode string) {
	app.Settings().SetTheme(appearanceTheme{Theme: theme.DefaultTheme(), mode: normalizeThemeMode(mode)})
}

// 固定主题按钮的布局宽度，不让模式名称或中英文长度改变底部空间分配。
type themeButtonLayout struct{}

func (themeButtonLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var height float32
	for _, object := range objects {
		height = max(height, object.MinSize().Height)
	}
	return fyne.NewSize(180, height)
}

func (themeButtonLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, object := range objects {
		object.Move(fyne.NewPos(0, 0))
		object.Resize(fyne.NewSize(180, size.Height))
	}
}
