package assets

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	_ "image/png"
)

// ApplyPalette replaces the PLTE chunk of an indexed PNG with WorldOL's .pl bytes,
// matching com.hz.common.Utilities.loadColorImage / parsePalette / applyPalette.
// If plData omits or corrupts the trailing 4-byte CRC, we recompute a valid PNG CRC32
// so Go's strict image/png decoder always accepts the patched image.
func ApplyPalette(pngBytes, plBytes []byte) []byte {
	if len(pngBytes) < 16 || len(plBytes) == 0 {
		return pngBytes
	}
	out := make([]byte, len(pngBytes))
	copy(out, pngBytes)

	off := 8
	limit := len(out) - 12
	for off <= limit {
		chunkLen := int(binary.BigEndian.Uint32(out[off : off+4]))
		if out[off+4] == 'P' && out[off+5] == 'L' && out[off+6] == 'T' && out[off+7] == 'E' {
			dataStart := off + 8
			maxCopy := chunkLen + 4
			if dataStart+maxCopy > len(out) {
				maxCopy = len(out) - dataStart
			}
			n := len(plBytes)
			if n > maxCopy {
				n = maxCopy
			}
			copy(out[dataStart:dataStart+n], plBytes[:n])
			// Ensure PLTE CRC32 is strictly valid for Go's image/png decoder.
			if dataStart+chunkLen+4 <= len(out) {
				sum := crc32.ChecksumIEEE(out[off+4 : dataStart+chunkLen])
				binary.BigEndian.PutUint32(out[dataStart+chunkLen:dataStart+chunkLen+4], sum)
			}
			break
		}
		if chunkLen < 0 {
			break
		}
		off += 12 + chunkLen
	}
	return out
}

// DecodeColorPNG decodes a PNG with optional .pl palette swap.
func DecodeColorPNG(pngBytes, plBytes []byte) (image.Image, error) {
	patched := ApplyPalette(pngBytes, plBytes)
	img, _, err := image.Decode(bytes.NewReader(patched))
	return img, err
}
