// hsbinrequest20.go ← hsBinRequest_20.ts : v2.0 builder.
//
// Adds topicId-tagged subscribe, batch subscribe, reconnection, channel ops with
// reqId/reserved headers, and the diagnostic LOG frame. Owns the topicId maps
// (the JS HSWebSocket holds these and passes them in; in Go the builder owns them
// — behaviour-identical).
package hsgolib

import "strings"

// PingRequest20 is the v2.0 ping frame ([0,1,-127,1] => [0,1,129,1]).
var PingRequest20 = []byte{0, 1, 129, 1}

// Session/reqId accessors, wired by the transport (hswebsocket.go) to the
// singleton. Mirrors JS reaching HSWebSocket.getInstance() inside the builder.
var (
	uDWStEUz = func() int { return 0 }
	sJmhhreo       = func() int { return -1 }
	jiDOQwhh   = func() int { return 0 }
	pLIZZKxc    = func() int { return 0 }
)

// BinRequest20 is the v2.0 request builder.
type BinRequest20 struct {
	*BinRequest15
	eZvnHdma    map[int]string
	rOGKsjNq map[string]int
}

func NewBinRequest20() *BinRequest20 {
	return &BinRequest20{
		BinRequest15:  NewBinRequest15(),
		eZvnHdma:    make(map[int]string),
		rOGKsjNq: make(map[string]int),
	}
}

func (aggVnBHY *BinRequest20) GetAcknowledgementReq(sgqEkriQ int) []byte {
	nYfubisY := Allocate(12, true)
	nYfubisY.PutShort(BinV20AckType)
	nYfubisY.Put(1)
	aggVnBHY.peTLKosU(nYfubisY, 1, sgqEkriQ)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest20) PrepareReconnectionRequest(bxPRvWfe, dlcHSWmK, jOnEgqGq string) []byte {
	sgZBReVZ := Cfg.Source + jOnEgqGq
	nYfubisY := Allocate(len(bxPRvWfe)+len(Cfg.Source)+len(sgZBReVZ)+58, true)
	nYfubisY.Put(BinReConnectionGbl)
	vYgmtOLw := sJmhhreo()
	nYfubisY.Put(9)
	aggVnBHY.qIiDhQYE(nYfubisY, 1, bxPRvWfe)
	aggVnBHY.dTxjKJis(nYfubisY, 2, int(dlcHSWmK[0]))
	aggVnBHY.dTxjKJis(nYfubisY, 3, qcdPUzvi(Cfg.StreamDataEnabled))
	aggVnBHY.qIiDhQYE(nYfubisY, 4, sgZBReVZ)
	aggVnBHY.qIiDhQYE(nYfubisY, 5, Cfg.Source)
	aggVnBHY.jrCJxoDj(nYfubisY, 6, SdkIntVersion())
	aggVnBHY.peTLKosU(nYfubisY, 7, jiDOQwhh())
	aggVnBHY.nkQILWvY(nYfubisY, 8, vYgmtOLw)
	aggVnBHY.peTLKosU(nYfubisY, 9, pLIZZKxc())
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest20) PrepareSubsRequestWithTopicId(kwydipYC, nxaWxEZA string, uLXQRbkm int, uLEDKpMm Parser) []byte {
	tkEyRcOe := yEJZeUFe[kwydipYC]
	nzVTLljZ := aggVnBHY.nnwhwdJs(tkEyRcOe.Type == BinV20SubscribeType, nxaWxEZA, tkEyRcOe.Prefix, uLEDKpMm)
	nYfubisY := Allocate(len(nzVTLljZ)+22, true)
	nYfubisY.PutShort(tkEyRcOe.Type)
	nYfubisY.PutShort(uDWStEUz())
	nYfubisY.PutLong(0)
	nYfubisY.Put(2)
	aggVnBHY.zhVtsDfJ(nYfubisY, 1, nzVTLljZ)
	aggVnBHY.dTxjKJis(nYfubisY, 2, uLXQRbkm)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest20) PrepareBatchSubsUnSubsRequest(kwydipYC string, fxGXqAxz map[string][]int, tfrUGQhf []string, uLEDKpMm Parser) []byte {
	if len(fxGXqAxz) == 0 {
		aggVnBHY.log.Warn("Batch subscription request is empty.")
		return nil
	}
	tkEyRcOe := yEJZeUFe[kwydipYC]
	nzVTLljZ := aggVnBHY.ejYnekSX(tkEyRcOe.Type == BinV20BatchSubs, fxGXqAxz, tfrUGQhf, uLEDKpMm)
	nYfubisY := Allocate(len(nzVTLljZ)+18, true)
	nYfubisY.PutShort(tkEyRcOe.Type)
	nYfubisY.PutShort(uDWStEUz())
	nYfubisY.PutLong(0)
	nYfubisY.Put(1)
	aggVnBHY.zhVtsDfJ(nYfubisY, 1, nzVTLljZ)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest20) nnwhwdJs(paZMVmcJ bool, pBCevunJ, kLWuSvTs string, uLEDKpMm Parser) []byte {
	if len(pBCevunJ) > 0 && pBCevunJ[len(pBCevunJ)-1] == '&' {
		pBCevunJ = pBCevunJ[:len(pBCevunJ)-1]
	}
	nxaWxEZA := strings.Split(pBCevunJ, "&")
	mdZfKkTt := 1
	if paZMVmcJ {
		mdZfKkTt = 3
	}
	sAcnmoon := 0
	for zSdrsoNt := range nxaWxEZA {
		nxaWxEZA[zSdrsoNt] = kLWuSvTs + "|" + nxaWxEZA[zSdrsoNt]
		sAcnmoon += len(nxaWxEZA[zSdrsoNt]) + mdZfKkTt
	}
	gzhmxKOx := make([]byte, sAcnmoon+2)
	zFteVHZv := 0
	gzhmxKOx[zFteVHZv] = byte((len(nxaWxEZA) >> 8) & 0xFF)
	zFteVHZv++
	gzhmxKOx[zFteVHZv] = byte(len(nxaWxEZA) & 0xFF)
	zFteVHZv++
	for _, kaJKiDEU := range nxaWxEZA {
		if paZMVmcJ {
			cVjkhcQB := aggVnBHY.sUdcqFZF(kaJKiDEU, uLEDKpMm)
			gzhmxKOx[zFteVHZv] = byte((cVjkhcQB >> 8) & 0xFF)
			zFteVHZv++
			gzhmxKOx[zFteVHZv] = byte(cVjkhcQB & 0xFF)
			zFteVHZv++
		}
		gzhmxKOx[zFteVHZv] = byte(len(kaJKiDEU) & 0xFF)
		zFteVHZv++
		for aTZXzkgS := 0; aTZXzkgS < len(kaJKiDEU); aTZXzkgS++ {
			gzhmxKOx[zFteVHZv] = kaJKiDEU[aTZXzkgS]
			zFteVHZv++
		}
	}
	return gzhmxKOx
}

func (aggVnBHY *BinRequest20) ejYnekSX(paZMVmcJ bool, fxGXqAxz map[string][]int, tfrUGQhf []string, uLEDKpMm Parser) []byte {
	mdZfKkTt := 2
	if paZMVmcJ {
		mdZfKkTt = 4
	}
	// Iterate in stage order (JS Object.keys), NOT Go map order, so the frame's
	// scrip sequence and topicId assignment are deterministic and JS-identical.
	sAcnmoon := 0
	for _, vFqDhZVg := range tfrUGQhf {
		sAcnmoon += len(vFqDhZVg) + mdZfKkTt + len(fxGXqAxz[vFqDhZVg])
	}
	gzhmxKOx := make([]byte, sAcnmoon+2)
	zFteVHZv := 0
	gzhmxKOx[zFteVHZv] = byte((len(tfrUGQhf) >> 8) & 0xFF)
	zFteVHZv++
	gzhmxKOx[zFteVHZv] = byte(len(tfrUGQhf) & 0xFF)
	zFteVHZv++
	for _, vFqDhZVg := range tfrUGQhf {
		kdGDMoBi := fxGXqAxz[vFqDhZVg]
		if paZMVmcJ {
			cVjkhcQB := aggVnBHY.sUdcqFZF(vFqDhZVg, uLEDKpMm)
			gzhmxKOx[zFteVHZv] = byte((cVjkhcQB >> 8) & 0xFF)
			zFteVHZv++
			gzhmxKOx[zFteVHZv] = byte(cVjkhcQB & 0xFF)
			zFteVHZv++
		}
		gzhmxKOx[zFteVHZv] = byte(len(vFqDhZVg) & 0xFF)
		zFteVHZv++
		for aTZXzkgS := 0; aTZXzkgS < len(vFqDhZVg); aTZXzkgS++ {
			gzhmxKOx[zFteVHZv] = vFqDhZVg[aTZXzkgS]
			zFteVHZv++
		}
		gzhmxKOx[zFteVHZv] = byte(len(kdGDMoBi) & 0xFF)
		zFteVHZv++
		for _, ipZueixV := range kdGDMoBi {
			gzhmxKOx[zFteVHZv] = byte(ipZueixV & 0xFF)
			zFteVHZv++
		}
	}
	return gzhmxKOx
}

func (aggVnBHY *BinRequest20) sUdcqFZF(vFqDhZVg string, uLEDKpMm Parser) int {
	if cVjkhcQB, zmdzklLf := aggVnBHY.rOGKsjNq[vFqDhZVg]; zmdzklLf {
		return cVjkhcQB
	}
	cVjkhcQB := len(aggVnBHY.eZvnHdma)
	aggVnBHY.rOGKsjNq[vFqDhZVg] = cVjkhcQB
	aggVnBHY.eZvnHdma[cVjkhcQB] = vFqDhZVg
	wiSEDTtp := uLEDKpMm.NewTopicData(vFqDhZVg)
	uLEDKpMm.SetTopic(cVjkhcQB, wiSEDTtp)
	if wiSEDTtp != nil {
		wiSEDTtp.Base().IsIndex = strings.HasPrefix(vFqDhZVg, "if")
	}
	return cVjkhcQB
}

func (aggVnBHY *BinRequest20) PrepareChannelRequest(kwydipYC string, kdGDMoBi []int) []byte {
	tkEyRcOe := yEJZeUFe[kwydipYC]
	nYfubisY := Allocate(26, true)
	nYfubisY.PutShort(tkEyRcOe.Type)
	nYfubisY.PutShort(uDWStEUz())
	nYfubisY.PutLong(0)
	nYfubisY.Put(1)
	nYfubisY.Put(1)
	nYfubisY.PutShort(8)
	qPpMBRMO, hJuAKpnG := mdzyTPRe(kdGDMoBi)
	nYfubisY.PutInt(hJuAKpnG)
	nYfubisY.PutInt(qPpMBRMO)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest20) PrepareLiteChannelRequest(kwydipYC string, kdGDMoBi []int) []byte {
	tkEyRcOe := yEJZeUFe[kwydipYC]
	nYfubisY := Allocate(30, true)
	nYfubisY.PutShort(tkEyRcOe.Type)
	nYfubisY.PutShort(uDWStEUz())
	nYfubisY.PutLong(0)
	nYfubisY.Put(2)
	nYfubisY.Put(1)
	nYfubisY.PutShort(8)
	qPpMBRMO, hJuAKpnG := mdzyTPRe(kdGDMoBi)
	nYfubisY.PutInt(hJuAKpnG)
	nYfubisY.PutInt(qPpMBRMO)
	aggVnBHY.dTxjKJis(nYfubisY, 2, tkEyRcOe.Mode)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest20) PrepareUnSubsUsingChannelRequest(kwydipYC string, kdGDMoBi []int) []byte {
	tkEyRcOe := yEJZeUFe[kwydipYC]
	nYfubisY := Allocate(26, true)
	nYfubisY.PutShort(tkEyRcOe.Type)
	nYfubisY.PutShort(uDWStEUz())
	nYfubisY.PutLong(0)
	nYfubisY.Put(1)
	nYfubisY.Put(1)
	nYfubisY.PutShort(8)
	qPpMBRMO, hJuAKpnG := mdzyTPRe(kdGDMoBi)
	nYfubisY.PutInt(hJuAKpnG)
	nYfubisY.PutInt(qPpMBRMO)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest20) GetOpChainSubsRequest(kwydipYC, aQZkdtzn string, xpnshYCy int64, wfoUcUXI, uFBNvJkN, imywTsoO int) []byte {
	tkEyRcOe := yEJZeUFe[kwydipYC]
	nYfubisY := Allocate(len(aQZkdtzn)+31, true)
	nYfubisY.PutShort(tkEyRcOe.Type)
	nYfubisY.Put(5)
	aggVnBHY.qIiDhQYE(nYfubisY, 1, aQZkdtzn)
	nYfubisY.Put(2)
	nYfubisY.PutShort(8)
	nYfubisY.PutLongAsBigInt(xpnshYCy)
	aggVnBHY.dTxjKJis(nYfubisY, 3, wfoUcUXI)
	aggVnBHY.dTxjKJis(nYfubisY, 4, uFBNvJkN)
	aggVnBHY.dTxjKJis(nYfubisY, 5, imywTsoO)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest20) PrepareSnapshotRequest(kwydipYC, nxaWxEZA string) []byte {
	tkEyRcOe := yEJZeUFe[kwydipYC]
	nzVTLljZ := aggVnBHY.hemGvkTs(nxaWxEZA, tkEyRcOe.Prefix)
	nYfubisY := Allocate(len(nzVTLljZ)+8, true)
	nYfubisY.PutShort(tkEyRcOe.Type)
	nYfubisY.Put(1)
	aggVnBHY.zhVtsDfJ(nYfubisY, 1, nzVTLljZ)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest20) PrepareLogRequest(lDedaFCq string, urWYKFPP []byte, lYCnZDqh string) []byte {
	if urWYKFPP != nil && lYCnZDqh != "" {
		nYfubisY := Allocate(14+len(lDedaFCq)+len(urWYKFPP)+len(lYCnZDqh), true)
		nYfubisY.PutShort(BinV20Log)
		nYfubisY.Put(3)
		aggVnBHY.qIiDhQYE(nYfubisY, 1, lDedaFCq)
		aggVnBHY.zhVtsDfJ(nYfubisY, 2, urWYKFPP)
		aggVnBHY.qIiDhQYE(nYfubisY, 3, lYCnZDqh)
		return nYfubisY.GetBytes()
	}
	nYfubisY := Allocate(8+len(lDedaFCq), true)
	nYfubisY.PutShort(BinV20Log)
	nYfubisY.Put(1)
	aggVnBHY.qIiDhQYE(nYfubisY, 1, lDedaFCq)
	return nYfubisY.GetBytes()
}
