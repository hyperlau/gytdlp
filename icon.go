package main

import (
	_ "embed"
	"fyne.io/fyne/v2"
)

//go:embed assets/icon.png
var iconData []byte

var appIcon = fyne.NewStaticResource("gytdlp.png", iconData)
