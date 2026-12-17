// hsbinrequest15.go ← hsBinRequest_15.ts : v1.5 builder (adds lite-channel).
package hsgolib

// BinRequest15 is the v1.5 request builder.
type BinRequest15 struct {
	*BinRequest
}

func NewBinRequest15() *BinRequest15 { return &BinRequest15{BinRequest: NewBinRequest()} }

// PrepareLiteChannelRequest builds the LITE/FULL channel-mode frame.
func (aggVnBHY *BinRequest15) PrepareLiteChannelRequest(kwydipYC string, kdGDMoBi []int) []byte {
	tkEyRcOe := jXaByppN[kwydipYC]
	nYfubisY := Allocate(19, true)
	nYfubisY.Put(tkEyRcOe.Type) // 12
	nYfubisY.Put(2)
	nYfubisY.Put(1)
	nYfubisY.PutShort(8)
	qPpMBRMO, hJuAKpnG := mdzyTPRe(kdGDMoBi)
	nYfubisY.PutInt(hJuAKpnG)
	nYfubisY.PutInt(qPpMBRMO)
	aggVnBHY.dTxjKJis(nYfubisY, 2, tkEyRcOe.Mode)
	return nYfubisY.GetBytes()
}
