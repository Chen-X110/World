package assets

import (
	"encoding/binary"
	"fmt"
)

// ParseAniFR decodes an ani/*.fr compact sprite slice file (FragmentFile.fromBytes with big=false):
//   uint8 count
//   count * { int8 id, uint8 x, uint8 y, uint8 w, uint8 h }
func ParseAniFR(data []byte) ([]FrameRect, error) {
	if len(data) < 1 {
		return nil, fmt.Errorf("ani-fr: empty payload")
	}
	count := int(data[0])
	need := 1 + count*5
	if len(data) < need {
		return nil, fmt.Errorf("ani-fr: truncated (count=%d need=%d got=%d)", count, need, len(data))
	}
	out := make([]FrameRect, count)
	off := 1
	for i := 0; i < count; i++ {
		out[i] = FrameRect{
			Index: data[off],
			X:     int16(data[off+1]),
			Y:     int16(data[off+2]),
			W:     int16(data[off+3]),
			H:     int16(data[off+4]),
		}
		off += 5
	}
	return out, nil
}

// MIDP / LCUI transform constants matching com.hz.map.GameMap & Utilities.getTranslate.
const (
	TransNone         uint8 = 0
	TransMirrorRot180 uint8 = 1
	TransMirror       uint8 = 2
	TransRot180       uint8 = 3
	TransMirrorRot270 uint8 = 4
	TransRot90        uint8 = 5
	TransRot270       uint8 = 6
	TransMirrorRot90  uint8 = 7
)

// TranslateTransform maps WorldOL wire transform codes to MIDP Sprite transform constants
// (1:1 with com.hz.common.Utilities.getTranslate).
func TranslateTransform(raw int8) uint8 {
	switch raw {
	case 1:
		return TransMirror
	case 2:
		return TransMirrorRot180
	case 3:
		return TransRot90
	case 4:
		return TransRot180
	case 5:
		return TransRot270
	case 6:
		return TransMirrorRot270
	case 7:
		return TransMirrorRot90
	default:
		return TransNone
	}
}

// MirrorTransform flips a MIDP transform horizontally (1:1 with Utilities.getTransfromAfterMirror).
func MirrorTransform(t uint8) uint8 {
	switch t {
	case 0:
		return 2
	case 1:
		return 3
	case 3:
		return 1
	case 4:
		return 5
	case 5:
		return 4
	case 6:
		return 7
	case 7:
		return 6
	default:
		return 0
	}
}

type SpriteFragmentRef struct {
	LocalID    int8
	FileNameID int16
}

type SpriteFramePart struct {
	FrLocalID int8
	PieceID   int8
	CenterX   int8
	CenterY   int8
	Transform uint8
}

type SpriteFrame struct {
	Parts []SpriteFramePart
}

type SpriteAnimStep struct {
	FrameID  uint8
	Duration int8
	XSpeed   int8
	YSpeed   int8
}

type SpriteAnimation struct {
	AnimID   int8
	CheckID  int8
	Moving   bool
	Steps    []SpriteAnimStep
}

// SpriteDef is a parsed .spr animation definition matching com.hz.sprite.GameSprite.fromBytes.
type SpriteDef struct {
	Fragments  []SpriteFragmentRef
	Frames     []SpriteFrame
	Animations []SpriteAnimation
}

func ParseSPR(data []byte) (*SpriteDef, error) {
	off := 0
	readU8 := func() (uint8, error) {
		if off >= len(data) {
			return 0, fmt.Errorf("spr: unexpected EOF at %d", off)
		}
		v := data[off]
		off++
		return v, nil
	}
	readI16 := func() (int16, error) {
		if off+2 > len(data) {
			return 0, fmt.Errorf("spr: unexpected EOF reading int16 at %d", off)
		}
		v := int16(binary.BigEndian.Uint16(data[off : off+2]))
		off += 2
		return v, nil
	}

	def := &SpriteDef{}

	// 1. Fragment file refs
	nFr, err := readU8()
	if err != nil {
		return nil, err
	}
	if nFr > 0 {
		def.Fragments = make([]SpriteFragmentRef, nFr)
		for i := 0; i < int(nFr); i++ {
			lid, err := readU8()
			if err != nil {
				return nil, err
			}
			fid, err := readI16()
			if err != nil {
				return nil, err
			}
			def.Fragments[i] = SpriteFragmentRef{LocalID: int8(lid), FileNameID: fid}
		}
	}

	// 2. Frames
	nFrames, err := readU8()
	if err != nil {
		return nil, err
	}
	if nFrames > 0 {
		def.Frames = make([]SpriteFrame, nFrames)
		for i := 0; i < int(nFrames); i++ {
			nParts, err := readU8()
			if err != nil {
				return nil, err
			}
			if nParts > 0 {
				parts := make([]SpriteFramePart, nParts)
				for j := 0; j < int(nParts); j++ {
					frID, err := readU8()
					if err != nil {
						return nil, err
					}
					pieceID, err := readU8()
					if err != nil {
						return nil, err
					}
					cx, err := readU8()
					if err != nil {
						return nil, err
					}
					cy, err := readU8()
					if err != nil {
						return nil, err
					}
					tr, err := readU8()
					if err != nil {
						return nil, err
					}
					parts[j] = SpriteFramePart{
						FrLocalID: int8(frID),
						PieceID:   int8(pieceID),
						CenterX:   int8(cx),
						CenterY:   int8(cy),
						Transform: TranslateTransform(int8(tr)),
					}
				}
				def.Frames[i].Parts = parts
			}
		}
	}

	// 3. Animations
	nAnims, err := readU8()
	if err != nil {
		return nil, err
	}
	if nAnims > 0 {
		def.Animations = make([]SpriteAnimation, nAnims)
		for i := 0; i < int(nAnims); i++ {
			nSteps, err := readU8()
			if err != nil {
				return nil, err
			}
			moveFlag, err := readU8()
			if err != nil {
				return nil, err
			}
			animID, err := readU8()
			if err != nil {
				return nil, err
			}
			checkID, err := readU8()
			if err != nil {
				return nil, err
			}
			anim := SpriteAnimation{
				AnimID:  int8(animID),
				CheckID: int8(checkID),
				Moving:  moveFlag == 16,
				Steps:   make([]SpriteAnimStep, nSteps),
			}
			for j := 0; j < int(nSteps); j++ {
				fid, err := readU8()
				if err != nil {
					return nil, err
				}
				dur, err := readU8()
				if err != nil {
					return nil, err
				}
				step := SpriteAnimStep{FrameID: fid, Duration: int8(dur)}
				if anim.Moving {
					xs, err := readU8()
					if err != nil {
						return nil, err
					}
					ys, err := readU8()
					if err != nil {
						return nil, err
					}
					step.XSpeed = int8(xs)
					step.YSpeed = int8(ys)
				}
				anim.Steps[j] = step
			}
			def.Animations[i] = anim
		}
	}

	return def, nil
}
