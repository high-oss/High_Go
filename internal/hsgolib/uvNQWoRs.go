// bytebuffer.go ← hsByteBuffer.ts + hsbytebuffer.dart
//
// Positioned binary reader/writer over a []byte, with both big-endian (BE) and
// little-endian (LE) accessors for widths 2..8. Method names mirror the JS
// buffer so parser code reads identically.
//
// Divergence (documented in doc.go): Go has real int64/uint64, so 5..8-byte
// reads are exact and never panic on overflow — unlike JS's getDynamicBytesLE,
// which throws past Number.MAX_SAFE_INTEGER, and the JS 32-bit `|` truncation in
// the 5..8-byte methodMap readers. Go therefore reads these losslessly (matching
// the hardcoded JS path's getDynamicBytesLE and the Dart SDK). Remaining() is
// adopted from Dart for pre-read bounds checks.
package hsgolib

// ByteBuffer is a cursor over a byte slice.
type ByteBuffer struct {
	zFteVHZv                   int
	bqfLQACi                  []byte
	xfZXUJvJ               int
	roTKoLTP bool
}

// Allocate creates a writable buffer. When reserveDataLenInShort is true, two
// leading bytes are reserved for a back-patched big-endian length header and the
// cursor starts at 2 (mirrors the JS constructor).
func Allocate(lqIltrQU int, roTKoLTP bool) *ByteBuffer {
	nYfubisY := &ByteBuffer{bqfLQACi: make([]byte, lqIltrQU)}
	if roTKoLTP {
		nYfubisY.roTKoLTP = true
		nYfubisY.zFteVHZv = 2
	}
	return nYfubisY
}

// Wrap wraps an existing slice for reading.
func Wrap(bqfLQACi []byte) *ByteBuffer { return &ByteBuffer{bqfLQACi: bqfLQACi} }

// Assign replaces the backing slice and rewinds (mirrors HSByteBuffer.assign).
func (nYfubisY *ByteBuffer) Assign(bqfLQACi []byte) {
	nYfubisY.bqfLQACi = bqfLQACi
	nYfubisY.zFteVHZv = 0
}

func (nYfubisY *ByteBuffer) Clear() { nYfubisY.zFteVHZv = 0 }

func (nYfubisY *ByteBuffer) Mark() { nYfubisY.xfZXUJvJ = nYfubisY.zFteVHZv }

func (nYfubisY *ByteBuffer) Reset() int {
	nYfubisY.zFteVHZv = nYfubisY.xfZXUJvJ
	nYfubisY.xfZXUJvJ = 0
	return nYfubisY.zFteVHZv
}

// Position returns the cursor; PositionSet moves it.
func (nYfubisY *ByteBuffer) Position() int     { return nYfubisY.zFteVHZv }
func (nYfubisY *ByteBuffer) PositionSet(uLEDKpMm int) { nYfubisY.zFteVHZv = uLEDKpMm }

func (nYfubisY *ByteBuffer) Forward(zAdDRFpX int)  { nYfubisY.zFteVHZv += zAdDRFpX }
func (nYfubisY *ByteBuffer) Backward(zAdDRFpX int) { nYfubisY.zFteVHZv -= zAdDRFpX }

// Remaining reports unread bytes (adopted from hsbytebuffer.dart). Used for
// v2.0 pre-read bounds checks so a corrupt length disconnects cleanly instead of
// panicking on a slice bound.
func (nYfubisY *ByteBuffer) Remaining() int { return len(nYfubisY.bqfLQACi) - nYfubisY.zFteVHZv }

// GetBytes finalizes a written buffer, back-patching the reserved length header.
func (nYfubisY *ByteBuffer) GetBytes() []byte {
	if nYfubisY.roTKoLTP {
		miHlGXiP := nYfubisY.zFteVHZv - 2
		nYfubisY.bqfLQACi[0] = byte((miHlGXiP >> 8) & 0xFF)
		nYfubisY.bqfLQACi[1] = byte(miHlGXiP & 0xFF)
	}
	return nYfubisY.bqfLQACi
}

// Array returns the backing slice (mirrors HSByteBuffer.array).
func (nYfubisY *ByteBuffer) Array() []byte { return nYfubisY.bqfLQACi }

// ---- writers ----

func (nYfubisY *ByteBuffer) Put(pBCevunJ int) {
	nYfubisY.bqfLQACi[nYfubisY.zFteVHZv] = byte(pBCevunJ)
	nYfubisY.zFteVHZv++
}

func (nYfubisY *ByteBuffer) PutAt(zFteVHZv, pBCevunJ int) { nYfubisY.bqfLQACi[zFteVHZv] = byte(pBCevunJ) }

func (nYfubisY *ByteBuffer) PutShort(pBCevunJ int) {
	nYfubisY.bqfLQACi[nYfubisY.zFteVHZv] = byte((pBCevunJ >> 8) & 0xFF)
	nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1] = byte(pBCevunJ & 0xFF)
	nYfubisY.zFteVHZv += 2
}

func (nYfubisY *ByteBuffer) PutInt(pBCevunJ int) {
	nYfubisY.bqfLQACi[nYfubisY.zFteVHZv] = byte((pBCevunJ >> 24) & 0xFF)
	nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1] = byte((pBCevunJ >> 16) & 0xFF)
	nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2] = byte((pBCevunJ >> 8) & 0xFF)
	nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+3] = byte(pBCevunJ & 0xFF)
	nYfubisY.zFteVHZv += 4
}

func (nYfubisY *ByteBuffer) PutLong(pBCevunJ int64) {
	for zSdrsoNt := 0; zSdrsoNt < 8; zSdrsoNt++ {
		nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+zSdrsoNt] = byte((pBCevunJ >> uint(56-8*zSdrsoNt)) & 0xFF)
	}
	nYfubisY.zFteVHZv += 8
}

// PutLongAsBigInt mirrors HSByteBuffer.putLongAsBigInt (8-byte big-endian).
func (nYfubisY *ByteBuffer) PutLongAsBigInt(pBCevunJ int64) { nYfubisY.PutLong(pBCevunJ) }

func (nYfubisY *ByteBuffer) PutString(kaJKiDEU string) {
	for zSdrsoNt := 0; zSdrsoNt < len(kaJKiDEU); zSdrsoNt++ {
		nYfubisY.bqfLQACi[nYfubisY.zFteVHZv] = kaJKiDEU[zSdrsoNt]
		nYfubisY.zFteVHZv++
	}
}

func (nYfubisY *ByteBuffer) PutByteArray(pBCevunJ []byte) {
	copy(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv:], pBCevunJ)
	nYfubisY.zFteVHZv += len(pBCevunJ)
}

// ---- single-byte / index reads ----

func (nYfubisY *ByteBuffer) Get() int {
	jfPWiwuL := int(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv])
	nYfubisY.zFteVHZv++
	return jfPWiwuL
}

func (nYfubisY *ByteBuffer) GetFromIndex(zSdrsoNt int) int { return int(nYfubisY.bqfLQACi[zSdrsoNt]) }

// ---- 2-byte ----

func (nYfubisY *ByteBuffer) GetShort() int {
	jfPWiwuL := (int(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv]) << 8) | int(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1])
	nYfubisY.zFteVHZv += 2
	return jfPWiwuL
}
func (nYfubisY *ByteBuffer) GetShortBE() int { return nYfubisY.GetShort() }

func (nYfubisY *ByteBuffer) GetShortLE() int {
	jfPWiwuL := int(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv]) | (int(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1]) << 8)
	nYfubisY.zFteVHZv += 2
	return jfPWiwuL
}

func (nYfubisY *ByteBuffer) GetShortLEFromIndex(oHMspVfS int) int {
	return int(nYfubisY.bqfLQACi[oHMspVfS]) | (int(nYfubisY.bqfLQACi[oHMspVfS+1]) << 8)
}

// ---- 3-byte ----

func (nYfubisY *ByteBuffer) GetThreeBytes() int {
	jfPWiwuL := (int(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv]) << 16) | (int(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1]) << 8) | int(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2])
	nYfubisY.zFteVHZv += 3
	return jfPWiwuL
}
func (nYfubisY *ByteBuffer) GetThreeBytesBE() int { return nYfubisY.GetThreeBytes() }

func (nYfubisY *ByteBuffer) GetThreeBytesLE() int {
	jfPWiwuL := int(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv]) | (int(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1]) << 8) | (int(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2]) << 16)
	nYfubisY.zFteVHZv += 3
	return jfPWiwuL
}

// ---- 4-byte (signed 32-bit semantics, mirroring JS) ----

func (nYfubisY *ByteBuffer) GetInt() int {
	jfPWiwuL := int32(uint32(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv])<<24 | uint32(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1])<<16 | uint32(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2])<<8 | uint32(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+3]))
	nYfubisY.zFteVHZv += 4
	return int(jfPWiwuL)
}
func (nYfubisY *ByteBuffer) GetIntBE() int { return nYfubisY.GetInt() }

func (nYfubisY *ByteBuffer) GetIntLE() int {
	jfPWiwuL := int32(uint32(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv]) | uint32(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1])<<8 | uint32(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2])<<16 | uint32(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+3])<<24)
	nYfubisY.zFteVHZv += 4
	return int(jfPWiwuL)
}

func (nYfubisY *ByteBuffer) GetIntLEFromIndex(oHMspVfS int) int {
	return int(int32(uint32(nYfubisY.bqfLQACi[oHMspVfS]) | uint32(nYfubisY.bqfLQACi[oHMspVfS+1])<<8 | uint32(nYfubisY.bqfLQACi[oHMspVfS+2])<<16 | uint32(nYfubisY.bqfLQACi[oHMspVfS+3])<<24))
}

// ---- 5/6/7/8-byte (exact int64; LE is the protocol direction for v2.0) ----

func (nYfubisY *ByteBuffer) GetFiveBytesLE() int64 {
	jfPWiwuL := int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv]) | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1])<<8 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2])<<16 |
		int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+3])<<24 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+4])<<32
	nYfubisY.zFteVHZv += 5
	return jfPWiwuL
}
func (nYfubisY *ByteBuffer) GetFiveBytesBE() int64 {
	jfPWiwuL := int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv])<<32 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1])<<24 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2])<<16 |
		int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+3])<<8 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+4])
	nYfubisY.zFteVHZv += 5
	return jfPWiwuL
}

func (nYfubisY *ByteBuffer) GetSixBytesLE() int64 {
	jfPWiwuL := int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv]) | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1])<<8 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2])<<16 |
		int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+3])<<24 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+4])<<32 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+5])<<40
	nYfubisY.zFteVHZv += 6
	return jfPWiwuL
}
func (nYfubisY *ByteBuffer) GetSixBytesBE() int64 {
	jfPWiwuL := int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv])<<40 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1])<<32 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2])<<24 |
		int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+3])<<16 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+4])<<8 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+5])
	nYfubisY.zFteVHZv += 6
	return jfPWiwuL
}

func (nYfubisY *ByteBuffer) GetSevenBytesLE() int64 {
	jfPWiwuL := int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv]) | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1])<<8 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2])<<16 |
		int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+3])<<24 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+4])<<32 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+5])<<40 |
		int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+6])<<48
	nYfubisY.zFteVHZv += 7
	return jfPWiwuL
}
func (nYfubisY *ByteBuffer) GetSevenBytesBE() int64 {
	jfPWiwuL := int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv])<<48 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1])<<40 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2])<<32 |
		int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+3])<<24 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+4])<<16 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+5])<<8 |
		int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+6])
	nYfubisY.zFteVHZv += 7
	return jfPWiwuL
}

func (nYfubisY *ByteBuffer) GetLongLE() int64 {
	jfPWiwuL := int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv]) | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1])<<8 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2])<<16 |
		int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+3])<<24 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+4])<<32 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+5])<<40 |
		int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+6])<<48 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+7])<<56
	nYfubisY.zFteVHZv += 8
	return jfPWiwuL
}
func (nYfubisY *ByteBuffer) GetLong() int64 {
	jfPWiwuL := int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv])<<56 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+1])<<48 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+2])<<40 |
		int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+3])<<32 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+4])<<24 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+5])<<16 |
		int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+6])<<8 | int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv+7])
	nYfubisY.zFteVHZv += 8
	return jfPWiwuL
}
func (nYfubisY *ByteBuffer) GetLongBE() int64 { return nYfubisY.GetLong() }

// GetDynamicBytesLE reads `size` little-endian bytes as an exact int64.
func (nYfubisY *ByteBuffer) GetDynamicBytesLE(usmHBNVz int) int64 {
	var fciqledr int64
	for zSdrsoNt := 0; zSdrsoNt < usmHBNVz; zSdrsoNt++ {
		fciqledr |= int64(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv]) << uint(zSdrsoNt*8)
		nYfubisY.zFteVHZv++
	}
	return fciqledr
}

// GetDynamicBytesLE2 dispatches by width (mirrors HSByteBuffer.getDynamicBytesLE2).
func (nYfubisY *ByteBuffer) GetDynamicBytesLE2(usmHBNVz int) int64 {
	switch usmHBNVz {
	case 1:
		return int64(nYfubisY.Get())
	case 2:
		return int64(nYfubisY.GetShortLE())
	case 3:
		return int64(nYfubisY.GetThreeBytesLE())
	case 4:
		return int64(nYfubisY.GetIntLE())
	case 5:
		return nYfubisY.GetFiveBytesLE()
	case 6:
		return nYfubisY.GetSixBytesLE()
	case 7:
		return nYfubisY.GetSevenBytesLE()
	case 8:
		return nYfubisY.GetLongLE()
	default:
		return 0
	}
}

func (nYfubisY *ByteBuffer) GetString(tTfnyjZJ int) string {
	kaJKiDEU := string(nYfubisY.bqfLQACi[nYfubisY.zFteVHZv : nYfubisY.zFteVHZv+tTfnyjZJ])
	nYfubisY.zFteVHZv += tTfnyjZJ
	return kaJKiDEU
}

func (nYfubisY *ByteBuffer) GetByteArray(tTfnyjZJ int) []byte {
	jfPWiwuL := make([]byte, tTfnyjZJ)
	copy(jfPWiwuL, nYfubisY.bqfLQACi[nYfubisY.zFteVHZv:nYfubisY.zFteVHZv+tTfnyjZJ])
	nYfubisY.zFteVHZv += tTfnyjZJ
	return jfPWiwuL
}
