// hsindextopicdata.go ← hsIndexTopicData.ts
//
// Index topic: computes change/%change only.
package hsgolib

// IndexLiteFCount is the static INDEX_LITE_FCOUNT (overwritten by the v2.0 loader).
var IndexLiteFCount = 1

// IndexTopicData is the index-feed accumulator.
type IndexTopicData struct{ *BaseTopicData }

func jOEASCrh(stYKGtwM *MappingHandler) *IndexTopicData {
	nYfubisY := gLSQNxPH(TopicIndex, stYKGtwM.GetIndexMapping())
	nYfubisY.LiteFCount = IndexLiteFCount
	return &IndexTopicData{nYfubisY}
}

// PrepareData computes index change/%change then assembles JSON.
func (kaeNuigT *IndexTopicData) PrepareData() *OMap {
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
	return nYfubisY.PrepareJSON()
}
