package assets

import (
	"encoding/binary"
	"fmt"
)

// WidgetType matches com.hz.ui.XmlParse.fromGWidget switch codes.
type WidgetType uint8

const (
	WidgetGIcon       WidgetType = 1
	WidgetGGameIcon   WidgetType = 2
	WidgetGImageNum   WidgetType = 3
	WidgetGLabel      WidgetType = 4
	WidgetGPixelLabel WidgetType = 5
	WidgetGScrollBar  WidgetType = 6
	WidgetGGameBar    WidgetType = 7
	WidgetGSpinner    WidgetType = 8
	WidgetGContainer  WidgetType = 50
	WidgetGLinePanel  WidgetType = 51
	WidgetGTextArea   WidgetType = 52
	WidgetGWindow     WidgetType = 53
)

func (t WidgetType) String() string {
	switch t {
	case WidgetGIcon:
		return "GIcon"
	case WidgetGGameIcon:
		return "GGameIcon"
	case WidgetGImageNum:
		return "GImageNumer"
	case WidgetGLabel:
		return "GLabel"
	case WidgetGPixelLabel:
		return "GPixelLabel"
	case WidgetGScrollBar:
		return "GScrollBar"
	case WidgetGGameBar:
		return "GGameBar"
	case WidgetGSpinner:
		return "GSpinner"
	case WidgetGContainer:
		return "GContainer"
	case WidgetGLinePanel:
		return "GLinePanel"
	case WidgetGTextArea:
		return "GTextArea"
	case WidgetGWindow:
		return "GWindow"
	default:
		return fmt.Sprintf("Widget(%d)", t)
	}
}

// CheckUIExpr evaluates WorldOL's packed dynamic layout integer format (XmlParse.checkInt):
// encodes multiples of fontHeight, screenWidth*(a/b), and screenHeight*(c/d).
func CheckUIExpr(raw int32, screenW, screenH, fontH int) int {
	abs := int(raw)
	if abs < 0 {
		abs = -abs
	}
	abs /= 1000
	if abs == 0 {
		return int(raw)
	}
	res := int(raw) % 1000
	fMul := abs / 10000
	rem := abs % 10000
	wNum := rem / 1000
	rem %= 1000
	wDen := rem / 100
	rem %= 100
	hNum := rem / 10
	hDen := rem % 10
	if fMul > 0 {
		res += fMul * fontH
	}
	if wNum > 0 && wDen > 0 {
		res += (screenW * wNum) / wDen
	}
	if hNum > 0 && hDen > 0 {
		res += (screenH * hNum) / hDen
	}
	return res
}

type UIAttrOp struct {
	Op      uint8
	Ints    []int32
	Ints2   []int32
	Ints3   []int32
	Strings []string
	Str     string
	Flag    bool
	Flag2   bool
}

type UIWidget struct {
	Type     WidgetType
	VmData   [21]int32 // vmData[19] defaults to -1 (eventType / id)
	Ops      []UIAttrOp
	Children []*UIWidget
}

// UIFile holds the decoded contents of assets/ui/<id>.ui (UIHandler.loadUIFromXML):
// a reusable widget library followed by the root GContainer widget tree.
type UIFile struct {
	ID      int
	Library []*UIWidget
	Root    *UIWidget
}

func ParseUIFile(data []byte, uiID int) (*UIFile, error) {
	r := &uiReader{b: data, id: uiID}
	libCount, err := r.u8()
	if err != nil {
		return nil, err
	}
	lib := make([]*UIWidget, libCount)
	for i := 0; i < int(libCount); i++ {
		w, err := r.parseWidget()
		if err != nil {
			return nil, fmt.Errorf("ui %d lib[%d]: %w", uiID, i, err)
		}
		lib[i] = w
	}
	root, err := r.parseWidget()
	if err != nil {
		return nil, fmt.Errorf("ui %d root: %w", uiID, err)
	}
	return &UIFile{ID: uiID, Library: lib, Root: root}, nil
}

type uiReader struct {
	b   []byte
	off int
	id  int
}

func (r *uiReader) u8() (uint8, error) {
	if r.off >= len(r.b) {
		return 0, fmt.Errorf("EOF at %d", r.off)
	}
	v := r.b[r.off]
	r.off++
	return v, nil
}

func (r *uiReader) boolByte() (bool, error) {
	v, err := r.u8()
	return v == 1, err
}

func (r *uiReader) i16() (int16, error) {
	if r.off+2 > len(r.b) {
		return 0, fmt.Errorf("EOF reading i16 at %d", r.off)
	}
	v := int16(binary.BigEndian.Uint16(r.b[r.off : r.off+2]))
	r.off += 2
	return v, nil
}

func (r *uiReader) i32() (int32, error) {
	if r.off+4 > len(r.b) {
		return 0, fmt.Errorf("EOF reading i32 at %d", r.off)
	}
	v := int32(binary.BigEndian.Uint32(r.b[r.off : r.off+4]))
	r.off += 4
	return v, nil
}

func (r *uiReader) utf() (string, error) {
	if r.off+2 > len(r.b) {
		return "", fmt.Errorf("EOF reading utf len at %d", r.off)
	}
	n := int(binary.BigEndian.Uint16(r.b[r.off : r.off+2]))
	r.off += 2
	if r.off+n > len(r.b) {
		return "", fmt.Errorf("EOF reading utf(%d) at %d", n, r.off)
	}
	s := string(r.b[r.off : r.off+n])
	r.off += n
	return s, nil
}

func (r *uiReader) intArray() ([]int32, error) {
	n, err := r.u8()
	if err != nil {
		return nil, err
	}
	out := make([]int32, n)
	for i := 0; i < int(n); i++ {
		v, err := r.i32()
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

func (r *uiReader) strArray() ([]string, error) {
	n, err := r.u8()
	if err != nil {
		return nil, err
	}
	out := make([]string, n)
	for i := 0; i < int(n); i++ {
		s, err := r.utf()
		if err != nil {
			return nil, err
		}
		out[i] = s
	}
	return out, nil
}

func (r *uiReader) parseWidget() (*UIWidget, error) {
	wt, err := r.u8()
	if err != nil {
		return nil, err
	}
	w := &UIWidget{Type: WidgetType(wt)}
	w.VmData[19] = -1

	vmCount, err := r.u8()
	if err != nil {
		return nil, err
	}
	for i := 0; i < int(vmCount); i++ {
		idx, err := r.u8()
		if err != nil {
			return nil, err
		}
		val, err := r.i32()
		if err != nil {
			return nil, err
		}
		if idx < 21 {
			w.VmData[idx] = val
		}
	}

	methodCount, err := r.u8()
	if err != nil {
		return nil, err
	}
	if methodCount > 0 {
		w.Ops = make([]UIAttrOp, 0, methodCount)
		for i := 0; i < int(methodCount); i++ {
			op, err := r.parseMethod(w.Type)
			if err != nil {
				return nil, fmt.Errorf("widget %s method[%d]: %w", w.Type, i, err)
			}
			w.Ops = append(w.Ops, op)
		}
	}

	childCount, err := r.u8()
	if err != nil {
		return nil, err
	}
	if childCount > 0 {
		w.Children = make([]*UIWidget, childCount)
		for i := 0; i < int(childCount); i++ {
			c, err := r.parseWidget()
			if err != nil {
				return nil, fmt.Errorf("widget %s child[%d]: %w", w.Type, i, err)
			}
			w.Children[i] = c
		}
	}
	return w, nil
}

func isLinePanelType(wt WidgetType) bool {
	return wt == WidgetGLinePanel || wt == WidgetGTextArea || wt == WidgetGWindow
}

func isLabelType(wt WidgetType) bool {
	return wt == WidgetGLabel || wt == WidgetGPixelLabel || wt == WidgetGIcon
}

func (r *uiReader) parseMethod(wt WidgetType) (UIAttrOp, error) {
	code, err := r.u8()
	if err != nil {
		return UIAttrOp{}, err
	}
	op := UIAttrOp{Op: code}
	readN32 := func(n int) ([]int32, error) {
		arr := make([]int32, n)
		for i := 0; i < n; i++ {
			v, err := r.i32()
			if err != nil {
				return nil, err
			}
			arr[i] = v
		}
		return arr, nil
	}

	switch code {
	case 0: // setBorder(b,b,b,b)
		arr := make([]int32, 4)
		for i := 0; i < 4; i++ {
			v, err := r.u8()
			if err != nil {
				return op, err
			}
			arr[i] = int32(int8(v))
		}
		op.Ints = arr
	case 1: // setBounds(i,i,i,i)
		op.Ints, err = readN32(4)
	case 2: // setLayoutMode(6 ints)
		op.Ints, err = readN32(6)
	case 3, 36, 37, 38, 39, 42, 43, 44: // intArray
		op.Ints, err = r.intArray()
	case 4, 33, 48: // bool
		op.Flag, err = r.boolByte()
	case 5, 6, 7, 8, 9, 26: // 2 ints
		op.Ints, err = readN32(2)
	case 11, 12:
		if isLinePanelType(wt) {
			op.Ints, err = r.intArray()
			if err == nil {
				op.Ints2, err = readN32(3)
			}
		} else if isLabelType(wt) {
			op.Str, err = r.utf()
			if err == nil {
				op.Ints, err = readN32(3)
			}
		}
	case 13, 14:
		op.Ints, err = r.intArray()
		if err != nil {
			return op, err
		}
		imgID, err2 := r.i32()
		if err2 != nil {
			return op, err2
		}
		s1, err2 := r.i16()
		if err2 != nil {
			return op, err2
		}
		if wt == WidgetGTextArea {
			op.Ints2 = []int32{imgID, int32(s1)}
		} else if isLabelType(wt) {
			s2, err3 := r.i16()
			if err3 != nil {
				return op, err3
			}
			op.Ints2 = []int32{imgID, int32(s1), int32(s2)}
		}
	case 15, 16, 45: // 4 ints
		op.Ints, err = readN32(4)
	case 17: // setFont(byte)
		v, err2 := r.u8()
		op.Ints = []int32{int32(int8(v))}
		err = err2
	case 18: // setLineColorTable(intArray, bool)
		op.Ints, err = r.intArray()
		if err == nil {
			op.Flag, err = r.boolByte()
		}
	case 19: // batchAdd(libIdx, count, intArr, strArr, intArr)
		op.Ints, err = readN32(2)
		if err == nil {
			op.Ints2, err = r.intArray()
		}
		if err == nil {
			op.Strings, err = r.strArray()
		}
		if err == nil {
			op.Ints3, err = r.intArray()
		}
	case 21, 24, 25, 40, 46: // 3 ints
		op.Ints, err = readN32(3)
	case 22: // GGameIcon setData(int, bool, bool)
		v, err2 := r.i32()
		if err2 != nil {
			return op, err2
		}
		op.Ints = []int32{v}
		op.Flag, err = r.boolByte()
		if err == nil {
			op.Flag2, err = r.boolByte()
		}
	case 23, 28, 30, 32, 34, 35, 47: // 1 int
		op.Ints, err = readN32(1)
	case 27: // GTextArea setData(utf, int, int, bool)
		op.Str, err = r.utf()
		if err == nil {
			op.Ints, err = readN32(2)
		}
		if err == nil {
			op.Flag, err = r.boolByte()
		}
	case 29: // addScrollBar(byte, 4 ints)
		sbType, err2 := r.u8()
		if err2 != nil {
			return op, err2
		}
		rest, err2 := readN32(4)
		if err2 != nil {
			return op, err2
		}
		op.Ints = append([]int32{int32(int8(sbType))}, rest...)
	case 31: // GIcon setNumberData(5 ints)
		op.Ints, err = readN32(5)
	case 41: // GImageNumer setNumerString(utf)
		op.Str, err = r.utf()
	default:
		return op, fmt.Errorf("unknown ui method opcode %d at %d", code, r.off-1)
	}
	return op, err
}

// CountWidgets returns total nodes in the widget tree (for diagnostics).
func (u *UIFile) CountWidgets() int {
	var walk func(w *UIWidget) int
	walk = func(w *UIWidget) int {
		if w == nil {
			return 0
		}
		n := 1
		for _, c := range w.Children {
			n += walk(c)
		}
		return n
	}
	n := walk(u.Root)
	for _, l := range u.Library {
		n += walk(l)
	}
	return n
}
