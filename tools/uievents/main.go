// uievents dumps a .ui tree with the fields the client needs for live binding:
// widget type, event id (vmData[19]), absolute rect after layout, icon set/frame,
// bar values and any static text. Used to wire the official 211.ui HUD skin.
//
//	uievents <uiID> [screenW=320] [screenH=568]
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"worldol-native/pkg/assets"
	"worldol-native/pkg/client/renderer"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: uievents <uiID> [w] [h]")
		os.Exit(1)
	}
	id, _ := strconv.Atoi(os.Args[1])
	w, h := 320, 568
	mode := ""
	if len(os.Args) > 2 {
		if os.Args[2] == "lib" {
			mode = "lib"
		} else {
			w, _ = strconv.Atoi(os.Args[2])
		}
	}
	if len(os.Args) > 3 && mode == "" {
		h, _ = strconv.Atoi(os.Args[3])
	}
	assetsDir := os.Getenv("WORLDOL_ASSETS")
	if assetsDir == "" {
		assetsDir = "assets_pack"
	}
	res := assets.NewResolver(assets.NewLoader(assetsDir))
	atlas := renderer.NewUIAtlas(res)
	if mode == "lib" {
		f, err := res.LoadUI(id)
		if err != nil {
			fmt.Println("load:", err)
			os.Exit(1)
		}
		fmt.Printf("library templates: %d\n", len(f.Library))
		for i := range f.Library {
			if lu, err := renderer.NewLiveUI(res, atlas, id, w, h); err == nil {
				if n := lu.CloneLib(i); n != nil {
					fmt.Printf("--- lib[%d] %dx%d type=%d ct=%v st=%v corner=%d ---\n", i, n.VmData[4], n.VmData[5], n.Type, n.ColorTable, n.ShadeTable, n.CornerSetID)
					dump(n, 0)
				}
			}
		}
		return
	}
	lu, err := renderer.NewLiveUI(res, atlas, id, w, h)
	if err != nil {
		fmt.Println("load:", err)
		os.Exit(1)
	}
	lu.Layout()
	dump(lu.Root, 0)
	_ = filepath.Join
}

func dump(n *renderer.UINode, depth int) {
	if n == nil {
		return
	}
	pad := strings.Repeat("  ", depth)
	extra := ""
	if n.IconImgID > 0 {
		extra += fmt.Sprintf(" icon=%d/%d", n.IconImgID, n.IconFrame)
	}
	if n.Type == assets.WidgetGGameBar {
		extra += fmt.Sprintf(" bar=%d/%d bg=%v fg=%v", n.BarCur, n.BarMax, n.BarBg, n.BarFg)
	}
	if n.Text != "" {
		extra += fmt.Sprintf(" text=%q", n.Text)
	}
	if n.NumText != "" {
		extra += fmt.Sprintf(" num=%q", n.NumText)
	}
	fmt.Printf("%s%-14s ev=%-6d %3d,%-3d %3dx%-3d%s\n", pad, n.Type, n.VmData[19], n.AbsX, n.AbsY, n.VmData[4], n.VmData[5], extra)
	for _, c := range n.Children {
		dump(c, depth+1)
	}
}
