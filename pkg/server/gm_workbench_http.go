package server

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// StartWorkbenchHTTP serves the full assets/gm workbench bound to the LIVE
// in-memory WorldServer. Unlike a standalone save-file editor, every mutation
// here hits the running world (active character + map + AI) and persists via
// the server's own save pipeline.
func (ws *WorldServer) StartWorkbenchHTTP(addr, gmDir string) string {
	if addr == "" {
		addr = "127.0.0.1:8079"
	}
	if gmDir == "" {
		gmDir = filepath.Join(ws.assetsDir, "gm")
	}
	mux := http.NewServeMux()

	// --- static workbench assets ---
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == "/" {
			p = "/index.html"
		}
		rel := strings.TrimPrefix(p, "/")
		full := filepath.Join(gmDir, filepath.FromSlash(rel))
		absGM, _ := filepath.Abs(gmDir)
		absFull, _ := filepath.Abs(full)
		if !strings.HasPrefix(absFull, absGM) {
			http.Error(w, "forbidden", 403)
			return
		}
		raw, err := os.ReadFile(full)
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		lower := strings.ToLower(full)
		switch {
		case strings.HasSuffix(lower, ".html"):
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		case strings.HasSuffix(lower, ".js"):
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		case strings.HasSuffix(lower, ".json"):
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		case strings.HasSuffix(lower, ".css"):
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		default:
			w.Header().Set("Content-Type", "application/octet-stream")
		}
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(raw)
	})

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "service": "worldol-live-world", "engine": "go"})
	})

	// --- live-world GET endpoints ---
	mux.HandleFunc("/admin/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, ws.AdminState())
	})
	mux.HandleFunc("/admin/sessions", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "sessions": ws.AdminState()["characters"]})
	})
	mux.HandleFunc("/admin/export", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, ws.AdminExport())
	})
	mux.HandleFunc("/admin/pets", func(w http.ResponseWriter, r *http.Request) {
		id := charIDFromQuery(r)
		c := ws.adminChar(id)
		pets := []map[string]any{}
		if c != nil && c.PetName != "" {
			pets = append(pets, map[string]any{"petID": c.PetSprID, "name": c.PetName, "level": c.PetLevel})
		}
		writeJSON(w, map[string]any{"ok": true, "pets": pets})
	})
	mux.HandleFunc("/admin/skills", func(w http.ResponseWriter, r *http.Request) {
		id := charIDFromQuery(r)
		c := ws.adminChar(id)
		skills := []map[string]any{}
		if c != nil {
			for k, v := range c.SkillRanks {
				n, _ := strconv.Atoi(k)
				skills = append(skills, map[string]any{"skillID": n, "level": v})
			}
		}
		writeJSON(w, map[string]any{"ok": true, "skills": skills})
	})
	mux.HandleFunc("/admin/world", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"ok": true, "npcMaps": len(ws.content.MapNPCs), "npcs": ws.content.TotalNPCs,
			"aiRoster": len(ws.content.AIRoster), "liveAI": len(ws.LiveAIPlayers()),
			"npcsOnMap": len(ws.CurrentMapNPCs()), "levels": len(ws.content.ExpCurve),
		})
	})

	// --- live-world POST endpoints (mutate running world) ---
	mux.HandleFunc("/admin/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", 405)
			return
		}
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		id := adminInt(b["characterID"])
		if id == 0 {
			id = adminInt(b["characterId"])
		}
		path := r.URL.Path
		var err error
		switch path {
		case "/admin/setlevel":
			err = ws.AdminSetLevel(id, adminInt(b["level"]))
		case "/admin/attributes":
			err = ws.AdminSetAttributes(id, b)
		case "/admin/money":
			err = ws.AdminSetMoney(id, b)
		case "/admin/vip":
			err = ws.AdminSetVip(id, b)
		case "/admin/grant":
			err = ws.AdminGrantItem(id, adminInt(b["definitionID"]), adminInt(b["count"]))
		case "/admin/pet":
			err = ws.AdminSetPet(id, b)
		case "/admin/skill":
			err = ws.AdminSetSkill(id, adminInt(b["skillID"]), adminInt(b["level"]))
		case "/admin/teleport":
			err = ws.AdminTeleport(id, adminInt(b["mapID"]), adminInt(b["x"]), adminInt(b["y"]))
		default:
			writeJSON(w, map[string]any{"error": "unknown endpoint: " + path}, 404)
			return
		}
		if err != nil {
			writeJSON(w, map[string]any{"error": err.Error()}, 400)
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return ""
	}
	go func() { _ = http.Serve(ln, mux) }()
	return "http://" + ln.Addr().String()
}

func charIDFromQuery(r *http.Request) int {
	for _, k := range []string{"characterID", "characterId", "id"} {
		if v := r.URL.Query().Get(k); v != "" {
			n, _ := strconv.Atoi(v)
			if n > 0 {
				return n
			}
		}
	}
	return 0
}

func writeJSON(w http.ResponseWriter, v any, status ...int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if len(status) > 0 {
		w.WriteHeader(status[0])
	}
	_ = json.NewEncoder(w).Encode(v)
}
