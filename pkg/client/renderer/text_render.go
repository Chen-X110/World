package renderer

import (
	"bytes"
	"image/color"
	"os"
	"runtime"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// FontBook renders crisp Chinese + ASCII text using system TrueType/OpenType fonts
// via Ebitengine text/v2 (Zero extra IPA bloat: SimHei/YaHei on Windows, PingFang/Heiti on iOS).
type FontBook struct {
	mu     sync.RWMutex
	src    *text.GoTextFaceSource
	faces  map[int]*text.GoTextFace
	loaded bool
}

var defaultFontBook *FontBook
var fontOnce sync.Once

func GetFontBook() *FontBook {
	fontOnce.Do(func() {
		fb := &FontBook{faces: make(map[int]*text.GoTextFace, 8)}
		fb.loadSystemCJK()
		defaultFontBook = fb
	})
	return defaultFontBook
}

func (fb *FontBook) loadSystemCJK() {
	var candidates []string
	switch runtime.GOOS {
	case "windows":
		candidates = []string{
			`C:\Windows\Fonts\simhei.ttf`,
			`C:\Windows\Fonts\msyh.ttc`,
			`C:\Windows\Fonts\simfang.ttf`,
			`C:\Windows\Fonts\STKAITI.TTF`,
		}
	case "ios", "darwin":
		candidates = []string{
			"/System/Library/Fonts/LanguageSupport/PingFang.ttc",
			"/System/Library/Fonts/Core/PingFang.ttc",
			"/System/Library/Fonts/Core/STHeiti-Medium.ttc",
			"/System/Library/Fonts/Hiragino Sans GB.ttc",
			"/System/Library/Fonts/Supplemental/Songti.ttc",
		}
	default:
		candidates = []string{
			"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
		}
	}
	for _, p := range candidates {
		raw, err := os.ReadFile(p)
		if err != nil || len(raw) == 0 {
			continue
		}
		if src, err := text.NewGoTextFaceSource(bytes.NewReader(raw)); err == nil && src != nil {
			fb.src = src
			fb.loaded = true
			return
		}
		// TTC font collections: try NewGoTextFaceSourcesFromCollection
		if srcs, err := text.NewGoTextFaceSourcesFromCollection(bytes.NewReader(raw)); err == nil && len(srcs) > 0 {
			fb.src = srcs[0]
			fb.loaded = true
			return
		}
	}
}

func (fb *FontBook) face(size int) *text.GoTextFace {
	if !fb.loaded || fb.src == nil {
		return nil
	}
	fb.mu.RLock()
	f, ok := fb.faces[size]
	fb.mu.RUnlock()
	if ok {
		return f
	}
	f = &text.GoTextFace{Source: fb.src, Size: float64(size)}
	fb.mu.Lock()
	fb.faces[size] = f
	fb.mu.Unlock()
	return f
}

func (fb *FontBook) Measure(s string, size int) (float64, float64) {
	f := fb.face(size)
	if f == nil {
		return float64(len([]rune(s)) * (size / 2)), float64(size)
	}
	return text.Measure(s, f, float64(size)*1.25)
}

func (fb *FontBook) Draw(screen *ebiten.Image, s string, x, y float64, size int, clr color.RGBA) {
	if s == "" {
		return
	}
	f := fb.face(size)
	if f == nil {
		ebitenutil.DebugPrintAt(screen, s, int(x), int(y))
		return
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(screen, s, f, op)
}

// DrawBorder draws text with a crisp 1px dark outline matching com.hz.main.GameView.drawBorderString.
func (fb *FontBook) DrawBorder(screen *ebiten.Image, s string, x, y float64, size int, fg, border color.RGBA) {
	if s == "" {
		return
	}
	f := fb.face(size)
	if f == nil {
		ebitenutil.DebugPrintAt(screen, s, int(x), int(y))
		return
	}
	for _, d := range [4][2]float64{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		op := &text.DrawOptions{}
		op.GeoM.Translate(x+d[0], y+d[1])
		op.ColorScale.ScaleWithColor(border)
		text.Draw(screen, s, f, op)
	}
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(fg)
	text.Draw(screen, s, f, op)
}

// DrawCentered draws horizontally centered outlined text around cx.
func (fb *FontBook) DrawCentered(screen *ebiten.Image, s string, cx, y float64, size int, fg, border color.RGBA) {
	w, _ := fb.Measure(s, size)
	fb.DrawBorder(screen, s, cx-w/2, y, size, fg, border)
}

// DrawWrapped wraps Chinese/ASCII text to maxW pixels and draws line by line.
func (fb *FontBook) DrawWrapped(screen *ebiten.Image, s string, x, y, maxW float64, size int, fg color.RGBA) float64 {
	if s == "" {
		return y
	}
	lineH := float64(size) + 4
	runes := []rune(s)
	cur := ""
	curY := y
	for _, r := range runes {
		if r == '\n' {
			fb.Draw(screen, cur, x, curY, size, fg)
			cur = ""
			curY += lineH
			continue
		}
		next := cur + string(r)
		w, _ := fb.Measure(next, size)
		if w > maxW && cur != "" {
			fb.Draw(screen, cur, x, curY, size, fg)
			cur = string(r)
			curY += lineH
		} else {
			cur = next
		}
	}
	if cur != "" {
		fb.Draw(screen, cur, x, curY, size, fg)
		curY += lineH
	}
	return curY
}
