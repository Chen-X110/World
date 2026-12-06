package mobile

import (
	"os"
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
		saveDir := filepath.Join(documentsDir, "saves")
		// The renderer resolves its CJK face through WORLDOL_ASSETS; on iOS the
		// bundle path is the only way to reach fonts/NotoSansCJK-Regular.ttc.
		_ = os.Setenv("WORLDOL_ASSETS", assetsDir)
		appInst = client.NewAppWithSaveDir(assetsDir, modsDir, saveDir)
		mobile.SetGame(appInst)
	})
}

// Dummy keeps gomobile/ebitenmobile export table valid.
func Dummy() {}
