package client

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"worldol-native/pkg/client/renderer"
	"worldol-native/pkg/server"
)

// battleScene is the lightweight in-process combat view opened from NPC battle options.
// It keeps the same 320x568 logical space and 2x HiDPI font pipeline as the rest of the client.
type battleScene struct {
	ref        int
	name       string
	enemyHP    int
	enemyMaxHP int
	playerHP   int
	playerMax  int
	tick       int
	phase      int // 0=intro, 1=fight, 2=win
	log        string
	onDone     func()
}

func (w *WorldScene) startBattle(ref int) {
	ch := w.srv.ActiveCharacter()
	name := "妖怪"
	for _, npc := range w.srv.CurrentMapNPCs() {
		if npc.ID == ref && npc.Name != "" {
			name = npc.Name
			break
		}
	}
	bs := &battleScene{
		ref:        ref,
		name:       name,
		enemyMaxHP: 40 + ref%17*8,
		playerMax:  100,
		phase:      0,
		onDone:     func() {},
	}
	bs.enemyHP = bs.enemyMaxHP
	if ch != nil {
		bs.playerMax = ch.MaxHP
		if bs.playerMax <= 0 {
			bs.playerMax = 100
		}
		bs.playerHP = ch.HP
		if bs.playerHP <= 0 {
			bs.playerHP = bs.playerMax
		}
	}
	w.battle = bs
}

func (w *WorldScene) handleBattleTap(tx, ty int) {
	b := w.battle
	if b == nil {
		return
	}
	if b.phase == 0 {
		b.phase = 1
		b.log = "战斗开始！"
		return
	}
	if b.phase == 2 {
		w.battle = nil
		w.battleCooldown = 24
		if b.onDone != nil {
			b.onDone()
		}
		return
	}
	// Tap anywhere to attack once per frame-rate-limited tap.
	b.tick++
	dmg := 8 + b.tick%5
	b.enemyHP -= dmg
	if b.enemyHP <= 0 {
		b.enemyHP = 0
		b.phase = 2
		b.log = fmt.Sprintf("胜利！获得 %d 经验", 12+b.ref%9)
		w.srv.GMAddExp(int64(12 + b.ref%9))
		return
	}
	b.playerHP -= 3 + b.ref%4
	if b.playerHP <= 0 {
		b.playerHP = 0
		b.phase = 2
		b.log = "战败，返回地图"
	}
}

func (w *WorldScene) updateBattle() {
	if w.battle == nil {
		return
	}
	w.battle.tick++
}

func (w *WorldScene) drawBattle(screen *ebiten.Image) {
	b := w.battle
	if b == nil {
		return
	}
	screen.Fill(color.RGBA{18, 22, 34, 255})

	// Sky gradient stands in for the official battle backdrop while the frame assets load.
	for y := 0; y < 300; y++ {
		t := float64(y) / 300
		vector.DrawFilledRect(screen, 0, float32(y), LogicalWidth, 1,
			color.RGBA{uint8(30 + 60*t), uint8(38 + 60*t), uint8(70 + 40*t), 255}, false)
	}
	vector.DrawFilledRect(screen, 0, 300, LogicalWidth, LogicalHeight-300,
		color.RGBA{48, 62, 42, 255}, false)
	vector.StrokeLine(screen, 0, 300, LogicalWidth, 300, 1, color.RGBA{120, 150, 96, 255}, false)

	fb := renderer.GetFontBook()
	fb.DrawCentered(screen, fmt.Sprintf("战斗 · %s", b.name), LogicalWidth/2, 24, 16,
		color.RGBA{255, 232, 160, 255}, color.RGBA{0, 0, 0, 220})

	// Enemy silhouette + HP bar.
	ex, ey := float32(LogicalWidth/2), float32(190)
	vector.DrawFilledRect(screen, ex-34, ey-34, 68, 68, color.RGBA{150, 62, 62, 255}, false)
	vector.StrokeRect(screen, ex-34, ey-34, 68, 68, 2, color.RGBA{255, 190, 150, 255}, false)
	fb.DrawCentered(screen, b.name, float64(ex), float64(ey-52), 12,
		color.RGBA{255, 220, 200, 255}, color.RGBA{0, 0, 0, 200})
	drawBattleBar(screen, 56, 248, 208, 9, float64(b.enemyHP)/float64(b.enemyMaxHP), color.RGBA{210, 62, 58, 255})
	fb.DrawCentered(screen, fmt.Sprintf("%d / %d", b.enemyHP, b.enemyMaxHP), LogicalWidth/2, 262, 10,
		color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 210})

	// Player silhouette + HP bar.
	px, py := float32(LogicalWidth/2), float32(390)
	vector.DrawFilledRect(screen, px-28, py-28, 56, 56, color.RGBA{66, 112, 168, 255}, false)
	vector.StrokeRect(screen, px-28, py-28, 56, 56, 2, color.RGBA{170, 220, 255, 255}, false)
	drawBattleBar(screen, 56, 450, 208, 9, float64(b.playerHP)/float64(b.playerMax), color.RGBA{62, 176, 86, 255})

	if b.log != "" {
		fb.DrawCentered(screen, b.log, LogicalWidth/2, 478, 12,
			color.RGBA{255, 224, 120, 255}, color.RGBA{0, 0, 0, 230})
	}
	hint := "点击继续"
	if b.phase == 0 {
		hint = "点击开始战斗"
	} else if b.phase == 2 {
		hint = "点击返回地图"
	}
	fb.DrawCentered(screen, hint, LogicalWidth/2, LogicalHeight-26, 11,
		color.RGBA{210, 220, 240, 255}, color.RGBA{0, 0, 0, 220})
}

func drawBattleBar(screen *ebiten.Image, x, y, w, h int, ratio float64, fill color.RGBA) {
	if ratio < 0 {
		ratio = 0
	}
	if ratio > 1 {
		ratio = 1
	}
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), color.RGBA{12, 14, 20, 255}, false)
	if ratio > 0 {
		vector.DrawFilledRect(screen, float32(x)+1, float32(y)+1,
			float32(int(math.Round(float64(w-2)*ratio))), float32(h-2), fill, false)
	}
	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 1, color.RGBA{190, 190, 190, 255}, false)
}

// checkBattleProximity auto-starts a battle when the player walks onto a monster NPC tile.
func (w *WorldScene) checkBattleProximity() bool {
	if w.battleCooldown > 0 {
		w.battleCooldown--
		return false
	}
	ch := w.srv.ActiveCharacter()
	if ch == nil {
		return false
	}
	for _, npc := range w.srv.CurrentMapNPCs() {
		if npc.NPCType != 1 { // 1 = monster
			continue
		}
		if npc.ID <= 0 {
			continue
		}
		gx, gy := int(w.playerPX)/32, int(w.playerPY)/32
		if math.Abs(float64(gx-npc.X)) <= 0 && math.Abs(float64(gy-npc.Y)) <= 0 {
			w.startBattle(npc.ID)
			return true
		}
	}
	return false
}

var _ = server.Character{}
