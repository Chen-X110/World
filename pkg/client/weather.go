package client

import (
	"image/color"
	"math/rand"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// snowFlake matches com.hz.main.Weather (Weather.java:27-31, 169-187, 292-335):
// 40 soft white 6x6 rounded cross snowflakes drifting gently down over winter/holiday maps.
type snowFlake struct {
	x, y     float32
	vx, vy   float32
	targetY  float32
}

type WeatherSystem struct {
	active bool
	mapID  int
	flakes []snowFlake
	sub    int
}

func isSnowMap(mapID int, mapName string) bool {
	if mapID == 14 { // 新月古镇广场 (winter/Christmas square matching base.apk.1.1)
		return true
	}
	return strings.Contains(mapName, "雪") || strings.Contains(mapName, "冰") || strings.Contains(mapName, "冬")
}

func (ws *WeatherSystem) SyncMap(mapID int, mapName string) {
	if ws.mapID == mapID && ws.active == isSnowMap(mapID, mapName) {
		return
	}
	ws.mapID = mapID
	ws.active = isSnowMap(mapID, mapName)
	ws.flakes = nil
	if !ws.active {
		return
	}
	ws.flakes = make([]snowFlake, 0, 40)
	for i := 0; i < 40; i++ {
		ws.flakes = append(ws.flakes, spawnSnowFlake(true))
	}
}

func spawnSnowFlake(initial bool) snowFlake {
	x := float32(rand.Intn(LogicalWidth))
	var y float32
	if initial {
		y = float32(rand.Intn(LogicalHeight))
	} else {
		y = float32(-rand.Intn(40) - 4)
	}
	vx := float32(rand.Intn(3)-1) * 0.35
	vy := 0.55 + rand.Float32()*0.45
	targetY := float32(LogicalHeight - 20 - rand.Intn(180))
	if targetY < y+80 {
		targetY = float32(LogicalHeight)
	}
	return snowFlake{x: x, y: y, vx: vx, vy: vy, targetY: targetY}
}

func (ws *WeatherSystem) Update() {
	if !ws.active {
		return
	}
	for i := range ws.flakes {
		f := &ws.flakes[i]
		f.x += f.vx
		f.y += f.vy
		if f.y >= f.targetY || f.y >= LogicalHeight+6 || f.x < -8 || f.x > LogicalWidth+8 {
			ws.flakes[i] = spawnSnowFlake(false)
		}
	}
}

// Draw renders exact Weather.java:183-186 6x6 rounded white snowflakes:
//   fillRect(x-1, y-1, 4, 4) + fillRect(x, y-2, 2, 6) + fillRect(x-2, y, 6, 2)
func (ws *WeatherSystem) Draw(screen *ebiten.Image) {
	if !ws.active {
		return
	}
	snowClr := color.RGBA{254, 255, 255, 225}
	for i := range ws.flakes {
		x := float32(int(ws.flakes[i].x))
		y := float32(int(ws.flakes[i].y))
		vector.DrawFilledRect(screen, x-1, y-1, 4, 4, snowClr, false)
		vector.DrawFilledRect(screen, x, y-2, 2, 6, snowClr, false)
		vector.DrawFilledRect(screen, x-2, y, 6, 2, snowClr, false)
	}
}
