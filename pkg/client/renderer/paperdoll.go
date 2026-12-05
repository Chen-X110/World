package renderer

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"worldol-native/pkg/assets"
)

// PaperDollSpec defines a character's exact official WorldOL paper-doll appearance,
// translated 1:1 from com.hz.sprite.GameSprite (createSpriteByIcon + doChangeSpriteIcon).
//
// Each *Icon field holds the real FragmentFile ID from reference305/items.json (e.g.
// 6137 = 圣诞衣服, 7089 = 圣诞长裤, 10077 = 圣诞帽, 4027 = 萍踪护肩, 5001 = 侠义披风,
// 8030 = 百炼银龙剑, 14017 = 白狼坐骑). Zero means default/unequipped.
type PaperDollSpec struct {
	Sex             int // 0 = Male (SPR 100), 1 = Female (SPR 300)
	Battle          bool
	HairIcon        int // 1..999   (0 = keep default from base SPR)
	FaceIcon        int // 1001..1999
	HandIcon        int // 2001..2999
	FeetIcon        int // 3001..3999
	ShoulderIcon    int // 4001..4999 (item.type == 3, slot 13)
	BackIcon        int // 5001..5999 (item.type == 5, slot 4)
	ClothesIcon     int // 6001..6999 (item.type == 1/12, slot 5/3)
	TrousersIcon    int // 7001..7999 (item.type == 2, slot 12)
	HelmetIcon      int // 10001..10999 (item.type == 0, slot 7)
	WeaponLeftIcon  int // 8001..9999 or 30001..31999 (slot 8)
	WeaponLeftType  int // item.type (13..24, 34..39)
	WeaponRightIcon int // 8001..9999 or 30001..31999 (slot 10)
	WeaponRightType int // item.type (13..24, 34..39)
	MountIcon       int // 14001..14999 (item.type == 11, slot 15)
}

// Key returns a deterministic cache key for this paper-doll configuration.
func (s PaperDollSpec) Key() string {
	b := 0
	if s.Battle {
		b = 1
	}
	return fmt.Sprintf("pd_%d_%d_%d_%d_%d_%d_%d_%d_%d_%d_%d_%d_%d_%d_%d_%d",
		s.Sex, b, s.HairIcon, s.FaceIcon, s.HandIcon, s.FeetIcon,
		s.ShoulderIcon, s.BackIcon, s.ClothesIcon, s.TrousersIcon, s.HelmetIcon,
		s.WeaponLeftIcon, s.WeaponLeftType, s.WeaponRightIcon, s.WeaponRightType, s.MountIcon)
}

// weaponStyleFromIcon reverses GameSprite.getWeaponIcon:
//   8001..9999  -> style = ((icon - 8001) >> 2) + 1
//   30001..31999 -> style = ((icon - 30001) >> 2) + 501
func weaponStyleFromIcon(icon int) int {
	if icon >= 30001 && icon < 32000 {
		return ((icon - 30001) >> 2) + 501
	}
	if icon >= 8001 && icon < 10000 {
		return ((icon - 8001) >> 2) + 1
	}
	return 0
}

// mountStyleAndColor reverses GameSprite mount fragment ID:
//   14001..14999 -> style = ((icon - 14001) >> 2) + 1, color = (icon - 14001) & 3
func mountStyleAndColor(icon int) (style int, color int) {
	if icon >= 14001 && icon < 15000 {
		off := icon - 14001
		return (off >> 2) + 1, off & 3
	}
	return 0, 0
}

// backStyleAndColor reverses GameSprite back/cloak fragment ID:
//   5001..5999 -> style = ((icon - 5001) >> 2) + 1, color = (icon - 5001) & 3
func backStyleAndColor(icon int) (style int, color int) {
	if icon >= 5001 && icon < 6000 {
		off := icon - 5001
		return (off >> 2) + 1, off & 3
	}
	return 0, 0
}

// adjustSexFragment adapts a gendered fragment ID (buckets 0, 1, 2, 3, 4, 6, 7)
// to match the character's sex (bit 2: 0 for male, 4 for female).
// Formula from GameSprite.doChangeSpriteIcon:
//   (((style << 3) + BASE) - 7) + (sex << 2) + color
func adjustSexFragment(icon, base, sex int) int {
	if icon < base+1 || icon >= base+1000 {
		return icon
	}
	off := icon - (base + 1)
	style := off >> 3
	color := off & 3
	return (base + 1) + (style << 3) + ((sex & 1) << 2) + color
}

// spriteIDByWeapon matches GameSprite.getSpriteNameIDByWeapon (GameSprite.java:261-336).
func spriteIDByWeapon(baseSPR, wLeftStyle, wRightStyle int, wLeftType, wRightType int, dualWield bool) int {
	wType := 0
	if wLeftType > 0 && wLeftType != 24 {
		wType = wLeftType
	} else if wLeftStyle > 0 {
		wType = weaponTypeFromStyle(wLeftStyle)
	}
	if wRightType > 0 && wRightType != 24 {
		wType = wRightType
	} else if wRightStyle > 0 {
		if rt := weaponTypeFromStyle(wRightStyle); rt > 0 {
			wType = rt
		}
	}
	if wType == 0 || wType == 17 || wType == 24 {
		return baseSPR
	}
	switch wType {
	case 13:
		if dualWield {
			return baseSPR + 63
		}
		return baseSPR + 13
	case 15:
		if dualWield {
			return baseSPR + 65
		}
		return baseSPR + 15
	case 21:
		if dualWield {
			return baseSPR + 71
		}
		return baseSPR + 21
	case 35:
		if dualWield {
			return baseSPR + 72
		}
		return baseSPR + 24
	case 36:
		return baseSPR + 73
	case 37:
		if dualWield {
			return baseSPR + 74
		}
		return baseSPR + 44
	case 38:
		return baseSPR + 36
	case 39:
		return baseSPR + 37
	default:
		return baseSPR + wType
	}
}

func weaponTypeFromStyle(style int) int {
	if style > 500 {
		style -= 500
	}
	if style <= 0 {
		return 0
	}
	t := ((style - 1) >> 4) + 13
	switch t {
	case 24:
		return 0
	case 25:
		return 34
	case 26:
		return 35
	case 27:
		return 36
	case 28:
		return 37
	case 29:
		return 38
	case 30:
		return 39
	default:
		return t
	}
}

// horseSpriteIDByWeapon matches GameSprite.getHorseSpriteNameIDByWeapon (GameSprite.java:163-259).
func horseSpriteIDByWeapon(sex, mountStyle, wLeftStyle, wRightStyle, wLeftType, wRightType int, dualWield bool) int {
	wType := 0
	if wLeftType > 0 && wLeftType != 24 {
		wType = wLeftType
	} else if wLeftStyle > 0 {
		wType = weaponTypeFromStyle(wLeftStyle)
	}
	if wRightType > 0 && wRightType != 24 {
		wType = wRightType
	} else if wRightStyle > 0 {
		if rt := weaponTypeFromStyle(wRightStyle); rt > 0 {
			wType = rt
		}
	}

	if wType == 0 {
		if sex == 0 {
			return 700 + mountStyle
		}
		return 900 + mountStyle
	}
	base := ((mountStyle - 1) * 100) + 2000
	if base >= 4000 {
		base += 26000
	}
	if sex == 1 {
		base += 50
	}
	switch wType {
	case 13:
		if dualWield {
			return base + 33
		}
		return base + 13
	case 15:
		if dualWield {
			return base + 35
		}
		return base + 15
	case 17:
		return base + 15
	case 21:
		if dualWield {
			return base + 41
		}
		return base + 21
	case 24:
		return base + 24
	case 35:
		return base + 42
	case 36:
		return base + 43
	case 37:
		if dualWield {
			return base + 44
		}
		return base + 15
	case 38:
		return base + 36
	case 39:
		return base + 37
	default:
		return base + wType
	}
}

// NewPaperDollSprite builds a live 60 FPS SpritePlayer with exact official equipment layers,
// weapon stance SPR, mount SPR, and cloak sub-sprite (1:1 with GameSprite.createSpriteByIcon).
func NewPaperDollSprite(res *assets.Resolver, spec PaperDollSpec) (*SpritePlayer, error) {
	if res == nil {
		return nil, fmt.Errorf("nil resolver")
	}
	sex := spec.Sex & 1
	defaultBase := 100
	if sex == 1 {
		if spec.Battle {
			defaultBase = 400
		} else {
			defaultBase = 300
		}
	} else if spec.Battle {
		defaultBase = 200
	}

	wLeftStyle := weaponStyleFromIcon(spec.WeaponLeftIcon)
	wRightStyle := weaponStyleFromIcon(spec.WeaponRightIcon)
	dualWield := spec.WeaponLeftIcon > 0 && spec.WeaponRightIcon > 0
	mountStyle, mountColor := mountStyleAndColor(spec.MountIcon)
	backStyle, _ := backStyleAndColor(spec.BackIcon)

	// 1. Choose base SPR ID (mount + weapon stance, falling back gracefully to mount-only or weapon-only or default).
	candidates := make([]int, 0, 4)
	if mountStyle > 0 && !spec.Battle {
		candidates = append(candidates, horseSpriteIDByWeapon(sex, mountStyle, wLeftStyle, wRightStyle, spec.WeaponLeftType, spec.WeaponRightType, dualWield))
		if sex == 0 {
			candidates = append(candidates, 700+mountStyle, 701)
		} else {
			candidates = append(candidates, 900+mountStyle, 901)
		}
	}
	if wLeftStyle > 0 || wRightStyle > 0 || spec.WeaponLeftType > 0 || spec.WeaponRightType > 0 {
		candidates = append(candidates, spriteIDByWeapon(defaultBase, wLeftStyle, wRightStyle, spec.WeaponLeftType, spec.WeaponRightType, dualWield))
	}
	candidates = append(candidates, defaultBase)

	var def *assets.SpriteDef
	chosenID := defaultBase
	for _, cid := range candidates {
		if d, err := res.LoadSPR(cid); err == nil && d != nil && len(d.Frames) > 0 {
			def = d
			chosenID = cid
			break
		}
	}
	if def == nil {
		return nil, fmt.Errorf("failed to load paper-doll SPR (tried %v)", candidates)
	}

	// Check if mount SPR has its own embedded slot-5 back fragment (GameSprite.java:779-780).
	hasEmbeddedBack := false
	if mountStyle > 0 {
		for _, ref := range def.Fragments {
			if int(ref.FileNameID)/1000 == 5 {
				hasEmbeddedBack = true
				break
			}
		}
	}

	// 2. Replace body/equipment FragmentFiles exactly like GameSprite.doChangeSpriteIcon.
	frags := buildPaperDollFragments(res, def, spec, sex, mountStyle, mountColor, dualWield)

	sp := &SpritePlayer{
		ID:    chosenID,
		Def:   def,
		frags: frags,
	}

	// 3. Attach separate cloakSprite (SPR 1100 + backStyle) if wearing a back item (GameSprite.java:796-800).
	if backStyle > 0 && backStyle != 31 && !hasEmbeddedBack {
		cloakID := 1100 + backStyle
		if cdef, err := res.LoadSPR(cloakID); err == nil && cdef != nil && len(cdef.Frames) > 0 {
			cfrags := buildPaperDollFragments(res, cdef, spec, sex, mountStyle, mountColor, dualWield)
			sp.Cloak = &SpritePlayer{
				ID:    cloakID,
				Def:   cdef,
				frags: cfrags,
			}
		}
	}
	return sp, nil
}

// NewHeadPortraitSprite builds the official SPR 1213 (male) / 1214 (female) HUD head portrait
// matching GameSprite.createHeadSpriteByIcon (hair, face, helmet synced with paper-doll).
func NewHeadPortraitSprite(res *assets.Resolver, spec PaperDollSpec) (*SpritePlayer, error) {
	if res == nil {
		return nil, fmt.Errorf("nil resolver")
	}
	sex := spec.Sex & 1
	headID := 1213
	if sex == 1 {
		headID = 1214
	}
	def, err := res.LoadSPR(headID)
	if err != nil || def == nil {
		return nil, fmt.Errorf("head spr %d not found: %w", headID, err)
	}
	frags := buildPaperDollFragments(res, def, spec, sex, 0, 0, false)
	return &SpritePlayer{
		ID:    headID,
		Def:   def,
		frags: frags,
	}, nil
}

func buildPaperDollFragments(res *assets.Resolver, def *assets.SpriteDef, spec PaperDollSpec, sex, mountStyle, mountColor int, dualWield bool) map[int8]*loadedFrag {
	frags := make(map[int8]*loadedFrag, len(def.Fragments))
	weaponSlotSeen := 0

	for _, ref := range def.Fragments {
		origID := int(ref.FileNameID)
		bucket := origID / 1000
		targetID := origID

		switch bucket {
		case 0: // Hair
			if spec.HairIcon > 0 {
				targetID = adjustSexFragment(spec.HairIcon, 0, sex)
			}
		case 1: // Face
			if spec.FaceIcon > 0 {
				targetID = adjustSexFragment(spec.FaceIcon, 1000, sex)
			}
		case 2: // Hands
			if spec.HandIcon > 0 {
				targetID = adjustSexFragment(spec.HandIcon, 2000, sex)
			}
		case 3: // Feet
			if spec.FeetIcon > 0 {
				targetID = adjustSexFragment(spec.FeetIcon, 3000, sex)
			}
		case 4: // Shoulder (slot 13)
			if spec.ShoulderIcon > 0 {
				targetID = adjustSexFragment(spec.ShoulderIcon, 4000, sex)
			} else {
				targetID = -1 // unequipped -> hide shoulder
			}
		case 5: // Back / Cloak (slot 4)
			if spec.BackIcon > 0 {
				targetID = spec.BackIcon
			} else {
				targetID = -1
			}
		case 6: // Clothes / Fashion (slot 5 / 3)
			if spec.ClothesIcon > 0 {
				targetID = adjustSexFragment(spec.ClothesIcon, 6000, sex)
			}
		case 7: // Trousers (slot 12)
			if spec.TrousersIcon > 0 {
				targetID = adjustSexFragment(spec.TrousersIcon, 7000, sex)
			}
		case 8, 9, 30, 31: // Weapon (slot 8 left / slot 10 right)
			if dualWield {
				if weaponSlotSeen == 0 {
					targetID = spec.WeaponLeftIcon
				} else {
					targetID = spec.WeaponRightIcon
				}
				weaponSlotSeen++
			} else if spec.WeaponRightIcon > 0 {
				targetID = spec.WeaponRightIcon
			} else if spec.WeaponLeftIcon > 0 {
				targetID = spec.WeaponLeftIcon
			} else {
				targetID = -1
			}
		case 10: // Helmet (slot 7)
			if spec.HelmetIcon > 0 {
				targetID = spec.HelmetIcon
			} else {
				targetID = -1 // unequipped -> show hair only
			}
		case 14: // Mount (slot 15)
			if mountStyle > 0 {
				// Official formula (GameSprite.java:1732): keep mount SPR's base fragment shape, apply color offset.
				// If origID is generic mount placeholder, fall back to direct spec.MountIcon.
				colorSwapped := (origID - ((origID - 1) & 3)) + mountColor
				targetID = colorSwapped
			} else {
				targetID = -1
			}
		case 15: // Weapon glow aura (hidden unless gem-enhanced >= 7)
			targetID = -1
		}

		if targetID <= 0 {
			continue
		}

		// Load target fragment; if custom targetID isn't in ani/ packs, fall back safely to original default for body parts.
		goImg, frs, err := loadAniFragWithFallback(res, targetID, origID, bucket)
		if err != nil || goImg == nil {
			continue
		}
		byID := make(map[int8]int, len(frs))
		for idx, fr := range frs {
			byID[int8(fr.Index)] = idx
		}
		frags[ref.LocalID] = &loadedFrag{
			localID: ref.LocalID,
			bucket:  bucket,
			img:     ebiten.NewImageFromImage(goImg),
			frames:  frs,
			byID:    byID,
		}
	}
	return frags
}

func loadAniFragWithFallback(res *assets.Resolver, targetID, origID, bucket int) (image.Image, []assets.FrameRect, error) {
	if targetID > 0 && targetID <= 32767 {
		if img, frs, err := res.LoadAniFragment(int16(targetID)); err == nil && img != nil {
			return img, frs, nil
		}
		// Try base un-tinted fragment (color 0) if specific .pl palette is absent
		baseID := targetID - ((targetID - 1) & 3)
		if baseID != targetID && baseID > 0 && baseID <= 32767 {
			if img, frs, err := res.LoadAniFragment(int16(baseID)); err == nil && img != nil {
				return img, frs, nil
			}
		}
		// For gendered armor (bucket 4/6/7), try opposite sex slot if item only has unisex art
		if bucket == 4 || bucket == 6 || bucket == 7 {
			alt := targetID ^ 4
			if alt > 0 && alt <= 32767 {
				if img, frs, err := res.LoadAniFragment(int16(alt)); err == nil && img != nil {
					return img, frs, nil
				}
			}
		}
	}
	// Body base parts (hair/face/hand/feet/clothes/trousers/mount) keep origID so character never turns invisible
	if bucket <= 3 || bucket == 6 || bucket == 7 || bucket == 14 || bucket == 16 {
		if origID > 0 && origID <= 32767 {
			return res.LoadAniFragment(int16(origID))
		}
	}
	return nil, nil, fmt.Errorf("ani frag %d missing", targetID)
}
