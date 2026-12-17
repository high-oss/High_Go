// hsdepthtopicdata.go ← hsDepthTopicData.ts
//
// Depth topic: no derived fields — straight JSON assembly.
package hsgolib

// DepthTopicData is the depth-feed accumulator.
type DepthTopicData struct{ *BaseTopicData }

func ilfheilN(stYKGtwM *MappingHandler) *DepthTopicData {
	return &DepthTopicData{gLSQNxPH(TopicDepth, stYKGtwM.GetDepthMapping())}
}

// PrepareData assembles the depth JSON (no derived fields).
func (kaeNuigT *DepthTopicData) PrepareData() *OMap { return kaeNuigT.BaseTopicData.PrepareJSON() }
