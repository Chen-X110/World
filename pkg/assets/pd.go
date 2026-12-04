package assets

import (
	"encoding/binary"
	"fmt"
	"sort"
)

// PairedPack holds an indexed pair of .pn (IDs) and .pd (length-prefixed payloads),
// matching com.hz.main.ResourceHandler.loadPackageName / loadPackageData.
type PairedPack struct {
	IDs   []int16
	Items [][]byte
}

// ParsePN decodes a .pn ID list: int16BE count + count * int16BE id.
func ParsePN(data []byte) ([]int16, error) {
	if len(data) < 2 {
		return nil, fmt.Errorf("pn: truncated header")
	}
	n := int(int16(binary.BigEndian.Uint16(data[0:2])))
	if n < 0 || len(data) < 2+n*2 {
		return nil, fmt.Errorf("pn: invalid count %d for len %d", n, len(data))
	}
	ids := make([]int16, n)
	for i := 0; i < n; i++ {
		ids[i] = int16(binary.BigEndian.Uint16(data[2+i*2 : 4+i*2]))
	}
	return ids, nil
}

// ParsePairedPD decodes a length-prefixed .pd paired with a .pn (e.g. map/1.pd, ani/3.pd).
func ParsePairedPD(pdData, pnData []byte) (*PairedPack, error) {
	ids, err := ParsePN(pnData)
	if err != nil {
		return nil, err
	}
	if len(pdData) < 2 {
		return nil, fmt.Errorf("pd: truncated header")
	}
	n := int(int16(binary.BigEndian.Uint16(pdData[0:2])))
	if n < 0 {
		return nil, fmt.Errorf("pd: negative count %d", n)
	}
	items := make([][]byte, n)
	off := 2
	for i := 0; i < n; i++ {
		if off+2 > len(pdData) {
			return nil, fmt.Errorf("pd: truncated entry %d length at %d", i, off)
		}
		sz := int(int16(binary.BigEndian.Uint16(pdData[off : off+2])))
		off += 2
		if sz < 0 || off+sz > len(pdData) {
			return nil, fmt.Errorf("pd: invalid entry %d size %d at %d (len=%d)", i, sz, off, len(pdData))
		}
		buf := make([]byte, sz)
		copy(buf, pdData[off:off+sz])
		items[i] = buf
		off += sz
	}
	return &PairedPack{IDs: ids, Items: items}, nil
}

// Get looks up an entry by sorted ID using binary search (matching Tool.binarySearch).
func (p *PairedPack) Get(id int16) []byte {
	if p == nil || len(p.IDs) == 0 {
		return nil
	}
	idx := sort.Search(len(p.IDs), func(i int) bool { return p.IDs[i] >= id })
	if idx < len(p.IDs) && p.IDs[idx] == id && idx < len(p.Items) {
		return p.Items[idx]
	}
	return nil
}

// OffsetPack holds a self-contained .pd archive (matching ResourceHandler.getAniData):
//   int16BE count + count * int16BE id
//   int16BE offCount (== count+1) + offCount * uint16BE offset
//   concatenated raw data blobs
type OffsetPack struct {
	IDs     []int16
	Offsets []uint16
	Payload []byte
}

// ParseOffsetPD decodes an ani/*.pd offset-indexed archive.
func ParseOffsetPD(data []byte) (*OffsetPack, error) {
	if len(data) < 2 {
		return nil, fmt.Errorf("offset-pd: truncated header")
	}
	n := int(int16(binary.BigEndian.Uint16(data[0:2])))
	off := 2
	if n < 0 || off+n*2+2 > len(data) {
		return nil, fmt.Errorf("offset-pd: invalid id count %d (len=%d)", n, len(data))
	}
	ids := make([]int16, n)
	for i := 0; i < n; i++ {
		ids[i] = int16(binary.BigEndian.Uint16(data[off : off+2]))
		off += 2
	}
	offCount := int(int16(binary.BigEndian.Uint16(data[off : off+2])))
	off += 2
	if offCount < 0 || off+offCount*2 > len(data) {
		return nil, fmt.Errorf("offset-pd: invalid offset count %d (len=%d)", offCount, len(data))
	}
	offsets := make([]uint16, offCount)
	for i := 0; i < offCount; i++ {
		offsets[i] = binary.BigEndian.Uint16(data[off : off+2])
		off += 2
	}
	return &OffsetPack{
		IDs:     ids,
		Offsets: offsets,
		Payload: data[off:],
	}, nil
}

func (p *OffsetPack) Get(id int16) []byte {
	if p == nil || len(p.IDs) == 0 {
		return nil
	}
	idx := sort.Search(len(p.IDs), func(i int) bool { return p.IDs[i] >= id })
	if idx >= len(p.IDs) || p.IDs[idx] != id || idx+1 >= len(p.Offsets) {
		return nil
	}
	start := int(p.Offsets[idx])
	end := int(p.Offsets[idx+1])
	if start < 0 || end < start || end > len(p.Payload) {
		return nil
	}
	return p.Payload[start:end]
}

// Pack ID routing helpers copied 1:1 from com.hz.main.ResourceHandler.
func IsNeedChangeColorID(id int) bool {
	if id < 11000 {
		return true
	}
	if id >= 30000 && id < 32000 {
		return true
	}
	if id >= 12000 && id < 13000 {
		return true
	}
	return id >= 14000 && id < 15000
}

func AniPlPackID(id int) int {
	switch {
	case id < 6000:
		return 200
	case id < 8000:
		return 201
	case id < 8385:
		return 202
	case id < 10000:
		return 203
	case id < 20000:
		return 204
	default:
		return -1
	}
}

func AniPngPackID(id int) int {
	switch {
	case id < 2000:
		return 10
	case id < 4000:
		return 11
	case id < 5000:
		return 12
	case id < 6000:
		return 13
	case id < 7000:
		return 14
	case id < 8000:
		return 15
	case id < 8065:
		return 30
	case id < 8129:
		return 31
	case id < 8193:
		return 32
	case id < 8257:
		return 33
	case id < 8321:
		return 34
	case id < 8385:
		return 35
	case id < 8449:
		return 36
	case id < 8513:
		return 37
	case id < 8577:
		return 38
	case id < 8641:
		return 39
	case id < 8705:
		return 40
	case id < 8833:
		return 41
	case id < 12000:
		return 16
	case id < 14000:
		if id >= 12117 {
			return 22
		}
		return 17
	case id < 14061:
		return 18
	case id < 14125:
		return 49
	case id < 15000:
		return 48
	case id < 16000:
		return 19
	case id < 17000:
		return 20
	case id < 18082:
		return 21
	case id < 19000:
		return 23
	case id < 20000:
		return 24
	default:
		return -1
	}
}

func AniSprPackID(id int) int {
	switch {
	case id < 100:
		return 50
	case id < 200:
		return 100
	case id < 300:
		return 101
	case id < 400:
		return 102
	case id < 500:
		return 103
	case id < 600:
		return 104
	case id < 621:
		return 105
	case id < 700:
		return 98
	case id < 800:
		return 106
	case id < 1100:
		return 109
	case id < 1300:
		return 107
	case id < 1400:
		return 108
	case id >= 2000 && id < 4000:
		pak := ((id - 2000) / 100) + 120
		if pak == 129 && id >= 2963 && id < 3000 {
			return 130
		}
		return pak
	case id >= 30000 && id < 34999:
		pak := ((id - 30000) / 100) + 150
		if pak == 154 && id >= 30463 && id < 30500 {
			return 180
		}
		return pak
	default:
		return -1
	}
}
