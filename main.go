package main

import (
	"embed"
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"log"
)

//go:embed assets
var embeddedAssets embed.FS

//go:embed assets/audio/soundtrack_1.ogg
var soundtrack1 []byte

//go:embed assets/audio/soundtrack_2.ogg
var soundtrack2 []byte

//go:embed assets/audio/soundtrack_3.ogg
var soundtrack3 []byte

func main() {
	game := NewGame()
	if err := game.Initialize(); err != nil {
		log.Fatal(err)
	}
	// Center the window on the screen
	screenW, screenH := ebiten.Monitor().Size()
	winX := (screenW - ScreenWidth) / 2
	winY := (screenH - ScreenHeight) / 2
	ebiten.SetWindowSize(ScreenWidth, ScreenHeight)
	ebiten.SetWindowTitle("Ricochet")
	ebiten.SetWindowPosition(winX, winY)
	ebiten.SetCursorMode(ebiten.CursorModeCaptured)
	// Set window icon
	iconFile, err := embeddedAssets.Open("assets/image/icon.png")
	if err == nil {
		defer iconFile.Close()
		iconImg, _, err := image.Decode(iconFile)
		if err == nil {
			ebiten.SetWindowIcon([]image.Image{iconImg})
		}
	}
	ebiten.SetTPS(60)
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
