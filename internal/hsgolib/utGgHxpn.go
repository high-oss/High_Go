// hsparser10.go ← hsParser_10.ts : v1.0 data parsing (fixed positional layout, BE).
package hsgolib

// HSParser10 parses the v1.0 protocol.
type HSParser10 struct {
	etuxHFyo
}

func yzgaVvtD(bloTYmaL cTzBMUsJ, stYKGtwM *MappingHandler, zxzHzcHr, utTqEgPR int) *HSParser10 {
	uLEDKpMm := &HSParser10{cHjqARSs(bloTYmaL, stYKGtwM, NewBinRequest(), zxzHzcHr, utTqEgPR, PingRequest)}
	if Cfg.DebugLevel >= DebugLvl1 {
		uLEDKpMm.log.DebugWithHashCode("constructor", bloTYmaL.yqayZohx())
	}
	return uLEDKpMm
}

// LoadMappings for v1.0 loads the hardcoded default mappings (arg ignored).
func (uLEDKpMm *HSParser10) LoadMappings(_ map[string]any) error {
	uLEDKpMm.sUHrBbgh.LoadDefaultMappings()
	return nil
}

func (uLEDKpMm *HSParser10) ParseData(kaeNuigT int, lDUHGIvK *ByteBuffer, tekpiTMb int64) []*OMap {
	if kaeNuigT != BinDataType {
		return uLEDKpMm.tHkHrieP(lDUHGIvK, kaeNuigT)
	}

	uLEDKpMm.fuTMfoYa(lDUHGIvK)

	var vDEsQimE []*OMap
	hXgKQrxM := lDUHGIvK.GetShort()
	for kaJKiDEU := 0; kaJKiDEU < hXgKQrxM; kaJKiDEU++ {
		_ = lDUHGIvK.GetShort() // currPacketSize (read to advance; JS computes endPos but never seeks)
		fvhBWzsn := lDUHGIvK.Get()
		if Cfg.DebugLevel >= DebugLvl1 {
			uLEDKpMm.log.Debug("DataResType:" + eyvqJxhv(fvhBWzsn))
		}

		switch fvhBWzsn {
		case RespTypeSnap:
			if Cfg.DebugLevel >= DebugLvl1 {
				uLEDKpMm.log.Debug("Snapshot")
			}
			xIqwkXMQ := lDUHGIvK.GetInt()
			niLORWLW := lDUHGIvK.Get()
			jkBDnLpl := lDUHGIvK.GetString(niLORWLW)
			if Cfg.DebugLevel >= DebugLvl1 {
				uLEDKpMm.log.Debug("TopicId:" + eyvqJxhv(xIqwkXMQ))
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
			wiSEDTtp.SetMultiplierAndPrec(0, 0, false, false)

			vqlXEEDS = lDUHGIvK.Get()
			if Cfg.DebugLevel >= DebugLvl1 {
				uLEDKpMm.log.Debug("StrFieldCount:" + eyvqJxhv(vqlXEEDS))
			}
			for zSdrsoNt := 0; zSdrsoNt < vqlXEEDS; zSdrsoNt++ {
				yxmBkwAg := lDUHGIvK.Get()
				sAcnmoon := lDUHGIvK.Get()
				nRYqgJAl := lDUHGIvK.GetString(sAcnmoon)
				if Cfg.DebugLevel >= DebugLvl1 {
					uLEDKpMm.log.Debug(eyvqJxhv(yxmBkwAg) + ":" + nRYqgJAl)
				}
				wiSEDTtp.SetStringValues(yxmBkwAg, nRYqgJAl)
			}

			if tVjQAfDM := wiSEDTtp.PrepareData(); tVjQAfDM != nil {
				tVjQAfDM.Set("rt", tekpiTMb)
				vDEsQimE = append(vDEsQimE, tVjQAfDM)
			}

		case RespTypeUpdate:
			if Cfg.DebugLevel >= DebugLvl1 {
				uLEDKpMm.log.Debug("Update")
			}
			xIqwkXMQ := lDUHGIvK.GetInt()
			if Cfg.DebugLevel >= DebugLvl1 {
				uLEDKpMm.log.Debug("TopicId:" + eyvqJxhv(xIqwkXMQ))
			}
			wiSEDTtp := uLEDKpMm.GetTopic(xIqwkXMQ)
			if wiSEDTtp == nil {
				uLEDKpMm.log.Fatal("Topic Not Available in TopicList")
				return nil
			}
			vqlXEEDS := lDUHGIvK.Get()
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
