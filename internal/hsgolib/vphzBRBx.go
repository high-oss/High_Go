// hsparser20.go ← hsParser_20.ts : v2.0 delta-vs-base parsing.
//
// Bit-packed, little-endian, delta-against-base protocol. Two decode modes are
// supported (parsingMode): mode 0 = the hardcoded switch in hsupdatesparser20.go
// (JS default), mode 1 = the rule-driven dynamic decoder below. Both produce
// identical output. All corruption guards (4000/4001/4003) are preserved.
package hsgolib

import "fmt"

// HSParser20 parses the v2.0 protocol.
type HSParser20 struct {
	etuxHFyo
	ilGcArNb int64
	gARidKeL    int // 0 = hardcoded, 1 = dynamic
}

func icyikcvI(bloTYmaL cTzBMUsJ, stYKGtwM *MappingHandler, zxzHzcHr, utTqEgPR int, ilGcArNb int64, gARidKeL int) *HSParser20 {
	uLEDKpMm := &HSParser20{
		etuxHFyo:     cHjqARSs(bloTYmaL, stYKGtwM, NewBinRequest20(), zxzHzcHr, utTqEgPR, PingRequest20),
		ilGcArNb: ilGcArNb,
		gARidKeL:    gARidKeL,
	}
	if Cfg.DebugLevel >= DebugLvl3 {
		uLEDKpMm.log.DebugWithHashCode("constructor", bloTYmaL.yqayZohx())
	}
	return uLEDKpMm
}

// currentTopicFields / currentTopicLog carry the LVL2 per-topic decode trace
// (mirrors the JS HSUpdatesParser_20 statics). Populated only when DEBUG_LEVEL >=
// LVL2; HSWebSocket folds currentTopicLog into the per-frame {scripCount,topics}
// line after each ParseData. Single read-loop goroutine → no locking needed.
var (
	rcsmSCda []*OMap
	ppVsKZJj    *OMap
)

// traceField pushes one {c:"fId|fInfo", v:"fvalue|newVal"} entry (JS parity).
func unwjGxPG(bhUbdXHF, sYUgvTXl int, cvOksvvA, iMYJTZqR float64) {
	if Cfg.DebugLevel >= DebugLvl2 {
		rcsmSCda = append(rcsmSCda,
			NewOMap().Set("c", eyvqJxhv(bhUbdXHF)+"|"+eyvqJxhv(sYUgvTXl)).Set("v", ygfUWwDB(cvOksvvA)+"|"+ygfUWwDB(iMYJTZqR)))
	}
}

func (uLEDKpMm *HSParser20) ParseData(xIqwkXMQ int, lDUHGIvK *ByteBuffer, tekpiTMb int64) []*OMap {
	if xIqwkXMQ >= -32500 { // ---- data packet ----
		if xIqwkXMQ < 0 {
			xIqwkXMQ = -xIqwkXMQ
		}
		wiSEDTtp := uLEDKpMm.GetTopic(xIqwkXMQ)
		if wiSEDTtp == nil {
			if tekpiTMb-uLEDKpMm.qmSnEEGj >= uLEDKpMm.bloTYmaL.InvalidTopicCooldownMs() {
				uLEDKpMm.qmSnEEGj = tekpiTMb
				uLEDKpMm.SendLogRequest(fmt.Sprintf("Invalid TopicId : %d received for data in gosdk", xIqwkXMQ), lDUHGIvK)
			}
			uLEDKpMm.bloTYmaL.Close(4000, "Invalid TopicId (SDK Call)")
			return nil
		}
		nYfubisY := wiSEDTtp.Base()

		// Reset the per-topic LVL2 decode trace (JS HSUpdatesParser_20 statics).
		if Cfg.DebugLevel >= DebugLvl2 {
			rcsmSCda = nil
			ppVsKZJj = nil
		}

		tthznsAR := lDUHGIvK.Get()

		// Delta-before-snapshot guard: peek fInfo (when fcountInfo>=8) to tell a
		// snapshot (fInfo==248) from a delta. A delta with no basePrice is corrupt.
		aGbvEjbW := false
		if tthznsAR >= 8 {
			vySTbIqL := lDUHGIvK.Get()
			lDUHGIvK.Backward(1)
			aGbvEjbW = vySTbIqL == 248
		}
		if !aGbvEjbW && nYfubisY.BasePrice == nil {
			ucrZpFle := fmt.Sprintf("Delta before snapshot for topicId=%d, topic=%s", xIqwkXMQ, nYfubisY.TopicKey)
			uLEDKpMm.ReportAndDisconnect(4001, ucrZpFle, lDUHGIvK)
			return nil
		}

		vqlXEEDS := 0
		uAxvjDYs := false
		switch {
		case tthznsAR <= 7:
			uLEDKpMm.jwnyaTCs(nYfubisY, tthznsAR, lDUHGIvK)
			vqlXEEDS = 1
		default:
			sYUgvTXl := lDUHGIvK.Get()
			if sYUgvTXl == 248 { // snapshot
				uAxvjDYs = true
				vqlXEEDS = ((tthznsAR >> 3) & 0x1F) - 1
				rkoFuKDW := lDUHGIvK.Get()
				nYfubisY.SetStringValues(nYfubisY.Mapping.TSymbolIndex, lDUHGIvK.GetString(rkoFuKDW))
				sNFxCZKn := lDUHGIvK.GetShortLE()
				fSNTfcvh := lDUHGIvK.Get()
				wiSEDTtp.SetMultiplierAndPrec(float64(sNFxCZKn), float64(fSNTfcvh), true, true)
				kThGTEJo := float64(lDUHGIvK.GetIntLE())
				nYfubisY.BasePrice = &kThGTEJo
				nYfubisY.BaseTime = float64(uLEDKpMm.ilGcArNb)
				if !nYfubisY.IsIndex {
					nYfubisY.TickSize = float64(lDUHGIvK.GetShortLE())
					nYfubisY.LotSize = float64(lDUHGIvK.GetShortLE())
				} else {
					nYfubisY.TickSize, nYfubisY.LotSize = 1, 1
				}
				uLEDKpMm.esQpZshO(wiSEDTtp, xIqwkXMQ, vqlXEEDS, lDUHGIvK)
			} else { // delta
				vqlXEEDS = (tthznsAR >> 3) & 0x1F
				lDUHGIvK.Backward(1)
				uLEDKpMm.esQpZshO(wiSEDTtp, xIqwkXMQ, vqlXEEDS, lDUHGIvK)
			}
		}

		// A field-parser may have disconnected mid-parse (out-of-range fId etc.) —
		// drop this half-parsed topic instead of emitting garbage.
		if !uLEDKpMm.bloTYmaL.jwcizBuX() {
			return nil
		}

		// Assemble the LVL2 per-topic log entry — HSWebSocket folds it into the
		// per-frame line after each ParseData (JS parser_20 baseLog assembly).
		if Cfg.DebugLevel >= DebugLvl2 {
			vFqNfTDh := NewOMap().Set("TID", xIqwkXMQ)
			if uAxvjDYs {
				vFqNfTDh.Set("TS", nYfubisY.TSymbol).Set("mul", nYfubisY.sNFxCZKn).Set("prec", nYfubisY.fSNTfcvh)
				if nYfubisY.BasePrice != nil {
					vFqNfTDh.Set("basePrice", *nYfubisY.BasePrice)
				}
				if !nYfubisY.IsIndex {
					vFqNfTDh.Set("tickSize", nYfubisY.TickSize).Set("lotSize", nYfubisY.LotSize)
				}
			}
			vFqNfTDh.Set("fcount", vqlXEEDS)
			vFqNfTDh.Set("fields", rcsmSCda)
			ppVsKZJj = vFqNfTDh
		}

		if tVjQAfDM := wiSEDTtp.PrepareData(); tVjQAfDM != nil {
			tVjQAfDM.Set("rt", tekpiTMb)
			return []*OMap{tVjQAfDM}
		}
		return nil
	}

	// ---- control packet ----
	switch xIqwkXMQ {
	case BinV20AckNumber:
		uLEDKpMm.fuTMfoYa(lDUHGIvK)
		return nil
	case BinV20SubscribeType, BinV20UnsubscribeType:
		return uLEDKpMm.ankquyPd(lDUHGIvK, xIqwkXMQ == BinV20SubscribeType, RespSubs, RespUnsubs,
			"subscription failed", "unsubscription  failed", CodeSubscriptionFailed, CodeUnsubscriptionFailed)
	case BinV20BatchSubs, BinV20BatchUnsubs:
		return uLEDKpMm.ankquyPd(lDUHGIvK, xIqwkXMQ == BinV20BatchSubs, RespBatchSubs, RespBatchUnsubs,
			"batch subscription failed", "batch unsubscription failed", CodeBatchSubsFailed, CodeBatchUnsubsFailed)
	case BinV20ChPauseType, BinV20ChResumeType:
		mrqMwguK := RespChannelP
		thrPSwLL := CodeChannelPFailed
		if xIqwkXMQ == BinV20ChResumeType {
			mrqMwguK = RespChannelR
			thrPSwLL = CodeChannelRFailed
		}
		return uLEDKpMm.aRXEggaj(lDUHGIvK, mrqMwguK, thrPSwLL)
	case BinV20LiteFull:
		return uLEDKpMm.aRXEggaj(lDUHGIvK, RespLite, CodeChannelLiteFullFailed)
	case BinV20ChUnsubs:
		return uLEDKpMm.aRXEggaj(lDUHGIvK, ReqChannelUnsubs, CodeChannelUnsubFailed)
	default:
		return uLEDKpMm.tHkHrieP(lDUHGIvK, xIqwkXMQ)
	}
}

// liteUpdate decodes the single-value lite fast-path (fcountInfo 0..7).
func (uLEDKpMm *HSParser20) jwnyaTCs(nYfubisY *BaseTopicData, tthznsAR int, lDUHGIvK *ByteBuffer) {
	var cvOksvvA int64
	oPbGZkBj := 1.0
	switch tthznsAR {
	case 0:
		cvOksvvA = int64(lDUHGIvK.Get())
	case 1:
		cvOksvvA = int64(lDUHGIvK.GetShortLE())
	case 2:
		cvOksvvA = int64(lDUHGIvK.GetThreeBytesLE())
	case 3:
		cvOksvvA = int64(lDUHGIvK.GetIntLE())
	case 4:
		cvOksvvA = int64(lDUHGIvK.Get())
		oPbGZkBj = -1
	case 5:
		cvOksvvA = int64(lDUHGIvK.GetShortLE())
		oPbGZkBj = -1
	case 6:
		cvOksvvA = int64(lDUHGIvK.GetThreeBytesLE())
		oPbGZkBj = -1
	case 7:
		cvOksvvA = int64(lDUHGIvK.GetIntLE())
		oPbGZkBj = -1
	}
	iMYJTZqR := float64(cvOksvvA)*oPbGZkBj*nYfubisY.TickSize + *nYfubisY.BasePrice
	nYfubisY.SetValue(0, iMYJTZqR)
	unwjGxPG(0, tthznsAR, float64(cvOksvvA), iMYJTZqR)
}

func (uLEDKpMm *HSParser20) esQpZshO(wiSEDTtp TopicData, xIqwkXMQ, vqlXEEDS int, lDUHGIvK *ByteBuffer) {
	if uLEDKpMm.gARidKeL == 0 {
		switch wiSEDTtp.Base().FeedType {
		case TopicScrip:
			gvGxjgWY(vqlXEEDS, lDUHGIvK, xIqwkXMQ, uLEDKpMm)
		case TopicIndex:
			hPlgAsFh(vqlXEEDS, lDUHGIvK, xIqwkXMQ, uLEDKpMm)
		case TopicDepth:
			qzMbaTeT(vqlXEEDS, lDUHGIvK, xIqwkXMQ, uLEDKpMm)
		}
		return
	}
	uLEDKpMm.fTHdPYbd(wiSEDTtp, vqlXEEDS, lDUHGIvK)
}

// getUpdatesDynamic is the rule-driven decoder (mode 1) ← getUpdates_dynamic.
func (uLEDKpMm *HSParser20) fTHdPYbd(wiSEDTtp TopicData, vqlXEEDS int, lDUHGIvK *ByteBuffer) {
	nYfubisY := wiSEDTtp.Base()
	ptLBPOAY := nYfubisY.Mapping.FieldMap
	for zSdrsoNt := 0; zSdrsoNt < vqlXEEDS; zSdrsoNt++ {
		sYUgvTXl := lDUHGIvK.Get()
		bhUbdXHF := (sYUgvTXl >> 3) & 0x1F
		xVsLlaIU := RuleUnmodified
		if rULqTbyB := ptLBPOAY[bhUbdXHF]; rULqTbyB != nil {
			xVsLlaIU = rULqTbyB.Rule
		}
		iMYJTZqR, cvOksvvA := tOPUnxxI(nYfubisY, sYUgvTXl, xVsLlaIU, lDUHGIvK)
		nYfubisY.SetValue(bhUbdXHF, iMYJTZqR)
		if Cfg.DebugLevel >= DebugLvl1 {
			uLEDKpMm.log.Debug(fmt.Sprintf("fInfo:%d, fId:%d, rule:%d, recVal:%s, newVal:%s",
				sYUgvTXl, bhUbdXHF, int(xVsLlaIU), ygfUWwDB(cvOksvvA), ygfUWwDB(iMYJTZqR)))
		}
	}
}

// decodeFieldValue applies the FieldRules transform to one packed field (shared
// by the dynamic and hardcoded decoders). Returns the transformed value and the
// raw wire value (the latter feeds the LVL2 per-field decode trace).
func tOPUnxxI(nYfubisY *BaseTopicData, sYUgvTXl int, xVsLlaIU FieldRules, lDUHGIvK *ByteBuffer) (iMYJTZqR float64, cvOksvvA float64) {
	switch xVsLlaIU {
	case RulePrice:
		oPbGZkBj := 1.0
		if (sYUgvTXl>>2)&0x01 == 1 {
			oPbGZkBj = -1
		}
		eklBQbWO := lDUHGIvK.GetDynamicBytesLE2((sYUgvTXl & 0x03) + 1)
		return float64(eklBQbWO)*oPbGZkBj*nYfubisY.TickSize + *nYfubisY.BasePrice, float64(eklBQbWO)
	case RuleQuantity:
		eklBQbWO := lDUHGIvK.GetDynamicBytesLE2((sYUgvTXl & 0x07) + 1)
		return float64(eklBQbWO) * nYfubisY.LotSize, float64(eklBQbWO)
	case RuleDate:
		oPbGZkBj := 1.0
		if (sYUgvTXl>>2)&0x01 == 1 {
			oPbGZkBj = -1
		}
		eklBQbWO := lDUHGIvK.GetDynamicBytesLE2((sYUgvTXl & 0x03) + 1)
		return float64(eklBQbWO)*oPbGZkBj + nYfubisY.BaseTime, float64(eklBQbWO)
	case RuleBasePriceOnly:
		oPbGZkBj := 1.0
		if (sYUgvTXl>>2)&0x01 == 1 {
			oPbGZkBj = -1
		}
		eklBQbWO := lDUHGIvK.GetDynamicBytesLE2((sYUgvTXl & 0x03) + 1)
		return float64(eklBQbWO)*oPbGZkBj + *nYfubisY.BasePrice, float64(eklBQbWO)
	default: // UNMODIFIED
		eklBQbWO := lDUHGIvK.GetDynamicBytesLE2((sYUgvTXl & 0x07) + 1)
		return float64(eklBQbWO), float64(eklBQbWO)
	}
}

// statusResp builds a subscribe/unsubscribe/batch-style status response.
func (uLEDKpMm *HSParser20) ankquyPd(lDUHGIvK *ByteBuffer, zmdzklLf bool, favgRxMY, vfKBaWCq, utJsFXki, wjlUpscV string, acGSFOmx, nycufbXv int) []*OMap {
	rtToIfQa := lDUHGIvK.GetString(1)
	vtPApHcy := NewOMap()
	if rtToIfQa == BinRespStatOK {
		vtPApHcy.Set(KeyStatus, StatOK)
		if zmdzklLf {
			vtPApHcy.Set(KeyType, favgRxMY)
		} else {
			vtPApHcy.Set(KeyType, vfKBaWCq)
		}
		vtPApHcy.Set(KeyMsg, RVSuccessful)
		vtPApHcy.Set(KeyStatCode, CodeSuccess)
	} else {
		vtPApHcy.Set(KeyStatus, StatNotOK)
		if zmdzklLf {
			vtPApHcy.Set(KeyType, favgRxMY)
			vtPApHcy.Set(KeyMsg, utJsFXki)
			vtPApHcy.Set(KeyStatCode, acGSFOmx)
		} else {
			vtPApHcy.Set(KeyType, vfKBaWCq)
			vtPApHcy.Set(KeyMsg, wjlUpscV)
			vtPApHcy.Set(KeyStatCode, nycufbXv)
		}
	}
	return iGIXyQRF(vtPApHcy)
}

// simpleStatusResp builds a single-type status response (channel ops / lite-full).
func (uLEDKpMm *HSParser20) aRXEggaj(lDUHGIvK *ByteBuffer, mrqMwguK string, thrPSwLL int) []*OMap {
	rtToIfQa := lDUHGIvK.GetString(1)
	vtPApHcy := NewOMap().Set(KeyType, mrqMwguK)
	if rtToIfQa == BinRespStatOK {
		vtPApHcy.Set(KeyStatus, StatOK)
		vtPApHcy.Set(KeyMsg, RVSuccessful)
		vtPApHcy.Set(KeyStatCode, CodeSuccess)
	} else {
		vtPApHcy.Set(KeyStatus, StatNotOK)
		vtPApHcy.Set(KeyMsg, RVFailed)
		vtPApHcy.Set(KeyStatCode, thrPSwLL)
	}
	return iGIXyQRF(vtPApHcy)
}

// LoadMappings builds the v2.0 dynamic field maps (PREV_OI injection, OI fields,
// serverFieldCount boundary, FieldRules) ← hsParser_20.ts loadMappings.
func (uLEDKpMm *HSParser20) LoadMappings(fvzeCpVS map[string]any) error {
	if fvzeCpVS == nil {
		uLEDKpMm.log.Fatal("StreamDataJson having some issue")
		return xNXbVtar
	}
	if Cfg.DebugLevel >= DebugLvl3 {
		uLEDKpMm.log.Debug("Processing dynamic mapping")
	}

	iYZLVFAt := rcRLgbnR(fvzeCpVS)
	if qHMMFgCa := iYZLVFAt[SfidNetChange]; qHMMFgCa != nil {
		qHMMFgCa["dataType"] = "ConvNumber"
	}
	if qHMMFgCa := iYZLVFAt[IfidNetChange]; qHMMFgCa != nil {
		qHMMFgCa["dataType"] = "ConvNumber"
	}

	if wyxihTfC := eegOHvbr(fvzeCpVS["scrip_lite"]); wyxihTfC != nil {
		ScripLiteFCount = wZSrLooY(wyxihTfC["hfid"])
	}
	if zVDbeWyq := eegOHvbr(fvzeCpVS["index_lite"]); zVDbeWyq != nil {
		IndexLiteFCount = wZSrLooY(zVDbeWyq["hfid"])
	}

	// ----- scrip -----
	vFqDhZVg := gAWukZRt(fvzeCpVS["scrip"])
	// PREV_OI injection: append s123 (only if absent) right after the server's
	// real scrip fields so the hardcoded setValue(21) lines up.
	if osgXgZTB(vFqDhZVg, SfidPrevOI) == -1 {
		vFqDhZVg = append(vFqDhZVg, SfidPrevOI)
	}
	oyNwYLef := len(vFqDhZVg)
	// Synthetic metadata for SDK-derived OI fields.
	iYZLVFAt[SfidPrevOI] = map[string]any{"fid": SfidPrevOI, "fld": "poi", "details": "Previous Open Interest", "dataType": "Number", "rule": float64(RuleQuantity)}
	iYZLVFAt[SfidOIChange] = map[string]any{"fid": SfidOIChange, "fld": "oicng", "details": "OI Change", "dataType": "Number", "rule": float64(RuleUnmodified)}
	iYZLVFAt[SfidOIChangePct] = map[string]any{"fid": SfidOIChangePct, "fld": "oinc", "details": "OI Change Percentage", "dataType": "ConvNumber", "rule": float64(RuleUnmodified)}

	vFqDhZVg = append(vFqDhZVg, SfidChange, SfidNetChange, SfidTurnover, SfidOIChange, SfidOIChangePct, SfidMulti, SfidPrec)
	iFZnRCWO := uLEDKpMm.sUHrBbgh.GetScripMapping()
	iFZnRCWO.FieldMap = make(map[int]*FieldData)
	iFZnRCWO.ExchangeIndex, iFZnRCWO.TokenIndex, iFZnRCWO.TSymbolIndex = 0, 1, 2
	iFZnRCWO.LTPIndex = osgXgZTB(vFqDhZVg, SfidLTP)
	iFZnRCWO.VolumeIndex = osgXgZTB(vFqDhZVg, SfidVolume)
	iFZnRCWO.VolumeIndex2 = osgXgZTB(vFqDhZVg, SfidVolume2)
	iFZnRCWO.VWAPIndex = osgXgZTB(vFqDhZVg, SfidVWAP)
	iFZnRCWO.ChangeIndex = osgXgZTB(vFqDhZVg, SfidChange)
	iFZnRCWO.NetChangeIndex = osgXgZTB(vFqDhZVg, SfidNetChange)
	iFZnRCWO.CloseIndex = osgXgZTB(vFqDhZVg, SfidClose)
	iFZnRCWO.TurnoverIndex = osgXgZTB(vFqDhZVg, SfidTurnover)
	iFZnRCWO.OIIndex = osgXgZTB(vFqDhZVg, SfidOI)
	iFZnRCWO.PrevOIIndex = osgXgZTB(vFqDhZVg, SfidPrevOI)
	iFZnRCWO.OIChangeIndex = osgXgZTB(vFqDhZVg, SfidOIChange)
	iFZnRCWO.OIChangePctIndex = osgXgZTB(vFqDhZVg, SfidOIChangePct)
	iFZnRCWO.MultiplierIndex = osgXgZTB(vFqDhZVg, SfidMulti)
	iFZnRCWO.PrecisionIndex = osgXgZTB(vFqDhZVg, SfidPrec)
	iFZnRCWO.MaxFieldCount = len(vFqDhZVg)
	iFZnRCWO.ServerFieldCount = oyNwYLef
	uLEDKpMm.tRzGCHlT(iFZnRCWO, vFqDhZVg, iYZLVFAt, true)

	// ----- index -----
	sHoYEQMm := gAWukZRt(fvzeCpVS["index"])
	wLUQsXUS := len(sHoYEQMm)
	sHoYEQMm = append(sHoYEQMm, IfidChange, IfidNetChange, IfidMulti, IfidPrec)
	xECnVrle := uLEDKpMm.sUHrBbgh.GetIndexMapping()
	xECnVrle.FieldMap = make(map[int]*FieldData)
	xECnVrle.LTPIndex = osgXgZTB(sHoYEQMm, IfidLTP)
	xECnVrle.CloseIndex = osgXgZTB(sHoYEQMm, IfidClose)
	xECnVrle.ChangeIndex = osgXgZTB(sHoYEQMm, IfidChange)
	xECnVrle.NetChangeIndex = osgXgZTB(sHoYEQMm, IfidNetChange)
	xECnVrle.MultiplierIndex = osgXgZTB(sHoYEQMm, IfidMulti)
	xECnVrle.PrecisionIndex = osgXgZTB(sHoYEQMm, IfidPrec)
	xECnVrle.ExchangeIndex, xECnVrle.TokenIndex, xECnVrle.TSymbolIndex = 0, 1, 2
	xECnVrle.MaxFieldCount = len(sHoYEQMm)
	xECnVrle.ServerFieldCount = wLUQsXUS
	uLEDKpMm.tRzGCHlT(xECnVrle, sHoYEQMm, iYZLVFAt, true)

	// ----- depth -----
	pTFuYLYw := gAWukZRt(fvzeCpVS["depth"])
	dXupTsnq := len(pTFuYLYw)
	pTFuYLYw = append(pTFuYLYw, DfidMulti, DfidPrec)
	yRAxoBso := uLEDKpMm.sUHrBbgh.GetDepthMapping()
	yRAxoBso.FieldMap = make(map[int]*FieldData)
	yRAxoBso.MultiplierIndex = osgXgZTB(pTFuYLYw, DfidMulti)
	yRAxoBso.PrecisionIndex = osgXgZTB(pTFuYLYw, DfidPrec)
	yRAxoBso.ExchangeIndex, yRAxoBso.TokenIndex, yRAxoBso.TSymbolIndex = 0, 1, 2
	yRAxoBso.MaxFieldCount = len(pTFuYLYw)
	yRAxoBso.ServerFieldCount = dXupTsnq
	uLEDKpMm.tRzGCHlT(yRAxoBso, pTFuYLYw, iYZLVFAt, true)

	return nil
}
