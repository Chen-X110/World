package assets

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
)

// PixelFont holds an official 1bpp bitmap font loaded from common/{12,14,16,18,20}.t,
// matching com.hz.string.PixelFont exactly.
type PixelFont struct {
	Size          int
	BytePerRowCJK int
	BytePerRowEN  int
	Glyphs        map[rune][]byte
}

func isASCIIFontChar(r rune) bool {
	return r >= 0x20 && r <= 0x7E
}

func ParsePixelFont(data []byte, size int) (*PixelFont, error) {
	if len(data) < 2 {
		return nil, fmt.Errorf("font %d.t: empty", size)
	}
	bprCJK := size / 8
	if size%8 != 0 {
		bprCJK++
	}
	enW := size / 2
	bprEN := enW / 8
	if enW%8 != 0 {
		bprEN++
	}
	lenCJK := bprCJK * size
	lenEN := bprEN * size

	count := int(int16(binary.BigEndian.Uint16(data[0:2])))
	if count < 0 {
		return nil, fmt.Errorf("font %d.t: negative count %d", size, count)
	}
	f := &PixelFont{
		Size:          size,
		BytePerRowCJK: bprCJK,
		BytePerRowEN:  bprEN,
		Glyphs:        make(map[rune][]byte, count),
	}
	off := 2
	for i := 0; i < count; i++ {
		if off+2 > len(data) {
			return nil, fmt.Errorf("font %d.t: truncated glyph %d header at %d", size, i, off)
		}
		r := rune(binary.BigEndian.Uint16(data[off : off+2]))
		off += 2
		need := lenCJK
		if isASCIIFontChar(r) {
			need = lenEN
		}
		if off+need > len(data) {
			return nil, fmt.Errorf("font %d.t: truncated glyph %d ('%c') body at %d", size, i, r, off)
		}
		buf := make([]byte, need)
		copy(buf, data[off:off+need])
		f.Glyphs[r] = buf
		off += need
	}
	return f, nil
}

// RenderGlyph rasterizes a single rune into an RGBA image using fg color (and optional 1px outline).
func (f *PixelFont) RenderGlyph(r rune, fg color.RGBA) *image.RGBA {
	bits, ok := f.Glyphs[r]
	if !ok {
		return nil
	}
	w := f.Size
	bpr := f.BytePerRowCJK
	if isASCIIFontChar(r) {
		w = f.Size / 2
		bpr = f.BytePerRowEN
	}
	img := image.NewRGBA(image.Rect(0, 0, w, f.Size))
	for y := 0; y < f.Size; y++ {
		rowStart := y * bpr
		for x := 0; x < w; x++ {
			b := bits[rowStart+(x>>3)]
			if (b & (0x80 >> uint(x&7))) != 0 {
				img.SetRGBA(x, y, fg)
			}
		}
	}
	return img
}
