// hsscriptopicdata.go ← hsScripTopicData.ts
//
// Scrip topic: computes change/%change, reassembles 64-bit volume, turnover, and
// OI-change/OI-change% from accumulated state before assembling the client JSON.
package hsgolib

// ScripLiteFCount is the static SCRIP_LITE_FCOUNT (overwritten by the v2.0 loader).
var ScripLiteFCount = 1

// ScripTopicData is the scrip-feed accumulator.
type ScripTopicData struct{ *BaseTopicData }

func jgKsjXJF(stYKGtwM *MappingHandler) *ScripTopicData {
	nYfubisY := gLSQNxPH(TopicScrip, stYKGtwM.GetScripMapping())
	nYfubisY.LiteFCount = ScripLiteFCount
	return &ScripTopicData{nYfubisY}
}

// PrepareData computes scrip derived fields then assembles JSON.
func (kaeNuigT *ScripTopicData) PrepareData() *OMap {
	nYfubisY := kaeNuigT.BaseTopicData
	zCUwlrEH := nYfubisY.Mapping

	if nYfubisY.gaojgyOg(zCUwlrEH.LTPIndex) || nYfubisY.gaojgyOg(zCUwlrEH.CloseIndex) {
		if nYfubisY.gfBaOYEz(zCUwlrEH.LTPIndex) && nYfubisY.gfBaOYEz(zCUwlrEH.CloseIndex) {
			wDMNYOfE := nYfubisY.lgVJAMTl(zCUwlrEH.LTPIndex)
			zTXceFgt := nYfubisY.lgVJAMTl(zCUwlrEH.CloseIndex)
			gwoBhlMa := wDMNYOfE - zTXceFgt
			nYfubisY.aZshsCVe(zCUwlrEH.ChangeIndex, gwoBhlMa)
			if zTXceFgt != 0 {
				nYfubisY.aZshsCVe(zCUwlrEH.NetChangeIndex, (gwoBhlMa/zTXceFgt)*(nYfubisY.fikPZccf*nYfubisY.sNFxCZKn*100))
			}
		}
	}

	if zCUwlrEH.VolumeIndex2 != DirtyValue && (nYfubisY.gaojgyOg(zCUwlrEH.VolumeIndex) || nYfubisY.gaojgyOg(zCUwlrEH.VolumeIndex2)) {
		uDznaIRN := nYfubisY.lgVJAMTl(zCUwlrEH.VolumeIndex)
		rmxygbXY := nYfubisY.lgVJAMTl(zCUwlrEH.VolumeIndex2)
		nYfubisY.aZshsCVe(zCUwlrEH.VolumeIndex, float64(IntToLong(int64(rmxygbXY), int64(uDznaIRN))))
		nYfubisY.irxqZVRz(zCUwlrEH.VolumeIndex2, false)
		nYfubisY.irxqZVRz(zCUwlrEH.VolumeIndex, true)
	}

	if nYfubisY.gaojgyOg(zCUwlrEH.VolumeIndex) || nYfubisY.gaojgyOg(zCUwlrEH.VWAPIndex) {
		if nYfubisY.gfBaOYEz(zCUwlrEH.VolumeIndex) && nYfubisY.gfBaOYEz(zCUwlrEH.VWAPIndex) {
			nYfubisY.aZshsCVe(zCUwlrEH.TurnoverIndex, nYfubisY.lgVJAMTl(zCUwlrEH.VolumeIndex)*nYfubisY.lgVJAMTl(zCUwlrEH.VWAPIndex))
		}
	}

	if nYfubisY.gaojgyOg(zCUwlrEH.OIIndex) || nYfubisY.gaojgyOg(zCUwlrEH.PrevOIIndex) {
		if nYfubisY.gfBaOYEz(zCUwlrEH.OIIndex) && nYfubisY.gfBaOYEz(zCUwlrEH.PrevOIIndex) {
			fieHwUDZ := nYfubisY.lgVJAMTl(zCUwlrEH.OIIndex)
			jzWOcPPe := nYfubisY.lgVJAMTl(zCUwlrEH.PrevOIIndex)
			nYfubisY.aZshsCVe(zCUwlrEH.OIChangeIndex, fieHwUDZ-jzWOcPPe)
			if jzWOcPPe != 0 {
				nYfubisY.aZshsCVe(zCUwlrEH.OIChangePctIndex, ((fieHwUDZ-jzWOcPPe)/jzWOcPPe)*(nYfubisY.fikPZccf*nYfubisY.sNFxCZKn*100))
			}
		}
	}

	return nYfubisY.PrepareJSON()
}
