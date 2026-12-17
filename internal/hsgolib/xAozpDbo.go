// hsbinrequest.go ← hsBinRequest.ts : base (v1.0) outbound binary request builder.
//
// Builds the binary frames the client sends. v1.5 (hsbinrequest15.go) and v2.0
// (hsbinrequest20.go) embed this and override the version-specific framing.
package hsgolib

import "strings"

// PingRequest is the v1.0/1.5 ping frame ([0,1,11]).
var PingRequest = []byte{0, 1, 11}

// BinRequester is the polymorphic request-builder surface the transport calls.
type BinRequester interface {
	GetAcknowledgementReq(sgqEkriQ int) []byte
	PrepareConnectionSessionRequest(bxPRvWfe, dlcHSWmK, jOnEgqGq string) []byte
	PrepareConnectionJwtRedisRequest(xJXQVYst, sAuNpGJG, dlcHSWmK string) []byte
	PrepareReconnectionRequest(bxPRvWfe, dlcHSWmK, jOnEgqGq string) []byte
	PrepareSubsUnSubsRequest(kwydipYC, nxaWxEZA string, uLXQRbkm int) []byte
	PrepareSubsRequestWithTopicId(kwydipYC, nxaWxEZA string, uLXQRbkm int, uLEDKpMm Parser) []byte
	PrepareChannelRequest(kwydipYC string, kdGDMoBi []int) []byte
	PrepareLiteChannelRequest(kwydipYC string, kdGDMoBi []int) []byte
	PrepareUnSubsUsingChannelRequest(kwydipYC string, kdGDMoBi []int) []byte
	PrepareSnapshotRequest(kwydipYC, nxaWxEZA string) []byte
	GetOpChainSubsRequest(kwydipYC, aQZkdtzn string, xpnshYCy int64, wfoUcUXI, uFBNvJkN, imywTsoO int) []byte
	PrepareBatchSubsUnSubsRequest(kwydipYC string, fxGXqAxz map[string][]int, tfrUGQhf []string, uLEDKpMm Parser) []byte
	PrepareLogRequest(lDedaFCq string, urWYKFPP []byte, lYCnZDqh string) []byte
}

// BinRequest is the base (v1.0) builder.
type BinRequest struct {
	log *HSLogger
}

func NewBinRequest() *BinRequest { return &BinRequest{log: GetLogger()} }

// --- field helpers (shared by all versions) ---

func (aggVnBHY *BinRequest) qIiDhQYE(nYfubisY *ByteBuffer, bhUbdXHF int, pBCevunJ string) {
	nYfubisY.Put(bhUbdXHF)
	nYfubisY.PutShort(len(pBCevunJ))
	nYfubisY.PutString(pBCevunJ)
}
func (aggVnBHY *BinRequest) peTLKosU(nYfubisY *ByteBuffer, bhUbdXHF, pBCevunJ int) {
	nYfubisY.Put(bhUbdXHF)
	nYfubisY.PutShort(4)
	nYfubisY.PutInt(pBCevunJ)
}
func (aggVnBHY *BinRequest) dTxjKJis(nYfubisY *ByteBuffer, bhUbdXHF, pBCevunJ int) {
	nYfubisY.Put(bhUbdXHF)
	nYfubisY.PutShort(1)
	nYfubisY.Put(pBCevunJ)
}
func (aggVnBHY *BinRequest) nkQILWvY(nYfubisY *ByteBuffer, bhUbdXHF, pBCevunJ int) {
	nYfubisY.Put(bhUbdXHF)
	nYfubisY.PutShort(2)
	nYfubisY.PutShort(pBCevunJ)
}
func (aggVnBHY *BinRequest) zhVtsDfJ(nYfubisY *ByteBuffer, bhUbdXHF int, pBCevunJ []byte) {
	nYfubisY.Put(bhUbdXHF)
	nYfubisY.PutShort(len(pBCevunJ))
	nYfubisY.PutByteArray(pBCevunJ)
}
func (aggVnBHY *BinRequest) jrCJxoDj(nYfubisY *ByteBuffer, bhUbdXHF, pBCevunJ int) {
	nYfubisY.Put(bhUbdXHF)
	nYfubisY.PutShort(5)
	nYfubisY.Put(Cfg.SDKType)
	nYfubisY.PutInt(pBCevunJ)
}

// getScripByteArray builds [count:2][len:1, "prefix|scrip"]... (← getScripByteArray).
func (aggVnBHY *BinRequest) hemGvkTs(pBCevunJ, kLWuSvTs string) []byte {
	if len(pBCevunJ) > 0 && pBCevunJ[len(pBCevunJ)-1] == '&' {
		pBCevunJ = pBCevunJ[:len(pBCevunJ)-1]
	}
	nxaWxEZA := strings.Split(pBCevunJ, "&")
	sAcnmoon := 0
	for zSdrsoNt := range nxaWxEZA {
		nxaWxEZA[zSdrsoNt] = kLWuSvTs + "|" + nxaWxEZA[zSdrsoNt]
		sAcnmoon += len(nxaWxEZA[zSdrsoNt]) + 1
	}
	gzhmxKOx := make([]byte, sAcnmoon+2)
	zFteVHZv := 0
	gzhmxKOx[zFteVHZv] = byte((len(nxaWxEZA) >> 8) & 0xFF)
	zFteVHZv++
	gzhmxKOx[zFteVHZv] = byte(len(nxaWxEZA) & 0xFF)
	zFteVHZv++
	for _, kaJKiDEU := range nxaWxEZA {
		gzhmxKOx[zFteVHZv] = byte(len(kaJKiDEU) & 0xFF)
		zFteVHZv++
		for aTZXzkgS := 0; aTZXzkgS < len(kaJKiDEU); aTZXzkgS++ {
			gzhmxKOx[zFteVHZv] = kaJKiDEU[aTZXzkgS]
			zFteVHZv++
		}
	}
	return gzhmxKOx
}

// --- requests ---

func (aggVnBHY *BinRequest) GetAcknowledgementReq(sgqEkriQ int) []byte {
	nYfubisY := Allocate(11, true)
	nYfubisY.Put(BinAckType)
	nYfubisY.Put(1)
	aggVnBHY.peTLKosU(nYfubisY, 1, sgqEkriQ)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest) PrepareConnectionSessionRequest(bxPRvWfe, dlcHSWmK, jOnEgqGq string) []byte {
	sgZBReVZ := Cfg.Source + jOnEgqGq
	nYfubisY := Allocate(len(bxPRvWfe)+len(Cfg.Source)+len(sgZBReVZ)+29, true)
	nYfubisY.Put(BinConnectionGbl)
	nYfubisY.Put(6)
	aggVnBHY.qIiDhQYE(nYfubisY, 1, bxPRvWfe)
	aggVnBHY.dTxjKJis(nYfubisY, 2, int(dlcHSWmK[0]))
	aggVnBHY.dTxjKJis(nYfubisY, 3, qcdPUzvi(Cfg.StreamDataEnabled))
	aggVnBHY.qIiDhQYE(nYfubisY, 4, sgZBReVZ)
	aggVnBHY.qIiDhQYE(nYfubisY, 5, Cfg.Source)
	aggVnBHY.jrCJxoDj(nYfubisY, 6, SdkIntVersion())
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest) PrepareConnectionJwtRedisRequest(xJXQVYst, sAuNpGJG, dlcHSWmK string) []byte {
	nYfubisY := Allocate(len(Cfg.Source)+len(xJXQVYst)+len(sAuNpGJG)+21, true)
	nYfubisY.Put(BinConnectionGbl)
	nYfubisY.Put(5)
	aggVnBHY.qIiDhQYE(nYfubisY, 1, xJXQVYst)
	aggVnBHY.qIiDhQYE(nYfubisY, 2, sAuNpGJG)
	aggVnBHY.dTxjKJis(nYfubisY, 3, int(dlcHSWmK[0]))
	aggVnBHY.dTxjKJis(nYfubisY, 4, qcdPUzvi(Cfg.StreamDataEnabled))
	aggVnBHY.qIiDhQYE(nYfubisY, 5, Cfg.Source)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest) PrepareSubsUnSubsRequest(kwydipYC, nxaWxEZA string, uLXQRbkm int) []byte {
	tkEyRcOe := jXaByppN[kwydipYC]
	nzVTLljZ := aggVnBHY.hemGvkTs(nxaWxEZA, tkEyRcOe.Prefix)
	nYfubisY := Allocate(len(nzVTLljZ)+11, true)
	nYfubisY.Put(tkEyRcOe.Type)
	nYfubisY.Put(2)
	aggVnBHY.zhVtsDfJ(nYfubisY, 1, nzVTLljZ)
	aggVnBHY.dTxjKJis(nYfubisY, 2, uLXQRbkm)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest) PrepareChannelRequest(kwydipYC string, kdGDMoBi []int) []byte {
	nYfubisY := Allocate(15, true)
	tkEyRcOe := jXaByppN[kwydipYC]
	nYfubisY.Put(tkEyRcOe.Type)
	nYfubisY.Put(1)
	nYfubisY.Put(1)
	nYfubisY.PutShort(8)
	qPpMBRMO, hJuAKpnG := mdzyTPRe(kdGDMoBi)
	nYfubisY.PutInt(hJuAKpnG)
	nYfubisY.PutInt(qPpMBRMO)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest) PrepareSnapshotRequest(kwydipYC, nxaWxEZA string) []byte {
	tkEyRcOe := jXaByppN[kwydipYC]
	nzVTLljZ := aggVnBHY.hemGvkTs(nxaWxEZA, tkEyRcOe.Prefix)
	nYfubisY := Allocate(len(nzVTLljZ)+7, true)
	nYfubisY.Put(tkEyRcOe.Type)
	nYfubisY.Put(1)
	aggVnBHY.zhVtsDfJ(nYfubisY, 1, nzVTLljZ)
	return nYfubisY.GetBytes()
}

func (aggVnBHY *BinRequest) GetOpChainSubsRequest(kwydipYC, aQZkdtzn string, xpnshYCy int64, wfoUcUXI, uFBNvJkN, imywTsoO int) []byte {
	nYfubisY := Allocate(len(aQZkdtzn)+30, true)
	tkEyRcOe := jXaByppN[kwydipYC]
	nYfubisY.Put(tkEyRcOe.Type)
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

// Base no-ops for version-specific requests (overridden by 15/20).
func (aggVnBHY *BinRequest) PrepareLiteChannelRequest(string, []int) []byte           { return nil }
func (aggVnBHY *BinRequest) PrepareReconnectionRequest(string, string, string) []byte { return nil }
func (aggVnBHY *BinRequest) PrepareBatchSubsUnSubsRequest(string, map[string][]int, []string, Parser) []byte {
	return nil
}
func (aggVnBHY *BinRequest) PrepareUnSubsUsingChannelRequest(string, []int) []byte { return nil }
func (aggVnBHY *BinRequest) PrepareSubsRequestWithTopicId(string, string, int, Parser) []byte {
	return nil
}
func (aggVnBHY *BinRequest) PrepareLogRequest(string, []byte, string) []byte { return nil }

// --- shared helpers ---

func qcdPUzvi(nYfubisY bool) int {
	if nYfubisY {
		return 1
	}
	return 0
}

// channelBits packs channel numbers into the two 32-bit words used by the wire.
// Replicates JS `1 << val` semantics exactly: JS shifts are mod-32, so a count
// of 32/64 wraps to bit 0. (Mask &31 reproduces that; preferred over Dart's
// non-wrapping 64-bit packing per the "prefer JS" directive.)
func mdzyTPRe(kdGDMoBi []int) (qPpMBRMO, hJuAKpnG int) {
	for _, jfPWiwuL := range kdGDMoBi {
		if jfPWiwuL > 0 && jfPWiwuL <= 32 {
			qPpMBRMO |= 1 << (uint(jfPWiwuL) & 31)
		} else if jfPWiwuL > 32 && jfPWiwuL <= 64 {
			hJuAKpnG |= 1 << (uint(jfPWiwuL) & 31)
		}
	}
	return
}
