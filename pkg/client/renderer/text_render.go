package renderer

import (
	"bytes"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"runtime"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type deferredText struct {
	s       string
	x, y    float64
	size    int
	fg      color.RGBA
	border  color.RGBA
	hasBord bool
	center  bool
}

// FontBook renders razor-sharp Chinese + ASCII text at native HiDPI (2x = 640x1136)
// while keeping pixel art 100% crisp nearest-neighbor (matching MuMu base.apk.1.1!).
type FontBook struct {
	mu       sync.RWMutex
	src      *text.GoTextFaceSource
	path     string
	faces    map[int]*text.GoTextFace
	loaded   bool
	hiScale  float64
	deferring bool
	queue    []deferredText
}

var defaultFontBook *FontBook
var fontOnce sync.Once

func GetFontBook() *FontBook {
	fontOnce.Do(func() {
		fb := &FontBook{
			faces:   make(map[int]*text.GoTextFace, 16),
			hiScale: 1.0,
		}
		fb.loadSystemCJK()
		defaultFontBook = fb
	})
	return defaultFontBook
}

func (fb *FontBook) loadSystemCJK() {
	// Prefer the exact face the Android build of base.apk.1.1 renders with, so the
	// Windows/iOS ports measure Chinese text identically. NotoSansCJK-Regular.ttc
	// is pulled straight out of the device's /system/fonts.
	var candidates []string
	if p := os.Getenv("WORLDOL_FONT"); p != "" {
		candidates = append(candidates, p)
	}
	if dir := os.Getenv("WORLDOL_ASSETS"); dir != "" {
		candidates = append(candidates,
			filepath.Join(dir, "fonts", "NotoSansCJK-Regular.ttc"),
			filepath.Join(dir, "fonts", "DroidSansFallback.ttf"),
		)
	}
	candidates = append(candidates,
		filepath.Join("assets_pack", "fonts", "NotoSansCJK-Regular.ttc"),
		filepath.Join("assets_pack", "fonts", "DroidSansFallback.ttf"),
	)
	switch runtime.GOOS {
	case "windows":
		candidates = append(candidates,
			`C:\Windows\Fonts\msyh.ttc`,
			`C:\Windows\Fonts\simhei.ttf`,
			`C:\Windows\Fonts\simfang.ttf`,
			`C:\Windows\Fonts\STKAITI.TTF`,
		)
	case "ios", "darwin":
		candidates = append(candidates,
			"/System/Library/Fonts/LanguageSupport/PingFang.ttc",
			"/System/Library/Fonts/Core/PingFang.ttc",
			"/System/Library/Fonts/Core/STHeiti-Medium.ttc",
			"/System/Library/Fonts/Hiragino Sans GB.ttc",
		)
	default:
		candidates = append(candidates,
			"/usr/share/fonts/truetype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/opentype/noto/NotoSansCJK-Regular.ttc",
			"/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
		)
	}
	for _, p := range candidates {
		raw, err := os.ReadFile(p)
		if err != nil || len(raw) == 0 {
			continue
		}
		if os.Getenv("WORLDOL_FONT_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "font candidate %s (%d bytes)\n", p, len(raw))
		}
		if src, err := text.NewGoTextFaceSource(bytes.NewReader(raw)); err == nil && src != nil {
			fb.src = src
			fb.loaded = true
			fb.path = p
			return
		}
		if srcs, err := text.NewGoTextFaceSourcesFromCollection(bytes.NewReader(raw)); err == nil && len(srcs) > 0 {
			fb.src = srcs[0]
			fb.loaded = true
			fb.path = p
			if os.Getenv("WORLDOL_FONT_DEBUG") != "" {
				fmt.Fprintf(os.Stderr, "font collection %s -> %d faces\n", p, len(srcs))
			}
			return
		}
		if os.Getenv("WORLDOL_FONT_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "font candidate %s rejected\n", p)
		}
	}
}

// BeginHiDPI starts queuing text draw calls in logical 320x568 coords to be flushed
// directly onto the HiDPI (scale * 320x568) output buffer for crystal-clear typography.
func (fb *FontBook) BeginHiDPI(scale float64) {
	fb.hiScale = scale
	fb.deferring = true
	fb.queue = fb.queue[:0]
}

// FlushHiDPI draws all queued text directly onto the HiDPI target screen and clears the queue.
func (fb *FontBook) FlushHiDPI(hiScreen *ebiten.Image) {
	if len(fb.queue) == 0 {
		return
	}
	scale := fb.hiScale
	if scale <= 0 {
		scale = 1.0
	}
	for _, dt := range fb.queue {
		hiSize := int(float64(dt.size)*scale + 0.5)
		f := fb.face(hiSize)
		x := dt.x * scale
		y := dt.y * scale
		if f == nil {
			ebitenutil.DebugPrintAt(hiScreen, dt.s, int(x), int(y))
			continue
		}
		if dt.center {
			w, _ := text.Measure(dt.s, f, float64(hiSize)*1.25)
			x -= w / 2
		}
		if dt.hasBord {
			// Crisp 8-direction solid outline matching WorldOL GameView.drawBorderString
			o := scale * 0.85
			for _, d := range [8][2]float64{
				{-o, 0}, {o, 0}, {0, -o}, {0, o},
				{-o, -o}, {o, -o}, {-o, o}, {o, o},
			} {
				op := &text.DrawOptions{}
				op.GeoM.Translate(x+d[0], y+d[1])
				op.ColorScale.ScaleWithColor(dt.border)
				text.Draw(hiScreen, dt.s, f, op)
			}
		}
		op := &text.DrawOptions{}
		op.GeoM.Translate(x, y)
		op.ColorScale.ScaleWithColor(dt.fg)
		text.Draw(hiScreen, dt.s, f, op)
	}
	fb.queue = fb.queue[:0]
}

// EndHiDPI disables deferred HiDPI queuing.
func (fb *FontBook) EndHiDPI() {
	fb.deferring = false
	fb.queue = fb.queue[:0]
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
	if fb.deferring {
		fb.queue = append(fb.queue, deferredText{s: s, x: x, y: y, size: size, fg: clr})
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

// DrawBorder draws text with a crisp dark outline matching com.hz.main.GameView.drawBorderString.
func (fb *FontBook) DrawBorder(screen *ebiten.Image, s string, x, y float64, size int, fg, border color.RGBA) {
	if s == "" {
		return
	}
	if fb.deferring {
		fb.queue = append(fb.queue, deferredText{s: s, x: x, y: y, size: size, fg: fg, border: border, hasBord: true})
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
	if s == "" {
		return
	}
	if fb.deferring {
		fb.queue = append(fb.queue, deferredText{s: s, x: cx, y: y, size: size, fg: fg, border: border, hasBord: true, center: true})
		return
	}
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

// richSpan represents a colored run parsed from WorldOL PowerString markup (/cRRGGBB ... /p).
type richSpan struct {
	text string
	clr  color.RGBA
}

func parseRichSpans(s string, baseClr color.RGBA) []richSpan {
	var spans []richSpan
	curClr := baseClr
	start := 0
	hexByte := func(h string) (uint8, bool) {
		var v uint8
		for i := 0; i < 2; i++ {
			c := h[i]
			var d uint8
			switch {
			case c >= '0' && c <= '9':
				d = c - '0'
			case c >= 'a' && c <= 'f':
				d = c - 'a' + 10
			case c >= 'A' && c <= 'F':
				d = c - 'A' + 10
			default:
				return 0, false
			}
			v = (v << 4) | d
		}
		return v, true
	}
	for i := 0; i < len(s); {
		if s[i] == '/' && i+1 < len(s) {
			if s[i+1] == 'c' && i+8 <= len(s) {
				r, ok1 := hexByte(s[i+2 : i+4])
				g, ok2 := hexByte(s[i+4 : i+6])
				b, ok3 := hexByte(s[i+6 : i+8])
				if ok1 && ok2 && ok3 {
					if i > start {
						spans = append(spans, richSpan{text: s[start:i], clr: curClr})
					}
					curClr = color.RGBA{R: r, G: g, B: b, A: 255}
					i += 8
					start = i
					continue
				}
			} else if s[i+1] == 'p' {
				if i > start {
					spans = append(spans, richSpan{text: s[start:i], clr: curClr})
				}
				curClr = baseClr
				i += 2
				start = i
				continue
			}
		}
		i++
	}
	if start < len(s) {
		spans = append(spans, richSpan{text: s[start:], clr: curClr})
	}
	return spans
}

// DrawRichWrapped draws WorldOL PowerString (/cRRGGBB.../p) multi-color wrapped text!
func (fb *FontBook) DrawRichWrapped(screen *ebiten.Image, s string, x, y, maxW float64, size int, baseClr color.RGBA) float64 {
	return fb.DrawRichWrappedClipped(screen, s, x, y, maxW, -1e9, 1e9, size, baseClr)
}

// DrawRichWrappedClipped draws rich-colored wrapped text, only painting lines inside [clipTop, clipBot],
// and returns the final Y coordinate (used for GTextArea vertical scrolling & scrollbar thumb sizing).
func (fb *FontBook) DrawRichWrappedClipped(screen *ebiten.Image, s string, x, y, maxW, clipTop, clipBot float64, size int, baseClr color.RGBA) float64 {
	if s == "" {
		return y
	}
	spans := parseRichSpans(s, baseClr)
	lineH := float64(size) + 4
	curX := x
	curY := y
	for _, sp := range spans {
		for _, r := range []rune(sp.text) {
			if r == '\n' {
				curX = x
				curY += lineH
				continue
			}
			ch := string(r)
			cw, _ := fb.Measure(ch, size)
			if curX+cw > x+maxW && curX > x {
				curX = x
				curY += lineH
			}
			if curY >= clipTop-2 && curY+float64(size) <= clipBot+2 {
				fb.DrawBorder(screen, ch, curX, curY, size, sp.clr, color.RGBA{0, 0, 0, 210})
			}
			curX += cw
		}
	}
	return curY + lineH
}

// DrawRichCenteredLines renders newline-separated lines horizontally centered around cx (used by 216.ui 人物状态).
func (fb *FontBook) DrawRichCenteredLines(screen *ebiten.Image, s string, cx, y float64, size int, baseClr color.RGBA) float64 {
	if s == "" {
		return y
	}
	lineH := float64(size) + 5
	curY := y
	for _, line := range strings.Split(s, "\n") {
		clean := stripWorldColorTags(line)
		clr := baseClr
		if cOver, ok := extractLeadingColorTag(line); ok {
			clr = cOver
		}
		fb.DrawCentered(screen, clean, cx, curY, size, clr, color.RGBA{0, 0, 0, 220})
		curY += lineH
	}
	return curY
}

// Path reports which font file the book actually loaded, for diagnostics.
func (fb *FontBook) Path() string { return fb.path }
