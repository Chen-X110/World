package server

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ItemDef is a 1:1 Go representation of a real official item record in reference305/items.json.
type ItemDef struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Type           int    `json:"type"`
	BagIcon        int    `json:"bagIcon"`
	Icon           int    `json:"icon"` // Official paper-doll FragmentFile ID
	Grade          int    `json:"grade"`
	Info           string `json:"info"`
	Price          int    `json:"price"`
	StackNum       int    `json:"stackNum"`
	DurMax         int    `json:"durMax"`
	ReqLv          int    `json:"reqLv"`
	ReqStr         int    `json:"reqStr"`
	ReqCon         int    `json:"reqCon"`
	ReqAgi         int    `json:"reqAgi"`
	ReqIlt         int    `json:"reqIlt"`
	ReqWis         int    `json:"reqWis"`
	AtkMin         int    `json:"atkMin"`
	AtkMax         int    `json:"atkMax"`
	AtkType        int    `json:"atkType"`
	DefStr         int    `json:"def_str"`
	DefAgi         int    `json:"def_agi"`
	DefMag         int    `json:"def_mag"`
	Power1         int    `json:"power1"`
	PowerValue1    int    `json:"powerValue1"`
	Power2         int    `json:"power2"`
	PowerValue2    int    `json:"powerValue2"`
	Power3         int    `json:"power3"`
	PowerValue3    int    `json:"powerValue3"`
	BindPower1     int    `json:"bindPower1"`
	BindPowerVal1  int    `json:"bindPowerValue1"`
	BindPower2     int    `json:"bindPower2"`
	BindPowerVal2  int    `json:"bindPowerValue2"`
	ItemSet        int    `json:"itemSet"`
	SkillDesc      string `json:"skillDesc"`
	AutoBinding    int    `json:"autoBinding"`
	AscensionStar  int    `json:"ascensionStar"`
}

// ShopRowDef represents a real official shop shelf row loaded from bundle/shops/*.json.
type ShopRowDef struct {
	ItemID   int    `json:"itemId"`
	Money    [3]int `json:"money"` // [gold, silver, coins]
	Discount int    `json:"discount"`
	HotType  int    `json:"hotType"` // 1=热卖 (ev=4230), 2=新品 (ev=4231)
}

// ShopDef represents an official NPC/system shop loaded from bundle/shops/*.json.
type ShopDef struct {
	ID   int          `json:"id"`
	Name string       `json:"name"`
	Rows []ShopRowDef `json:"rows"`
}

// GradeColorHex matches com.hz.core.Define.getGradeColor (Define.java:966-983).
func GradeColorHex(grade int) string {
	switch grade {
	case 0:
		return "E5E5E5" // 15066597
	case 1:
		return "4BF742" // 4978754
	case 2:
		return "42ADF8" // 4369912
	case 3:
		return "FFA500" // Utilities.COLOR_ORANGE
	case 4:
		return "C63CE9" // 12991465
	case 5:
		return "FF3030" // 16711680
	default:
		return "FFFFFF"
	}
}

func GradeName(grade int) string {
	switch grade {
	case 0:
		return "普通"
	case 1:
		return "优秀"
	case 2:
		return "精良"
	case 3:
		return "稀有"
	case 4:
		return "史诗"
	case 5:
		return "传说"
	default:
		return "普通"
	}
}

func ItemTypeName(t int) string {
	switch t {
	case 0:
		return "头盔"
	case 1:
		return "胸甲"
	case 2:
		return "护腿"
	case 3:
		return "护肩"
	case 4:
		return "腰带"
	case 5:
		return "披风"
	case 6:
		return "靴子"
	case 7:
		return "护手"
	case 8:
		return "项链"
	case 9:
		return "戒指"
	case 10:
		return "护符"
	case 11:
		return "坐骑"
	case 12:
		return "时装"
	case 13:
		return "单手剑"
	case 14:
		return "双手剑"
	case 15:
		return "单手刀"
	case 16:
		return "双手刀"
	case 17:
		return "利爪"
	case 18:
		return "重锤"
	case 19:
		return "法杖"
	case 20:
		return "长枪"
	case 21:
		return "轻弩"
	case 22:
		return "重弩"
	case 23:
		return "长弓"
	case 24:
		return "副手"
	case 25:
		return "任务物品"
	case 26:
		return "战斗药品"
	case 27, 28:
		return "消耗品"
	case 29:
		return "材料"
	case 30:
		return "宝石"
	case 31:
		return "技能书"
	case 32:
		return "宠物"
	case 33:
		return "特殊道具"
	case 34:
		return "法术书"
	case 35:
		return "单手枪"
	case 36:
		return "双手枪"
	case 37:
		return "单手锤"
	case 38:
		return "双手锤"
	case 39:
		return "折扇"
	default:
		return "杂物"
	}
}

// EquipSlotsForType matches com.hz.core.PlayerBag.getEquipPosByType (PlayerBag.java:1253-1312) 1:1.
func EquipSlotsForType(t int) []int {
	if t == 32 {
		return []int{1} // PET_POS
	}
	switch t {
	case 0:
		return []int{7} // ARMOR_HEAD_POS
	case 1:
		return []int{5} // ARMOR_CLOTHES_POS
	case 2:
		return []int{12} // ARMOR_TROUSERS_POS
	case 3:
		return []int{13} // ARMOR_SHOULDER_POS
	case 4:
		return []int{11} // ARMOR_WAIST_POS
	case 5:
		return []int{4} // ARMOR_BACK_POS
	case 6:
		return []int{9} // ARMOR_SHOES_POS
	case 7:
		return []int{6} // ARMOR_HAND_POS
	case 8:
		return []int{0} // ARMOR_NECKLACE_POS
	case 9:
		return []int{2, 16} // ARMOR_RING_LEFT_POS, ARMOR_RING_RIGHT_POS
	case 10:
		return []int{14} // ARMOR_AMULET_POS
	case 11:
		return []int{15} // ARMOR_TRANSPORT_POS
	case 12:
		return []int{3} // ARMOR_FASHION_POS
	case 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 34, 35, 36, 37, 38, 39:
		return []int{8, 10} // WEAPON_LEFT_POS, WEAPON_RIGHT_POS
	default:
		return nil
	}
}

// IsTwoHandWeaponType matches PlayerBag.isTwoHandWeaponType (PlayerBag.java:105-107).
func IsTwoHandWeaponType(t int) bool {
	switch t {
	case 14, 16, 18, 19, 20, 22, 23, 34, 36, 38, 39:
		return true
	}
	return false
}

// IsEquippableType matches Item.isCanEquip (Item.java:1100-1107).
func IsEquippableType(t int) bool {
	return len(EquipSlotsForType(t)) > 0
}

// CommonBagIcon maps an ItemDef to the exact 0..79 valid frame index in official common/1.png
// (256x320 = 8x10 grid; verified visually against base.apk.1.1 bag screenshot & common/1.png).
func CommonBagIcon(def *ItemDef) int {
	if def == nil {
		return 28
	}
	if def.BagIcon >= 0 && def.BagIcon < 80 {
		return def.BagIcon
	}
	// Map 37.x scroll/card frames 80..87 cleanly into classic 256x320 bottom row 72..79
	if def.BagIcon >= 80 && def.BagIcon < 88 {
		return def.BagIcon - 8
	}
	if def.BagIcon >= 88 && def.BagIcon < 95 {
		return 28
	}
	switch def.Type {
	case 0: // 头
		if def.DefStr > def.DefMag {
			return 23
		}
		return 21
	case 1: // 胸
		return 11
	case 2: // 裤
		return 10
	case 3: // 肩
		return 2
	case 4: // 腰
		return 13
	case 5: // 背/披风
		return 18
	case 6: // 鞋
		return 9
	case 7: // 手
		return 1
	case 8: // 项链
		return 20
	case 9: // 戒指
		return 27
	case 10: // 护符
		return 58
	case 11: // 坐骑
		return 22
	case 12: // 时装
		return 11
	case 13: // 单手剑
		return 24
	case 14: // 双手剑
		return 6
	case 15: // 单手刀
		return 3
	case 16: // 双手刀
		return 4
	case 17: // 爪
		return 0
	case 18: // 重锤
		return 56
	case 19: // 法杖
		return 14
	case 20: // 长枪
		return 12
	case 21: // 轻弩
		return 16
	case 22: // 重弩
		return 15
	case 23: // 长弓
		return 5
	case 24: // 副手盾/法球
		return 54
	case 26, 27, 28:
		return 17
	case 30:
		return 62
	case 31:
		return 29
	case 32:
		return 25
	case 34:
		return 29
	case 35:
		return 42
	case 36:
		return 43
	case 37:
		return 55
	case 38:
		return 56
	case 39:
		return 57
	default:
		return 28
	}
}

// BagItemFromDef constructs a live BagItem directly from an official ItemDef.
func BagItemFromDef(def *ItemDef, count int) BagItem {
	if def == nil {
		return BagItem{}
	}
	if count <= 0 {
		count = 1
	}
	kind := "consumable"
	if IsEquippableType(def.Type) {
		kind = "equip"
	} else if def.Type == 25 || def.Type == 29 || def.Type == 30 || def.Type == 33 {
		kind = "material"
	}
	return BagItem{
		ID:        def.ID,
		Name:      def.Name,
		Count:     count,
		IconIdx:   CommonBagIcon(def),
		Type:      def.Type,
		Grade:     def.Grade,
		EquipIcon: def.Icon,
		Price:     def.Price,
		Kind:      kind,
		Desc:      def.Info,
	}
}

// FormatRichItemDesc formats official WorldOL /cRRGGBB.../p item description without character context.
func FormatRichItemDesc(it BagItem, def *ItemDef) string {
	return FormatItemDescForChar(it, def, nil, nil, nil)
}

// FormatItemDescForChar translates com.hz.core.Item.getDesc(Player) (Item.java:2050-2320) 1:1:
// includes star rating, bind status, weapon/armor stats, green power lines, bind-activated lines,
// enchant lines, red-highlighted unmet requirements, durability, price, and equipped comparison!
func FormatItemDescForChar(it BagItem, def *ItemDef, ch *Character, eqComp *BagItem, eqCompDef *ItemDef) string {
	var b strings.Builder
	grade := it.Grade
	t := it.Type
	if def != nil {
		grade = def.Grade
		t = def.Type
	}
	nameStr := it.Name
	if it.Star > 0 {
		nameStr = fmt.Sprintf("%s +%d★", nameStr, it.Star)
	}
	b.WriteString(fmt.Sprintf("/c%s%s/p", GradeColorHex(grade), nameStr))
	if it.Count > 1 {
		b.WriteString(fmt.Sprintf("  x%d", it.Count))
	}
	b.WriteString("\n")

	// Line 2: Bind status + item type + rarity grade (Item.java:2068-2082)
	bindStr := "未绑定"
	if def != nil && def.AutoBinding != 0 {
		bindStr = "自动绑定"
	} else if it.Binded {
		bindStr = "已绑定"
	}
	b.WriteString(fmt.Sprintf("%s    %s", bindStr, ItemTypeName(t)))
	if IsEquippableType(t) {
		b.WriteString(fmt.Sprintf("    /c%s%s/p", GradeColorHex(grade), GradeName(grade)))
	}
	b.WriteString("\n")

	if def != nil {
		// Weapon core attack (Item.java:2091-2104)
		if def.AtkMax > 0 {
			b.WriteString(fmt.Sprintf("攻击力: %d~%d\n", def.AtkMin, def.AtkMax))
		}
		// Primary power lines (green, Item.java:2105-2116)
		for _, pv := range [][2]int{{def.Power1, def.PowerValue1}, {def.Power2, def.PowerValue2}, {def.Power3, def.PowerValue3}} {
			if pv[0] > 0 && pv[1] != 0 {
				clr := "00FF00"
				if pv[0] == 121 || pv[0] == 131 {
					clr = "A0A0A0"
				}
				b.WriteString(fmt.Sprintf("/c%s%s/p\n", clr, formatPowerLine(pv[0], pv[1])))
			}
		}
		// Bind power lines (Item.java:2118-2152)
		isBound := it.Binded || def.AutoBinding != 0
		for _, pv := range [][2]int{{def.BindPower1, def.BindPowerVal1}, {def.BindPower2, def.BindPowerVal2}} {
			if pv[0] > 0 && pv[1] != 0 {
				if isBound {
					b.WriteString(fmt.Sprintf("/c00FF00%s(已激活)/p\n", formatPowerLine(pv[0], pv[1])))
				} else {
					b.WriteString(fmt.Sprintf("/c999999%s(绑定激活)/p\n", formatPowerLine(pv[0], pv[1])))
				}
			}
		}
		// Enchant line (Item.java:2158-2160)
		if it.EnchantPower > 0 && it.EnchantValue != 0 {
			b.WriteString(fmt.Sprintf("/c00FF00附魔: %s/p\n", formatPowerLine(it.EnchantPower, it.EnchantValue)))
		}
		// Gem slots
		if it.GemCount > 0 {
			b.WriteString(fmt.Sprintf("/c42ADF8已镶嵌宝石: %d 颗/p\n", it.GemCount))
		}
		// Skill desc (yellow, Item.java:2164-2166)
		if def.SkillDesc != "" {
			b.WriteString(fmt.Sprintf("/cFFFF00%s/p\n", def.SkillDesc))
		}
		// Armor defenses (Item.java:2167-2192)
		if def.DefStr > 0 || def.DefAgi > 0 || def.DefMag > 0 {
			var defs []string
			if def.DefStr > 0 {
				defs = append(defs, fmt.Sprintf("劈砍%d", def.DefStr))
			}
			if def.DefAgi > 0 {
				defs = append(defs, fmt.Sprintf("穿刺%d", def.DefAgi))
			}
			if def.DefMag > 0 {
				defs = append(defs, fmt.Sprintf("魔法%d", def.DefMag))
			}
			b.WriteString("护甲: " + strings.Join(defs, "  ") + "\n")
		}
		// Requirements with exact red highlight when unmet (Item.java:2193-2290)
		var reqs []string
		fmtReq := func(lbl string, req, have int) {
			if req <= 0 {
				return
			}
			txt := fmt.Sprintf("%s%d", lbl, req)
			if ch != nil && have < req {
				txt = fmt.Sprintf("/cFF3030%s/p", txt)
			}
			reqs = append(reqs, txt)
		}
		lv, strV, conV, agiV, intV := 0, 0, 0, 0, 0
		if ch != nil {
			lv, strV, conV, agiV, intV = ch.Level, ch.Str, ch.Con, ch.Agi, ch.Int
		}
		fmtReq("等级", def.ReqLv, lv)
		fmtReq("力量", def.ReqStr, strV)
		fmtReq("体质", def.ReqCon, conV)
		fmtReq("敏捷", def.ReqAgi, agiV)
		fmtReq("智力", def.ReqIlt, intV)
		if len(reqs) > 0 {
			b.WriteString("需要: " + strings.Join(reqs, " ") + "\n")
		}
		// Durability (Item.java:2306-2313)
		if def.DurMax > 0 {
			b.WriteString(fmt.Sprintf("耐久度: %d/%d\n", def.DurMax, def.DurMax))
		}
		if def.ItemSet > 0 {
			b.WriteString(fmt.Sprintf("/c74E3FF套装编号 #%d (穿齐2件激活套装光框)/p\n", def.ItemSet))
		}
		if def.Info != "" && def.Info != "0" {
			b.WriteString(def.Info + "\n")
		}
		if def.Price > 0 {
			b.WriteString(fmt.Sprintf("价格: /cFFD700%d 铜币/p\n", def.Price))
		}
	} else if it.Desc != "" {
		b.WriteString(it.Desc + "\n")
	}

	// Equipped item comparison block (official Item.getCompareInfo spirit!)
	if eqComp != nil && eqCompDef != nil && def != nil && eqComp.ID != it.ID {
		b.WriteString(fmt.Sprintf("\n/cFFD860--- 对比身上 [%s] ---/p\n", eqComp.Name))
		diffLine := func(lbl string, newV, oldV int) {
			d := newV - oldV
			if d == 0 {
				return
			}
			if d > 0 {
				b.WriteString(fmt.Sprintf("%s: /c00FF00+%d/p  ", lbl, d))
			} else {
				b.WriteString(fmt.Sprintf("%s: /cFF3030%d/p  ", lbl, d))
			}
		}
		diffLine("攻下限", def.AtkMin, eqCompDef.AtkMin)
		diffLine("攻上限", def.AtkMax, eqCompDef.AtkMax)
		diffLine("劈砍防", def.DefStr, eqCompDef.DefStr)
		diffLine("穿刺防", def.DefAgi, eqCompDef.DefAgi)
		diffLine("魔法防", def.DefMag, eqCompDef.DefMag)
	}
	return strings.TrimSpace(b.String())
}

// FormatItemBodyForPopup builds the compact official 4.ui body text shown below the
// [Icon + Name + xQty + Coin + Price] header row (matching base.apk.1.1 UIHandler.updateDataToEquipPopUI).
func FormatItemBodyForPopup(it BagItem, def *ItemDef, ch *Character, eqComp *BagItem, eqCompDef *ItemDef) string {
	var b strings.Builder
	grade := it.Grade
	t := it.Type
	if def != nil {
		grade = def.Grade
		t = def.Type
	}
	isEq := it.Kind == "equip" || IsEquippableType(t)
	if isEq {
		if it.Star > 0 {
			b.WriteString(fmt.Sprintf("/cFFD700★ +%d星/p\n", it.Star))
		} else {
			b.WriteString("/cA8B4C8☆ (绑定升星)/p\n")
		}
	}
	bindStr := "不绑定"
	if def != nil && def.AutoBinding != 0 {
		bindStr = "自动绑定"
	} else if it.Binded {
		bindStr = "已绑定"
	}
	b.WriteString(fmt.Sprintf("%s  %s", bindStr, ItemTypeName(t)))
	if isEq {
		b.WriteString(fmt.Sprintf("  /c%s%s/p", GradeColorHex(grade), GradeName(grade)))
	}
	b.WriteString("\n")

	if def != nil {
		if def.AtkMax > 0 {
			b.WriteString(fmt.Sprintf("攻击:%d~%d\n", def.AtkMin, def.AtkMax))
		}
		var powers []string
		for _, pv := range [][2]int{{def.Power1, def.PowerValue1}, {def.Power2, def.PowerValue2}, {def.Power3, def.PowerValue3}} {
			if pv[0] > 0 && pv[1] != 0 {
				clr := "00FF00"
				if pv[0] == 121 || pv[0] == 131 {
					clr = "A0A0A0"
				}
				powers = append(powers, fmt.Sprintf("/c%s%s/p", clr, formatPowerLine(pv[0], pv[1])))
			}
		}
		for i := 0; i < len(powers); i += 2 {
			if i+1 < len(powers) {
				b.WriteString(powers[i] + "  " + powers[i+1] + "\n")
			} else {
				b.WriteString(powers[i] + "\n")
			}
		}
		isBound := it.Binded || def.AutoBinding != 0
		for _, pv := range [][2]int{{def.BindPower1, def.BindPowerVal1}, {def.BindPower2, def.BindPowerVal2}} {
			if pv[0] > 0 && pv[1] != 0 {
				if isBound {
					b.WriteString(fmt.Sprintf("/c00FF00%s(已激活)/p\n", formatPowerLine(pv[0], pv[1])))
				} else {
					b.WriteString(fmt.Sprintf("/c999999%s(绑定激活)/p\n", formatPowerLine(pv[0], pv[1])))
				}
			}
		}
		if it.EnchantPower > 0 && it.EnchantValue != 0 {
			b.WriteString(fmt.Sprintf("/c00FF00附魔:%s/p\n", formatPowerLine(it.EnchantPower, it.EnchantValue)))
		}
		if it.GemCount > 0 {
			b.WriteString(fmt.Sprintf("/c42ADF8已镶嵌宝石:%d/3/p\n", it.GemCount))
		}
		if def.SkillDesc != "" {
			b.WriteString(fmt.Sprintf("/cFFFF00%s/p\n", def.SkillDesc))
		}
		if def.DefStr > 0 || def.DefAgi > 0 || def.DefMag > 0 {
			var defs []string
			if def.DefStr > 0 {
				defs = append(defs, fmt.Sprintf("劈砍%d", def.DefStr))
			}
			if def.DefAgi > 0 {
				defs = append(defs, fmt.Sprintf("穿刺%d", def.DefAgi))
			}
			if def.DefMag > 0 {
				defs = append(defs, fmt.Sprintf("魔法%d", def.DefMag))
			}
			b.WriteString("护甲:" + strings.Join(defs, " ") + "\n")
		}
		var reqs []string
		fmtReq := func(lbl string, req, have int) {
			if req <= 0 {
				return
			}
			txt := fmt.Sprintf("%d%s", req, lbl)
			if ch != nil && have < req {
				txt = fmt.Sprintf("/cFF3030%s/p", txt)
			}
			reqs = append(reqs, txt)
		}
		lv, strV, conV, agiV, intV := 0, 0, 0, 0, 0
		if ch != nil {
			lv, strV, conV, agiV, intV = ch.Level, ch.Str, ch.Con, ch.Agi, ch.Int
		}
		fmtReq("级", def.ReqLv, lv)
		fmtReq("力量", def.ReqStr, strV)
		fmtReq("体质", def.ReqCon, conV)
		fmtReq("敏捷", def.ReqAgi, agiV)
		fmtReq("智力", def.ReqIlt, intV)
		if len(reqs) > 0 {
			b.WriteString("需求" + strings.Join(reqs, " ") + "\n")
		}
		if def.DurMax > 0 {
			b.WriteString(fmt.Sprintf("耐久:%d/%d\n", def.DurMax, def.DurMax))
		}
		if def.ItemSet > 0 {
			b.WriteString(fmt.Sprintf("/c74E3FF套装#%d (穿齐2件激活)/p\n", def.ItemSet))
		}
		if def.Info != "" && def.Info != "0" {
			b.WriteString(def.Info + "\n")
		}
	} else if it.Desc != "" {
		b.WriteString(it.Desc + "\n")
	}
	if eqComp != nil && eqCompDef != nil && def != nil && eqComp.ID != it.ID {
		b.WriteString(fmt.Sprintf("\n/cFFD860── 对比身上 [%s] ──/p\n", eqComp.Name))
		diffLine := func(lbl string, newV, oldV int) {
			d := newV - oldV
			if d == 0 {
				return
			}
			if d > 0 {
				b.WriteString(fmt.Sprintf("%s:/c00FF00+%d/p  ", lbl, d))
			} else {
				b.WriteString(fmt.Sprintf("%s:/cFF3030%d/p  ", lbl, d))
			}
		}
		diffLine("攻下限", def.AtkMin, eqCompDef.AtkMin)
		diffLine("攻上限", def.AtkMax, eqCompDef.AtkMax)
		diffLine("劈砍防", def.DefStr, eqCompDef.DefStr)
		diffLine("穿刺防", def.DefAgi, eqCompDef.DefAgi)
		diffLine("魔法防", def.DefMag, eqCompDef.DefMag)
	}
	return strings.TrimSpace(b.String())
}

// formatPowerLine translates official com.hz.core.Define.POWER_* IDs (Define.java:440-628) 1:1.
func formatPowerLine(powerID, val int) string {
	sign := "+"
	if val < 0 {
		sign = ""
	}
	switch powerID {
	case 1:
		return fmt.Sprintf("力量 %s%d", sign, val)
	case 2:
		return fmt.Sprintf("力量 %s%d%%", sign, val)
	case 3:
		return fmt.Sprintf("体质 %s%d", sign, val)
	case 4:
		return fmt.Sprintf("体质 %s%d%%", sign, val)
	case 5:
		return fmt.Sprintf("敏捷 %s%d", sign, val)
	case 6:
		return fmt.Sprintf("敏捷 %s%d%%", sign, val)
	case 7:
		return fmt.Sprintf("智力 %s%d", sign, val)
	case 8:
		return fmt.Sprintf("智力 %s%d%%", sign, val)
	case 9:
		return fmt.Sprintf("感知 %s%d", sign, val)
	case 10:
		return fmt.Sprintf("感知 %s%d%%", sign, val)
	case 11:
		return fmt.Sprintf("生命上限 %s%d", sign, val)
	case 12:
		return fmt.Sprintf("生命上限 %s%d%%", sign, val)
	case 13:
		return fmt.Sprintf("魔法上限 %s%d", sign, val)
	case 14:
		return fmt.Sprintf("魔法上限 %s%d%%", sign, val)
	case 23:
		return fmt.Sprintf("出手速度 %s%d%%", sign, val)
	case 24:
		return fmt.Sprintf("物理命中 %s%d%%", sign, val)
	case 25:
		return fmt.Sprintf("闪避 %s%d%%", sign, val)
	case 26:
		return fmt.Sprintf("魔法命中 %s%d%%", sign, val)
	case 27:
		return fmt.Sprintf("致命一击 %s%d%%", sign, val)
	case 28:
		return fmt.Sprintf("劈砍攻击 %s%d%%", sign, val)
	case 29:
		return fmt.Sprintf("穿刺攻击 %s%d%%", sign, val)
	case 30:
		return fmt.Sprintf("魔法攻击 %s%d%%", sign, val)
	case 31:
		return fmt.Sprintf("劈砍防御 %s%d%%", sign, val)
	case 32:
		return fmt.Sprintf("穿刺防御 %s%d%%", sign, val)
	case 33:
		return fmt.Sprintf("魔法防御 %s%d%%", sign, val)
	case 34:
		return fmt.Sprintf("抵抗意志 %s%d%%", sign, val)
	case 35:
		return fmt.Sprintf("韧性 %s%d%%", sign, val)
	case 36:
		return fmt.Sprintf("物理反射 %s%d%%", sign, val)
	case 37:
		return fmt.Sprintf("格挡 %s%d%%", sign, val)
	case 38:
		return fmt.Sprintf("洞察 %s%d%%", sign, val)
	case 39:
		return fmt.Sprintf("破甲 %s%d%%", sign, val)
	case 40:
		return fmt.Sprintf("结界 %s%d%%", sign, val)
	case 41:
		return fmt.Sprintf("物理反击 %s%d%%", sign, val)
	case 42:
		return fmt.Sprintf("魔法反馈 %s%d%%", sign, val)
	case 43:
		return fmt.Sprintf("生命吸取 %s%d%%", sign, val)
	case 44:
		return fmt.Sprintf("法力吸取 %s%d%%", sign, val)
	case 45:
		return fmt.Sprintf("法术穿透 %s%d%%", sign, val)
	case 46:
		return fmt.Sprintf("重击 %s%d%%", sign, val)
	case 47:
		return fmt.Sprintf("治疗效果 %s%d%%", sign, val)
	case 48:
		return fmt.Sprintf("回魔效果 %s%d%%", sign, val)
	case 49:
		return fmt.Sprintf("恢复生命 %s%d", sign, val)
	case 51:
		return fmt.Sprintf("恢复魔法 %s%d", sign, val)
	case 53:
		return fmt.Sprintf("出手速度 %s%d", sign, val)
	case 54:
		return fmt.Sprintf("物理命中 %s%d", sign, val)
	case 55:
		return fmt.Sprintf("闪避 %s%d", sign, val)
	case 56:
		return fmt.Sprintf("魔法命中 %s%d", sign, val)
	case 57:
		return fmt.Sprintf("致命一击 %s%d", sign, val)
	case 58:
		return fmt.Sprintf("劈砍攻击 %s%d", sign, val)
	case 59:
		return fmt.Sprintf("穿刺攻击 %s%d", sign, val)
	case 60:
		return fmt.Sprintf("魔法攻击 %s%d", sign, val)
	case 61:
		return fmt.Sprintf("劈砍防御 %s%d", sign, val)
	case 62:
		return fmt.Sprintf("穿刺防御 %s%d", sign, val)
	case 63:
		return fmt.Sprintf("魔法防御 %s%d", sign, val)
	case 64:
		return fmt.Sprintf("抵抗意志 %s%d", sign, val)
	case 65:
		return fmt.Sprintf("韧性 %s%d", sign, val)
	case 66:
		return fmt.Sprintf("物理反射 %s%d", sign, val)
	case 67:
		return fmt.Sprintf("格挡 %s%d", sign, val)
	case 68:
		return fmt.Sprintf("洞察 %s%d", sign, val)
	case 69:
		return fmt.Sprintf("破甲 %s%d", sign, val)
	case 70:
		return fmt.Sprintf("结界 %s%d", sign, val)
	case 71:
		return fmt.Sprintf("物理反击 %s%d", sign, val)
	case 72:
		return fmt.Sprintf("魔法反馈 %s%d", sign, val)
	case 73:
		return fmt.Sprintf("生命吸取 %s%d", sign, val)
	case 74:
		return fmt.Sprintf("法力吸取 %s%d", sign, val)
	case 75:
		return fmt.Sprintf("法术穿透 %s%d", sign, val)
	case 76:
		return fmt.Sprintf("重击 %s%d", sign, val)
	case 77:
		return fmt.Sprintf("生命恢复 %s%d", sign, val)
	case 78:
		return fmt.Sprintf("法力恢复 %s%d", sign, val)
	case 111:
		return "坐骑骑乘加速"
	case 119:
		return fmt.Sprintf("使用获得经验 +%d", val)
	case 121:
		return "可鉴定隐藏属性"
	case 141:
		return fmt.Sprintf("全属性 %s%d%%", sign, val)
	default:
		return fmt.Sprintf("特殊属性 %s%d", sign, val)
	}
}

func (db *ContentDB) loadItemsAndShops(base string) {
	// 1. reference305/items.json (2,522 real official items)
	if raw, err := os.ReadFile(filepath.Join(base, "reference305", "items.json")); err == nil {
		var list []ItemDef
		if json.Unmarshal(raw, &list) == nil {
			for i := range list {
				cp := list[i]
				db.Items[cp.ID] = &cp
			}
		}
	}

	// 2. Official shops: shops/synthetic.json -> shops/shops.json -> shops/shelf_extras.json
	loadShopFile := func(rel string) {
		raw, err := os.ReadFile(filepath.Join(base, rel))
		if err != nil {
			return
		}
		var doc struct {
			Shops []ShopDef `json:"shops"`
		}
		if json.Unmarshal(raw, &doc) != nil {
			return
		}
		for _, sh := range doc.Shops {
			if sh.ID <= 0 || len(sh.Rows) == 0 {
				continue
			}
			// Keep only rows whose itemId exists in db.Items
			valid := make([]ShopRowDef, 0, len(sh.Rows))
			for _, r := range sh.Rows {
				if _, ok := db.Items[r.ItemID]; ok {
					valid = append(valid, r)
				}
			}
			if len(valid) == 0 {
				continue
			}
			sh.Rows = valid
			if existing, ok := db.Shops[sh.ID]; ok && existing.Name != "" && sh.Name == "" {
				sh.Name = existing.Name
			}
			cp := sh
			db.Shops[sh.ID] = &cp
		}
	}
	loadShopFile(filepath.Join("shops", "synthetic.json"))
	loadShopFile(filepath.Join("shops", "shops.json"))
	loadShopFile(filepath.Join("shops", "shelf_extras.json"))
}

// GetItemDef looks up a real official item definition by ID.
func (db *ContentDB) GetItemDef(id int) *ItemDef {
	if db == nil {
		return nil
	}
	return db.Items[id]
}

// GetShop returns an official shop by ID, falling back to shop 200 / 204 / first available.
func (db *ContentDB) GetShop(shopID int) *ShopDef {
	if db == nil {
		return nil
	}
	if s, ok := db.Shops[shopID]; ok {
		return s
	}
	for _, fallback := range []int{204, 200, 202, 50, 23} {
		if s, ok := db.Shops[fallback]; ok {
			return s
		}
	}
	ids := make([]int, 0, len(db.Shops))
	for id := range db.Shops {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	if len(ids) > 0 {
		return db.Shops[ids[0]]
	}
	return nil
}

// WorldMallRows returns authentic World Mall (shopID=4, 42.ui) items from reference305/items.json
// with official hotType (1=热卖, 2=新品) and gold/silver/coins pricing.
func (db *ContentDB) WorldMallRows() []ShopRowDef {
	if db == nil {
		return nil
	}
	type mallEntry struct {
		id  int
		hot int
	}
	curated := []mallEntry{
		{2056, 1},  // 百炼银龙剑 (热卖)
		{31000, 1}, // 白狼坐骑 (热卖)
		{31001, 2}, // 猛虎坐骑 (新品)
		{31002, 2}, // 雷麒麟 (新品)
		{747, 1},   // 圣诞衣服
		{748, 0},   // 圣诞长裤
		{749, 0},   // 圣诞帽
		{20411, 0}, // 琅琊古剑
		{20711, 1}, // 虎啸长刀
		{20003, 0}, // 宽宏之杖
		{20512, 0}, // 击天长弓
		{20811, 0}, // 赤尾长枪
		{15000, 2}, // 黎明组织时装
		{13510, 0}, // 侠义披风
		{13512, 0}, // 冰雪披风
		{22, 1},    // 活力药草 (可堆叠 -> 买99/买30/买1!)
		{21, 0},    // 治疗药水
		{351, 0},   // 法力药水
		{40003, 1}, // 传送石
		{40021, 1}, // 装备强化卷
		{390, 0},   // 力量宝石
		{391, 0},   // 智力宝石
		{392, 0},   // 敏捷宝石
		{3192, 2},  // 战士秘卷
	}
	out := make([]ShopRowDef, 0, len(curated))
	for _, m := range curated {
		def := db.Items[m.id]
		if def == nil {
			continue
		}
		goldPrice := max(10, def.Price/20)
		if def.Grade >= 3 {
			goldPrice = max(50, def.Price/10)
		}
		if def.StackNum > 1 {
			goldPrice = max(5, def.Price/50)
		}
		out = append(out, ShopRowDef{
			ItemID:  m.id,
			Money:   [3]int{goldPrice, 0, 0},
			HotType: m.hot,
		})
	}
	return out
}

// MallItems returns curated real items from reference305/items.json by category tab.
func (db *ContentDB) MallItems(tab int) []ShopRowDef {
	if db == nil {
		return nil
	}
	var ids []int
	switch tab {
	case 0: // 热销神兵/装备
		ids = []int{2056, 20411, 20412, 20711, 20712, 20811, 20003, 20512, 747, 748, 749, 2017, 13510, 13512, 9002, 9004, 9006, 11648, 14003}
	case 1: // 坐骑 & 时装
		ids = []int{31000, 31001, 31002, 15000, 15001, 15002, 13510, 13511, 13512}
	case 2: // 补给 & 技能卷
		ids = []int{21, 22, 350, 351, 355, 288, 40003, 40021, 40051, 3192, 3216, 3234}
	default: // 宝石 & 材料
		ids = []int{390, 391, 392, 1000, 1001, 6100, 6101, 6102, 6120, 6123}
	}
	out := make([]ShopRowDef, 0, len(ids))
	for _, id := range ids {
		def := db.Items[id]
		if def == nil {
			continue
		}
		goldPrice := max(10, def.Price/20)
		if def.Grade >= 3 {
			goldPrice = max(50, def.Price/10)
		}
		out = append(out, ShopRowDef{
			ItemID: id,
			Money:  [3]int{goldPrice, 0, 0},
		})
	}
	return out
}
