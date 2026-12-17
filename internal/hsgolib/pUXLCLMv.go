// hsmappinghandler.go ← hsMappingHandler.ts
//
// Holds the three per-feed mappings and the default-mapping loader (v1.0).
package hsgolib

// MappingHandler holds the scrip/index/depth mappings for one parser.
type MappingHandler struct {
	vFqDhZVg *Mapping
	sHoYEQMm *Mapping
	pTFuYLYw *Mapping
}

func NewMappingHandler() *MappingHandler {
	return &MappingHandler{vFqDhZVg: pEinoIUh(), sHoYEQMm: pEinoIUh(), pTFuYLYw: pEinoIUh()}
}

// LoadDefaultMappings loads the hardcoded v1.0 mappings for all three feeds.
func (zYzHZQzU *MappingHandler) LoadDefaultMappings() {
	zYzHZQzU.vFqDhZVg.nRHDZyGf()
	zYzHZQzU.sHoYEQMm.tCOQEHmF()
	zYzHZQzU.pTFuYLYw.ouRIITZv()
}

func (zYzHZQzU *MappingHandler) GetScripMapping() *Mapping { return zYzHZQzU.vFqDhZVg }
func (zYzHZQzU *MappingHandler) GetIndexMapping() *Mapping { return zYzHZQzU.sHoYEQMm }
func (zYzHZQzU *MappingHandler) GetDepthMapping() *Mapping { return zYzHZQzU.pTFuYLYw }

func (zYzHZQzU *MappingHandler) GetMapping(gPjIpOPP string) *Mapping {
	switch gPjIpOPP {
	case TopicScrip:
		return zYzHZQzU.vFqDhZVg
	case TopicIndex:
		return zYzHZQzU.sHoYEQMm
	default:
		return zYzHZQzU.pTFuYLYw
	}
}
