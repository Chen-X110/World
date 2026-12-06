package server

import (
	"bytes"
	"encoding/json"
	"image/png"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
)

// StartWebGameHTTP serves a browser-rendered view of the LIVE world: the real
// map decoded from base assets (rendered to PNG server-side) plus live entities
// (player, NPCs, roaming AI) as JSON. Clicks drive the real WorldServer.
func (ws *WorldServer) StartWebGameHTTP(addr, webDir string) string {
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == "/" {
			p = "/index.html"
		}
		raw, err := os.ReadFile(filepath.Join(webDir, filepath.FromSlash(p)))
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(raw)
	})

	// live world snapshot: player + NPCs + AI + map meta
	mux.HandleFunc("/game/state", func(w http.ResponseWriter, r *http.Request) {
		ws.mu.RLock()
		ch := cloneCharacter(ws.activeChar)
		m := ws.activeMap
		ai := make([]LiveAIPlayer, len(ws.liveAI))
		for i, a := range ws.liveAI {
			ai[i] = *a
		}
		mapID, cols, rows, tw, th := 0, 0, 0, 0, 0
		if m != nil {
			mapID, cols, rows = m.MapID, m.Cols, m.Rows
			tw, th = m.Width, m.Height
		}
		ws.mu.RUnlock()

		npcs := ws.CurrentMapNPCs()
		entities := make([]map[string]any, 0, len(npcs)+len(ai)+1)
		if ch != nil {
			entities = append(entities, map[string]any{
				"kind": "player", "name": ch.Name, "x": ch.GX*24 + 12, "y": ch.GY*24 + 12,
				"level": ch.Level, "spr": ch.SprID,
			})
		}
		for _, n := range npcs {
			// NPCDef coordinates are already in pixel space in the Go model.
			entities = append(entities, map[string]any{
				"kind": "npc", "name": n.Name, "id": n.ID, "x": n.X, "y": n.Y,
			})
		}
		for _, a := range ai {
			entities = append(entities, map[string]any{
				"kind": "ai", "name": a.Name, "x": int(a.PX), "y": int(a.PY),
				"level": a.Level, "job": a.JobName,
			})
		}
		writeJSON(w, map[string]any{
			"ok": true,
			"map": map[string]any{
				"id": mapID, "name": ws.mapName(mapID), "cols": cols, "rows": rows,
				"width": tw, "height": th, "tile": 24,
			},
			"player": ch, "entities": entities,
			"world": map[string]any{
				"npcs": ws.content.TotalNPCs, "maps": len(ws.content.MapNPCs),
				"aiRoster": len(ws.content.AIRoster), "liveAI": len(ai),
			},
		})
	})

	// map background PNG (cached per map id while it stays active)
	mux.HandleFunc("/game/map.png", func(w http.ResponseWriter, r *http.Request) {
		ws.mu.RLock()
		m := ws.activeMap
		ws.mu.RUnlock()
		if m == nil {
			http.Error(w, "no active map", 404)
			return
		}
		img := RenderMapPNG(ws.res, m)
		if img == nil {
			http.Error(w, "render failed", 500)
			return
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(buf.Bytes())
	})

	// move player by grid coords (click-to-move) or teleport to a map
	mux.HandleFunc("/game/move", func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		if mid := adminInt(b["mapID"]); mid > 0 {
			if err := ws.AdminTeleport(0, mid, adminInt(b["gx"]), adminInt(b["gy"])); err != nil {
				writeJSON(w, map[string]any{"error": err.Error()}, 400)
				return
			}
			writeJSON(w, map[string]any{"ok": true})
			return
		}
		gx, gy := adminInt(b["gx"]), adminInt(b["gy"])
		ws.mu.Lock()
		if ws.activeChar != nil {
			ws.activeChar.GX, ws.activeChar.GY = gx, gy
			_ = ws.persistSaveLocked()
		}
		ws.mu.Unlock()
		writeJSON(w, map[string]any{"ok": true})
	})

	mux.HandleFunc("/game/maps", func(w http.ResponseWriter, r *http.Request) {
		ids := make([]int, 0, len(ws.content.MapNames))
		for id := range ws.content.MapNames {
			ids = append(ids, id)
		}
		sort.Ints(ids)
		list := make([]map[string]any, 0, len(ids))
		for _, id := range ids {
			list = append(list, map[string]any{"id": id, "name": ws.content.MapNames[id]})
		}
		writeJSON(w, map[string]any{"ok": true, "maps": list})
	})

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return ""
	}
	go func() { _ = http.Serve(ln, mux) }()
	return "http://" + ln.Addr().String()
}

func (ws *WorldServer) mapName(id int) string {
	if n, ok := ws.content.MapNames[id]; ok {
		return n
	}
	return "地图 #" + itoa(id)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
