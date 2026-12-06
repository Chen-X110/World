package main

import (
	"flag"
	"log"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"

	"worldol-native/pkg/client"
)

func resolveDir(candidates ...string) string {
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return c
		}
	}
	return candidates[0]
}

func main() {
	assetsFlag := flag.String("assets", "", "path to assets_pack directory")
	modsFlag := flag.String("mods", "", "path to mods directory")
	saveFlag := flag.String("saves", "", "path to the save directory")
	scaleFlag := flag.Float64("scale", 1.5, "desktop window scale factor")
	quickFlag := flag.Bool("quickstart", false, "skip login/char-select and enter the live world directly")
	flag.Parse()

	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)

	assetsDir := resolveDir(*assetsFlag, "assets_pack", filepath.Join(exeDir, "assets_pack"), `E:\Project\World\src\assets_pack`)
	modsDir := resolveDir(*modsFlag, "mods", filepath.Join(exeDir, "mods"), `E:\Project\World\src\mods`)

	ebiten.SetWindowSize(int(float64(client.LogicalWidth)*(*scaleFlag)), int(float64(client.LogicalHeight)*(*scaleFlag)))
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("世界OL · Native 60FPS (Windows 调试端)")
	ebiten.SetTPS(60)

	saveDir := *saveFlag
	if saveDir == "" {
		saveDir = filepath.Join(filepath.Dir(assetsDir), "..", "saves")
	}
	app := client.NewAppWithSaveDir(assetsDir, modsDir, saveDir)
	if *quickFlag {
		app.QuickStart()
	}
	if err := ebiten.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
