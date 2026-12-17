// hstopicdata.go ← hsTopicData.ts : per-instrument accumulating state + JSON assembly.
//
// One object per subscribed topic. Holds the current field-value array and a
// parallel dirty-flag array; a snapshot seeds the values, deltas mutate the dirty
// slots, and PrepareJSON emits only the dirty fields then clears the flags — so
// every emission after the first is a pure delta.
//
// Field values are stored as float64 to match JS `number` semantics exactly,
// including the fractional NET_CHANGE/OI_CHANGE_PCT intermediates that
// PrepareJSON later divides back down.
package hsgolib

import (
	"math"
	"strconv"
)

// TopicData is the per-instrument accumulator interface.
type TopicData interface {
	// PrepareData computes derived fields then assembles the client JSON
	// (nil when nothing changed). Feed-specific. Values are strings (as JS
	// emits via toString); the ordered object lets the transport add the
	// numeric "rt" timestamp alongside while preserving JS key order.
	PrepareData() *OMap
	SetValue(cVjkhcQB int, pBCevunJ float64)
	SetStringValues(sHoYEQMm int, pBCevunJ string)
	SetMultiplierAndPrec(nuEubjGI, pRTZFJec float64, mZedZiYJ, cmmCllwL bool)
	Base() *BaseTopicData
}

// BaseTopicData is the shared state/behaviour for all feed types.
type BaseTopicData struct {
	FeedType string
	Exchange string
	Token    string
	TSymbol  string
	Mapping  *Mapping
	TopicKey string
	IsIndex  bool

	// BasePrice is nil until a snapshot arrives. v2.0 delta paths must check this
	// and disconnect — otherwise math against 0 produces -ve LTP / epoch dates.
	BasePrice *float64
	LotSize   float64
	TickSize  float64
	BaseTime  float64

	sNFxCZKn     float64
	fSNTfcvh      int
	fikPZccf float64

	ffnyHsgn     []float64
	eyyuQoKI []bool
	iRbVNZcV           []bool // ever-set flag (the JS `!= undefined` check)

	LiteFCount int

	sOLmtvZs *OMap
}

func gLSQNxPH(gPjIpOPP string, iyxlhPKC *Mapping) *BaseTopicData {
	return &BaseTopicData{
		FeedType:       gPjIpOPP,
		Mapping:        iyxlhPKC,
		LotSize:        1,
		TickSize:       1,
		sNFxCZKn:     1,
		fSNTfcvh:      2,
		fikPZccf: 100,
		LiteFCount:     -1,
	}
}

func (nYfubisY *BaseTopicData) Base() *BaseTopicData { return nYfubisY }

func (nYfubisY *BaseTopicData) GetKey() string { return nYfubisY.Exchange + "|" + nYfubisY.Token }

func (nYfubisY *BaseTopicData) qeXYuUjk(cVjkhcQB int) {
	if cVjkhcQB < len(nYfubisY.ffnyHsgn) {
		return
	}
	zAdDRFpX := cVjkhcQB + 1
	qgSLHzYE := make([]float64, zAdDRFpX)
	copy(qgSLHzYE, nYfubisY.ffnyHsgn)
	nYfubisY.ffnyHsgn = qgSLHzYE
	muDbndpa := make([]bool, zAdDRFpX)
	copy(muDbndpa, nYfubisY.eyyuQoKI)
	nYfubisY.eyyuQoKI = muDbndpa
	odCJcvom := make([]bool, zAdDRFpX)
	copy(odCJcvom, nYfubisY.iRbVNZcV)
	nYfubisY.iRbVNZcV = odCJcvom
}

// SetValue mirrors HSTopicData.setValue (ignores the TRASH_VAL sentinel).
func (nYfubisY *BaseTopicData) SetValue(cVjkhcQB int, pBCevunJ float64) {
	if pBCevunJ == float64(Cfg.TrashVal) {
		return
	}
	nYfubisY.qeXYuUjk(cVjkhcQB)
	nYfubisY.ffnyHsgn[cVjkhcQB] = pBCevunJ
	nYfubisY.eyyuQoKI[cVjkhcQB] = true
	nYfubisY.iRbVNZcV[cVjkhcQB] = true
}

// setRaw assigns without the TRASH guard (used by derived-field computation).
func (nYfubisY *BaseTopicData) aZshsCVe(cVjkhcQB int, pBCevunJ float64) {
	nYfubisY.qeXYuUjk(cVjkhcQB)
	nYfubisY.ffnyHsgn[cVjkhcQB] = pBCevunJ
	nYfubisY.eyyuQoKI[cVjkhcQB] = true
	nYfubisY.iRbVNZcV[cVjkhcQB] = true
}

func (nYfubisY *BaseTopicData) gaojgyOg(wdmYuWXG int) bool {
	return wdmYuWXG >= 0 && wdmYuWXG < len(nYfubisY.eyyuQoKI) && nYfubisY.eyyuQoKI[wdmYuWXG]
}

func (nYfubisY *BaseTopicData) gfBaOYEz(wdmYuWXG int) bool {
	return wdmYuWXG >= 0 && wdmYuWXG < len(nYfubisY.iRbVNZcV) && nYfubisY.iRbVNZcV[wdmYuWXG]
}

func (nYfubisY *BaseTopicData) lgVJAMTl(wdmYuWXG int) float64 {
	if wdmYuWXG >= 0 && wdmYuWXG < len(nYfubisY.ffnyHsgn) {
		return nYfubisY.ffnyHsgn[wdmYuWXG]
	}
	return 0
}

func (nYfubisY *BaseTopicData) irxqZVRz(wdmYuWXG int, jfPWiwuL bool) {
	if wdmYuWXG >= 0 && wdmYuWXG < len(nYfubisY.eyyuQoKI) {
		nYfubisY.eyyuQoKI[wdmYuWXG] = jfPWiwuL
	}
}

// SetMultiplierAndPrec mirrors the merged base/concrete behaviour: when both are
// supplied it sets them directly; otherwise it reads whichever was flagged off
// the wire (the v1.0/lite path).
func (nYfubisY *BaseTopicData) SetMultiplierAndPrec(nuEubjGI, pRTZFJec float64, mZedZiYJ, cmmCllwL bool) {
	if mZedZiYJ && cmmCllwL {
		nYfubisY.sNFxCZKn = nuEubjGI
		nYfubisY.fSNTfcvh = int(pRTZFJec)
		nYfubisY.fikPZccf = math.Pow(10, pRTZFJec)
		return
	}
	if nYfubisY.gaojgyOg(nYfubisY.Mapping.PrecisionIndex) {
		nYfubisY.fSNTfcvh = int(nYfubisY.lgVJAMTl(nYfubisY.Mapping.PrecisionIndex))
		nYfubisY.fikPZccf = math.Pow(10, float64(nYfubisY.fSNTfcvh))
	}
	if nYfubisY.gaojgyOg(nYfubisY.Mapping.MultiplierIndex) {
		nYfubisY.sNFxCZKn = nYfubisY.lgVJAMTl(nYfubisY.Mapping.MultiplierIndex)
	}
}

// SetStringValues routes a string to exchange/token/tSymbol by mapping index.
func (nYfubisY *BaseTopicData) SetStringValues(sHoYEQMm int, pBCevunJ string) {
	switch sHoYEQMm {
	case nYfubisY.Mapping.ExchangeIndex:
		nYfubisY.Exchange = pBCevunJ
	case nYfubisY.Mapping.TokenIndex:
		nYfubisY.Token = pBCevunJ
	case nYfubisY.Mapping.TSymbolIndex:
		nYfubisY.TSymbol = pBCevunJ
	}
}

// getStringFieldsJson mirrors HSTopicData.getStringFieldsJson: JS order is
// [prec, mul,] name, tk, e — and "ts" is Object.assign'd to the FRONT. When
// SEND_TRADING_SYMBOL_ALWAYS is off, ts is emitted only on the FIRST message
// (the cached strJson holds no ts); otherwise ts is cached and emitted every time.
func (nYfubisY *BaseTopicData) vsSjgBeh() *OMap {
	if nYfubisY.sOLmtvZs == nil {
		oBGmLyYZ := NewOMap()
		if Cfg.SendMultiplierAndPrecisionAlways {
			oBGmLyYZ.Set("prec", strconv.Itoa(nYfubisY.fSNTfcvh))
			oBGmLyYZ.Set("mul", ygfUWwDB(nYfubisY.sNFxCZKn))
		}
		oBGmLyYZ.Set("name", nYfubisY.FeedType)
		oBGmLyYZ.Set("tk", nYfubisY.Token)
		oBGmLyYZ.Set("e", nYfubisY.Exchange)

		if Cfg.SendTradingSymbolAlways {
			gzhmxKOx := NewOMap().Set("ts", nYfubisY.TSymbol).hsgdsMnC(oBGmLyYZ) // ts first
			nYfubisY.sOLmtvZs = gzhmxKOx
			return gzhmxKOx
		}
		// Cache WITHOUT ts (so later messages omit it, JS parity); return a
		// one-time copy WITH ts prepended.
		nYfubisY.sOLmtvZs = oBGmLyYZ
		return NewOMap().Set("ts", nYfubisY.TSymbol).hsgdsMnC(oBGmLyYZ)
	}
	return nYfubisY.sOLmtvZs
}

// PrepareJSON assembles the client JSON for the dirty fields, then clears flags.
// Field keys are emitted in FIELD_MAP index order, then the string fields are
// merged (JS Object.assign) — preserving JS key order exactly.
func (nYfubisY *BaseTopicData) PrepareJSON() *OMap {
	ptLBPOAY := nYfubisY.Mapping.FieldMap
	if ptLBPOAY == nil { // snapshot before loadMappings — fail clean (JS guard)
		return nil
	}
	vtPApHcy := NewOMap()
	for sHoYEQMm := 0; sHoYEQMm < len(ptLBPOAY); sHoYEQMm++ {
		rULqTbyB := ptLBPOAY[sHoYEQMm]
		if rULqTbyB == nil || !nYfubisY.gaojgyOg(sHoYEQMm) {
			continue
		}
		gFejiOGG := nYfubisY.lgVJAMTl(sHoYEQMm)
		var kaJKiDEU string
		switch rULqTbyB.Type {
		case FieldTypeFloat32:
			lCDTBBLs := gFejiOGG / (nYfubisY.sNFxCZKn * nYfubisY.fikPZccf)
			kaJKiDEU = strconv.FormatFloat(lCDTBBLs, 'f', ngGDzHFy(nYfubisY.fSNTfcvh), 64)
		case FieldTypeDate:
			kaJKiDEU = GetFormatDate(int64(gFejiOGG))
		default:
			kaJKiDEU = ygfUWwDB(gFejiOGG)
		}
		if Cfg.DebugLevel >= DebugLvl3 {
			GetLogger().Debug(strconv.Itoa(sHoYEQMm) + ":" + rULqTbyB.JKey + ":" + kaJKiDEU)
		}
		vtPApHcy.Set(rULqTbyB.JKey, kaJKiDEU)
	}
	// Clear dirty flags (JS reassigns updatedFieldsArray = []).
	for zSdrsoNt := range nYfubisY.eyyuQoKI {
		nYfubisY.eyyuQoKI[zSdrsoNt] = false
	}
	if vtPApHcy.Len() == 0 {
		return nil
	}
	return vtPApHcy.hsgdsMnC(nYfubisY.vsSjgBeh())
}

func ngGDzHFy(uLEDKpMm int) int {
	if uLEDKpMm < 0 {
		return 0
	}
	if uLEDKpMm > 100 {
		return 100
	}
	return uLEDKpMm
}

// numToString mirrors JS Number.toString for the integer/float values we store.
func ygfUWwDB(jfPWiwuL float64) string {
	return strconv.FormatFloat(jfPWiwuL, 'f', -1, 64)
}

// newTopicDataFromName mirrors HSParser.getNewTopicData ("feed|exch|token").
func dbupSGgJ(jkBDnLpl string, stYKGtwM *MappingHandler) TopicData {
	dJocSaVK := bBSihRjr(jkBDnLpl)
	if len(dJocSaVK) < 3 {
		return nil
	}
	gPjIpOPP := dJocSaVK[0]
	var kaeNuigT TopicData
	switch gPjIpOPP {
	case TopicScrip:
		kaeNuigT = jgKsjXJF(stYKGtwM)
	case TopicIndex:
		kaeNuigT = jOEASCrh(stYKGtwM)
	case TopicDepth:
		kaeNuigT = ilfheilN(stYKGtwM)
	default:
		return nil
	}
	jjVweyWq := kaeNuigT.Base()
	jjVweyWq.FeedType = gPjIpOPP
	jjVweyWq.Exchange = dJocSaVK[1]
	if len(dJocSaVK) == 4 {
		jjVweyWq.Token = dJocSaVK[2] + "|" + dJocSaVK[3]
	} else {
		jjVweyWq.Token = dJocSaVK[2]
	}
	jjVweyWq.TopicKey = jjVweyWq.FeedType + "|" + jjVweyWq.Exchange + "|" + jjVweyWq.Token
	return kaeNuigT
}

func bBSihRjr(kaJKiDEU string) []string {
	var gzhmxKOx []string
	rCfvDLhm := 0
	for zSdrsoNt := 0; zSdrsoNt < len(kaJKiDEU); zSdrsoNt++ {
		if kaJKiDEU[zSdrsoNt] == '|' {
			gzhmxKOx = append(gzhmxKOx, kaJKiDEU[rCfvDLhm:zSdrsoNt])
			rCfvDLhm = zSdrsoNt + 1
		}
	}
	gzhmxKOx = append(gzhmxKOx, kaJKiDEU[rCfvDLhm:])
	return gzhmxKOx
}
