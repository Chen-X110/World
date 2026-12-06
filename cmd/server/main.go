// Headless WorldServer launcher: runs the real Go game server (maps, characters,
// AI, combat, inventory, save) plus the embedded live GM console on 127.0.0.1:8079.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"worldol-native/pkg/assets"
	"worldol-native/pkg/server"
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
	saveFlag := flag.String("saves", "", "path to save directory")
	addrFlag := flag.String("addr", "", "GM console listen addr (overrides mods/rules.json)")
	flag.Parse()

	exePath, _ := os.Executable()
	exeDir := filepath.Dir(exePath)
	assetsDir := resolveDir(*assetsFlag, "assets_pack", filepath.Join(exeDir, "assets_pack"))
	modsDir := resolveDir(*modsFlag, "mods", filepath.Join(exeDir, "mods"))
	saveDir := *saveFlag
	if saveDir == "" {
		saveDir = filepath.Join(filepath.Dir(assetsDir), "..", "saves")
	}

	res := assets.NewResolver(assets.NewLoader(assetsDir))
	ws := server.NewWorldServer(res, assetsDir, modsDir, saveDir)

	if *addrFlag != "" {
		r := ws.Rules()
		r.GmHttpAddr = *addrFlag
		_ = ws.GMUpdateRules(r)
	}
	gmURL := ws.StartWorkbenchHTTP(ws.Rules().GmHttpAddr, filepath.Join(assetsDir, "gm"))
	if gmURL == "" {
		log.Fatalf("GM workbench listen failed on %s (port in use?)", ws.Rules().GmHttpAddr)
	}
	webURL := ws.StartWebGameHTTP("127.0.0.1:8080", resolveDir("web", filepath.Join(exeDir, "web")))
	if webURL == "" {
		log.Printf("web game view listen failed on 127.0.0.1:8080 (port in use?)")
	}

	// Attach to an existing save character, otherwise create a demo one.
	ch := ws.ActiveCharacter()
	if ch == nil {
		if created, err := ws.CreateCharacter("世界旅者", "东方", "侠客", 0, 14); err == nil {
			ch, _ = ws.SelectCharacter(created.ID)
		}
	}
	if ch == nil {
		log.Fatal("no active character")
	}

	db := ws.Content()
	fmt.Printf("WorldServer ready | GM console: %s | Web game: %s\n", gmURL, webURL)
	fmt.Printf("ContentDB: %d NPC maps / %d NPCs / %d AI roster / %d exp levels\n",
		len(db.MapNPCs), db.TotalNPCs, len(db.AIRoster), len(db.ExpCurve))
	fmt.Printf("Active: %s [%s·%s] Lv.%d map#%d | save: %s\n",
		ch.Name, ch.Race, ch.Job, ch.Level, ch.MapID, filepath.Join(saveDir, "save.json"))

	// Drive the live world loop (AI movement / pathfinding) at 30Hz.
	go func() {
		t := time.NewTicker(33 * time.Millisecond)
		defer t.Stop()
		for range t.C {
			ws.TickAI(0.033)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	fmt.Println("WorldServer stopped")
}
