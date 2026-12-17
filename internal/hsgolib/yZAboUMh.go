// hsparser15.go ← hsParser_15.ts : v1.5 data parsing + dynamic mapping loader.
package hsgolib

// HSParser15 parses the v1.5 protocol.
type HSParser15 struct {
	etuxHFyo
}

func yNpzfpjR(bloTYmaL cTzBMUsJ, stYKGtwM *MappingHandler, zxzHzcHr, utTqEgPR int) *HSParser15 {
	uLEDKpMm := &HSParser15{cHjqARSs(bloTYmaL, stYKGtwM, NewBinRequest15(), zxzHzcHr, utTqEgPR, PingRequest)}
	if Cfg.DebugLevel >= DebugLvl1 {
		uLEDKpMm.log.DebugWithHashCode("constructor", bloTYmaL.yqayZohx())
	}
	return uLEDKpMm
}

func (uLEDKpMm *HSParser15) ParseData(kaeNuigT int, lDUHGIvK *ByteBuffer, tekpiTMb int64) []*OMap {
	if kaeNuigT == BinDataType {
		uLEDKpMm.fuTMfoYa(lDUHGIvK)

		var vDEsQimE []*OMap
		hXgKQrxM := lDUHGIvK.GetShort()
		if Cfg.DebugLevel >= DebugLvl1 {
			uLEDKpMm.log.Debug("scripCount: " + eyvqJxhv(hXgKQrxM))
		}
		for kaJKiDEU := 0; kaJKiDEU < hXgKQrxM; kaJKiDEU++ {
			fvhBWzsn := lDUHGIvK.Get()
			if Cfg.DebugLevel >= DebugLvl1 {
				uLEDKpMm.log.Debug("DataResType:" + eyvqJxhv(fvhBWzsn))
			}
			switch fvhBWzsn {
			case RespTypeSnap:
				if Cfg.DebugLevel >= DebugLvl1 {
					uLEDKpMm.log.Debug("Snapshot")
				}
				xIqwkXMQ := lDUHGIvK.GetShort()
				niLORWLW := lDUHGIvK.Get()
				jkBDnLpl := lDUHGIvK.GetString(niLORWLW)
				if Cfg.DebugLevel >= DebugLvl1 {
					uLEDKpMm.log.Debug("topicId:" + eyvqJxhv(xIqwkXMQ))
					uLEDKpMm.log.Debug("TopicNameLen:" + eyvqJxhv(niLORWLW))
					uLEDKpMm.log.Debug("TopicName:" + jkBDnLpl)
				}
				wiSEDTtp := uLEDKpMm.NewTopicData(jkBDnLpl)
				if wiSEDTtp == nil {
					uLEDKpMm.log.Fatal("Invalid topic feed type !")
					continue
				}
				uLEDKpMm.SetTopic(xIqwkXMQ, wiSEDTtp)

				vqlXEEDS := lDUHGIvK.Get()
				if Cfg.DebugLevel >= DebugLvl1 {
					uLEDKpMm.log.Debug("IntFieldCount:" + eyvqJxhv(vqlXEEDS))
				}
				for zSdrsoNt := 0; zSdrsoNt < vqlXEEDS; zSdrsoNt++ {
					cvOksvvA := lDUHGIvK.GetInt()
					if Cfg.DebugLevel >= DebugLvl1 {
						uLEDKpMm.log.Debug(eyvqJxhv(zSdrsoNt) + ":" + eyvqJxhv(cvOksvvA))
					}
					wiSEDTtp.SetValue(zSdrsoNt, float64(cvOksvvA))
				}
				lDUHGIvK.Forward(2) // string dataLen
				nuEubjGI := lDUHGIvK.GetShort()
				pRTZFJec := lDUHGIvK.Get()
				if Cfg.DebugLevel >= DebugLvl1 {
					uLEDKpMm.log.Debug("Multiplier:" + eyvqJxhv(nuEubjGI))
					uLEDKpMm.log.Debug("Precision:" + eyvqJxhv(pRTZFJec))
				}
				wiSEDTtp.SetMultiplierAndPrec(float64(nuEubjGI), float64(pRTZFJec), true, true)

				for zSdrsoNt := 0; zSdrsoNt < 3; zSdrsoNt++ {
					sAcnmoon := lDUHGIvK.Get()
					nRYqgJAl := lDUHGIvK.GetString(sAcnmoon)
					if Cfg.DebugLevel >= DebugLvl1 {
						uLEDKpMm.log.Debug(eyvqJxhv(zSdrsoNt) + ":" + nRYqgJAl)
					}
					wiSEDTtp.SetStringValues(zSdrsoNt, nRYqgJAl)
				}

				if tVjQAfDM := wiSEDTtp.PrepareData(); tVjQAfDM != nil {
					tVjQAfDM.Set("rt", tekpiTMb)
					vDEsQimE = append(vDEsQimE, tVjQAfDM)
				}

			case RespTypeUpdate, RespTypeLite:
				if Cfg.DebugLevel >= DebugLvl1 {
					if fvhBWzsn == RespTypeUpdate {
						uLEDKpMm.log.Debug("Update")
					} else {
						uLEDKpMm.log.Debug("Lite")
					}
				}
				xIqwkXMQ := lDUHGIvK.GetShort()
				if Cfg.DebugLevel >= DebugLvl1 {
					uLEDKpMm.log.Debug("TopicId:" + eyvqJxhv(xIqwkXMQ))
				}
				wiSEDTtp := uLEDKpMm.GetTopic(xIqwkXMQ)
				if wiSEDTtp == nil {
					uLEDKpMm.log.Error("Topic Not Available in TopicList")
					return nil
				}
				var vqlXEEDS int
				if fvhBWzsn != RespTypeLite {
					vqlXEEDS = lDUHGIvK.Get()
				} else {
					vqlXEEDS = wiSEDTtp.Base().LiteFCount
				}
				if Cfg.DebugLevel >= DebugLvl1 {
					uLEDKpMm.log.Debug("IntFieldCount:" + eyvqJxhv(vqlXEEDS))
				}
				for zSdrsoNt := 0; zSdrsoNt < vqlXEEDS; zSdrsoNt++ {
					pBCevunJ := lDUHGIvK.GetInt()
					if Cfg.DebugLevel >= DebugLvl1 {
						uLEDKpMm.log.Debug(eyvqJxhv(zSdrsoNt) + ":" + eyvqJxhv(pBCevunJ))
					}
					wiSEDTtp.SetValue(zSdrsoNt, float64(pBCevunJ))
				}
				if tVjQAfDM := wiSEDTtp.PrepareData(); tVjQAfDM != nil {
					tVjQAfDM.Set("rt", tekpiTMb)
					vDEsQimE = append(vDEsQimE, tVjQAfDM)
				}

			default:
				uLEDKpMm.log.Fatal("Invalid ResponseType:" + eyvqJxhv(fvhBWzsn))
			}
		}
		if len(vDEsQimE) > 0 {
			return vDEsQimE
		}
		return nil
	}

	if kaeNuigT == BinLiteFull {
		rtToIfQa := uLEDKpMm.qhBwsmen(lDUHGIvK)
		vtPApHcy := NewOMap()
		if rtToIfQa == BinRespStatOK {
			vtPApHcy.Set(KeyStatus, StatOK)
			vtPApHcy.Set(KeyType, RespLite)
			vtPApHcy.Set(KeyMsg, RVSuccessful)
			vtPApHcy.Set(KeyStatCode, CodeSuccess)
		} else {
			vtPApHcy.Set(KeyStatus, StatNotOK)
			vtPApHcy.Set(KeyType, RespLite)
			vtPApHcy.Set(KeyMsg, RVFailed)
			vtPApHcy.Set(KeyStatCode, 12001)
		}
		return iGIXyQRF(vtPApHcy)
	}

	return uLEDKpMm.tHkHrieP(lDUHGIvK, kaeNuigT)
}

// LoadMappings builds the v1.5 dynamic field maps from the server stream JSON.
func (uLEDKpMm *HSParser15) LoadMappings(fvzeCpVS map[string]any) error {
	if fvzeCpVS == nil {
		uLEDKpMm.log.Fatal("StreamDataJson having some issue")
		return xNXbVtar
	}
	if Cfg.DebugLevel >= DebugLvl1 {
		uLEDKpMm.log.Debug("Processing dynamic mapping")
	}

	iYZLVFAt := rcRLgbnR(fvzeCpVS)
	// Hack: NetChange dataType forced to ConvNumber (scrip + index).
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
	vFqDhZVg := append(gAWukZRt(fvzeCpVS["scrip"]),
		SfidChange, SfidNetChange, SfidTurnover, SfidMulti, SfidPrec)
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
	iFZnRCWO.MultiplierIndex = osgXgZTB(vFqDhZVg, SfidMulti)
	iFZnRCWO.PrecisionIndex = osgXgZTB(vFqDhZVg, SfidPrec)
	iFZnRCWO.MaxFieldCount = len(vFqDhZVg)
	uLEDKpMm.tRzGCHlT(iFZnRCWO, vFqDhZVg, iYZLVFAt, false)

	// ----- index -----
	sHoYEQMm := append(gAWukZRt(fvzeCpVS["index"]),
		IfidChange, IfidNetChange, IfidMulti, IfidPrec)
	xECnVrle := uLEDKpMm.sUHrBbgh.GetIndexMapping()
	xECnVrle.FieldMap = make(map[int]*FieldData)
	xECnVrle.ExchangeIndex, xECnVrle.TokenIndex, xECnVrle.TSymbolIndex = 0, 1, 2
	xECnVrle.LTPIndex = osgXgZTB(sHoYEQMm, IfidLTP)
	xECnVrle.CloseIndex = osgXgZTB(sHoYEQMm, IfidClose)
	xECnVrle.ChangeIndex = osgXgZTB(sHoYEQMm, IfidChange)
	xECnVrle.NetChangeIndex = osgXgZTB(sHoYEQMm, IfidNetChange)
	xECnVrle.MultiplierIndex = osgXgZTB(sHoYEQMm, IfidMulti)
	xECnVrle.PrecisionIndex = osgXgZTB(sHoYEQMm, IfidPrec)
	xECnVrle.MaxFieldCount = len(sHoYEQMm)
	uLEDKpMm.tRzGCHlT(xECnVrle, sHoYEQMm, iYZLVFAt, false)

	// ----- depth -----
	pTFuYLYw := append(gAWukZRt(fvzeCpVS["depth"]), DfidMulti, DfidPrec)
	yRAxoBso := uLEDKpMm.sUHrBbgh.GetDepthMapping()
	yRAxoBso.FieldMap = make(map[int]*FieldData)
	yRAxoBso.ExchangeIndex, yRAxoBso.TokenIndex, yRAxoBso.TSymbolIndex = 0, 1, 2
	yRAxoBso.MultiplierIndex = osgXgZTB(pTFuYLYw, DfidMulti)
	yRAxoBso.PrecisionIndex = osgXgZTB(pTFuYLYw, DfidPrec)
	yRAxoBso.MaxFieldCount = len(pTFuYLYw)
	uLEDKpMm.tRzGCHlT(yRAxoBso, pTFuYLYw, iYZLVFAt, false)

	return nil
}

// fillFieldMap populates m.FieldMap from the ordered fid list. withRule attaches
// the FieldRules (v2.0); v1.5 leaves them UNMODIFIED.
func (uLEDKpMm *etuxHFyo) tRzGCHlT(zCUwlrEH *Mapping, ozLnRxPD []any, iYZLVFAt map[string]map[string]any, ibEjePVE bool) {
	for zSdrsoNt, mwMnKrXn := range ozLnRxPD {
		yxmBkwAg, _ := mwMnKrXn.(string)
		rULqTbyB := iYZLVFAt[yxmBkwAg]
		if rULqTbyB == nil {
			zCUwlrEH.FieldMap[zSdrsoNt] = NewFieldData(zSdrsoNt, yxmBkwAg, FieldTypeString, "", RuleUnmodified)
			continue
		}
		// v1.0/1.5: LONG iff isLong. v2.0 (withRule): LONG iff size==8 || isLong.
		pGjdYsZW := false
		if nYfubisY, zmdzklLf := rULqTbyB["isLong"].(bool); zmdzklLf && nYfubisY {
			pGjdYsZW = true
		}
		if ibEjePVE {
			if uvWfLxjO, zmdzklLf := rULqTbyB["size"].(float64); zmdzklLf && uvWfLxjO == 8 {
				pGjdYsZW = true
			}
		}
		var gUNuZMdX FieldTypes
		if pGjdYsZW {
			gUNuZMdX = FieldTypeLong
		} else {
			gUNuZMdX = uLEDKpMm.egVdYegD(jZJLzdME(rULqTbyB["dataType"]))
		}
		xVsLlaIU := RuleUnmodified
		if ibEjePVE {
			xVsLlaIU = FieldRules(wZSrLooY(rULqTbyB["rule"]))
		}
		zCUwlrEH.FieldMap[zSdrsoNt] = NewFieldData(zSdrsoNt, jZJLzdME(rULqTbyB["fld"]), gUNuZMdX, jZJLzdME(rULqTbyB["details"]), xVsLlaIU)
	}
}

func rcRLgbnR(fvzeCpVS map[string]any) map[string]map[string]any {
	gzhmxKOx := make(map[string]map[string]any)
	for _, qHMMFgCa := range gAWukZRt(fvzeCpVS["fields"]) {
		if qwzImNwE := eegOHvbr(qHMMFgCa); qwzImNwE != nil {
			gzhmxKOx[jZJLzdME(qwzImNwE["fid"])] = qwzImNwE
		}
	}
	return gzhmxKOx
}

func jZJLzdME(jfPWiwuL any) string {
	if kaJKiDEU, zmdzklLf := jfPWiwuL.(string); zmdzklLf {
		return kaJKiDEU
	}
	return ""
}
