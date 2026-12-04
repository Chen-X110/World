package mobile

import (
	"path/filepath"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/mobile"

	"worldol-native/pkg/client"
)

var (
	bootOnce sync.Once
	appInst  *client.App
)

// Init is called once from Swift AppDelegate with the iOS App Bundle resource path
// and the writable Documents directory before presenting EbitenViewController.
func Init(bundleResourceDir, documentsDir string) {
	bootOnce.Do(func() {
		assetsDir := filepath.Join(bundleResourceDir, "assets_pack")
		modsDir := filepath.Join(bundleResourceDir, "mods")
		_ = documentsDir // Phase 2: writable save directory
		appInst = client.NewApp(assetsDir, modsDir)
		mobile.SetGame(appInst)
	})
}

// Dummy keeps gomobile/ebitenmobile export table valid.
func Dummy() {}
