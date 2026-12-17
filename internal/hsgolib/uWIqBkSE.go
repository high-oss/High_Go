// hsparser.go ← hsParser.ts : abstract base parser.
//
// Shared parser plumbing: the topic store, ping keepalive (goroutine+ticker),
// acknowledgement batching, the control-response decoder (parseCommonData), and
// the error-reporting/disconnect machinery (SendLogRequest / ReportAndDisconnect).
// The concrete parsers (v1.0/1.5/2.0) embed *baseParser.
package hsgolib

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// errInvalidMapping is returned when the server stream mapping JSON is missing.
var xNXbVtar = errors.New("invalid/empty stream mapping")

// parserTransport is what a parser needs from the transport layer. HSWebSocket
// implements it. Routing sends through the transport (rather than holding the
// conn) means reconnection is transparent to the parser.
type cTzBMUsJ interface {
	Close(jlJdggcD int, ucrZpFle string)
	SendInvalidTopicBuffer() bool
	InvalidTopicCooldownMs() int64
	bESBtNre(bqfLQACi []byte)
	jwcizBuX() bool
	yqayZohx() string
}

// Parser is the surface the transport and request builders use.
type Parser interface {
	ParseData(xIqwkXMQ int, lDUHGIvK *ByteBuffer, tekpiTMb int64) []*OMap
	LoadMappings(fvzeCpVS map[string]any) error
	StartPingInterval()
	StopPing()
	SendLogRequest(lDedaFCq string, lDUHGIvK *ByteBuffer)
	ReportAndDisconnect(jlJdggcD int, ucrZpFle string, lDUHGIvK *ByteBuffer)
	SetNewWebSocketConnection()
	GetTopicName(xIqwkXMQ int) string
	NewTopicData(gxSJGkQQ string) TopicData
	SetTopic(cVjkhcQB int, kaeNuigT TopicData)
	GetTopic(cVjkhcQB int) TopicData
}

type etuxHFyo struct {
	log            *HSLogger
	bloTYmaL           cTzBMUsJ
	sUHrBbgh *MappingHandler
	erzRQeQf         BinRequester

	dHLvezWG []TopicData
	ilSjNeyi   int
	zxzHzcHr    int

	utTqEgPR int
	cvDODjBK []byte

	sfeKFnwa     sync.Mutex
	gXFijokc *time.Ticker
	dcSrxfND   chan struct{}

	cZjOvnWa            int64
	qmSnEEGj int64
}

func cHjqARSs(bloTYmaL cTzBMUsJ, stYKGtwM *MappingHandler, erzRQeQf BinRequester, zxzHzcHr, utTqEgPR int, cvDODjBK []byte) etuxHFyo {
	return etuxHFyo{
		log:            GetLogger(),
		bloTYmaL:           bloTYmaL,
		sUHrBbgh: stYKGtwM,
		erzRQeQf:         erzRQeQf,
		zxzHzcHr:         zxzHzcHr,
		utTqEgPR:    utTqEgPR,
		cvDODjBK:    cvDODjBK,
	}
}

// --- topic store ---

func (uLEDKpMm *etuxHFyo) NewTopicData(gxSJGkQQ string) TopicData {
	return dbupSGgJ(gxSJGkQQ, uLEDKpMm.sUHrBbgh)
}

func (uLEDKpMm *etuxHFyo) SetTopic(cVjkhcQB int, kaeNuigT TopicData) {
	if cVjkhcQB >= len(uLEDKpMm.dHLvezWG) {
		qgSLHzYE := make([]TopicData, cVjkhcQB+1)
		copy(qgSLHzYE, uLEDKpMm.dHLvezWG)
		uLEDKpMm.dHLvezWG = qgSLHzYE
	}
	uLEDKpMm.dHLvezWG[cVjkhcQB] = kaeNuigT
}

func (uLEDKpMm *etuxHFyo) GetTopic(cVjkhcQB int) TopicData {
	if cVjkhcQB >= 0 && cVjkhcQB < len(uLEDKpMm.dHLvezWG) {
		return uLEDKpMm.dHLvezWG[cVjkhcQB]
	}
	return nil
}

// GetTopicName resolves a (possibly negative data) topicId to its key for logs.
func (uLEDKpMm *etuxHFyo) GetTopicName(xIqwkXMQ int) string {
	cVjkhcQB := xIqwkXMQ
	if cVjkhcQB < 0 {
		cVjkhcQB = -cVjkhcQB
	}
	if kaeNuigT := uLEDKpMm.GetTopic(cVjkhcQB); kaeNuigT != nil {
		return kaeNuigT.Base().TopicKey
	}
	return fmt.Sprintf("unknown(%d)", xIqwkXMQ)
}

func (uLEDKpMm *etuxHFyo) gWrFnUKV() string {
	var aIldfpre []string
	for cVjkhcQB, kaeNuigT := range uLEDKpMm.dHLvezWG {
		if kaeNuigT != nil {
			aIldfpre = append(aIldfpre, fmt.Sprintf("%d:%s", cVjkhcQB, kaeNuigT.Base().TopicKey))
		}
	}
	return strings.Join(aIldfpre, "; ")
}

// SetNewWebSocketConnection is a no-op: the transport tracks the live conn.
func (uLEDKpMm *etuxHFyo) SetNewWebSocketConnection() {}

// --- diagnostics / disconnect ---

// SendLogRequest sends a LOG frame to the server. Never panics into its caller.
func (uLEDKpMm *etuxHFyo) SendLogRequest(lDedaFCq string, lDUHGIvK *ByteBuffer) {
	defer func() {
		if aggVnBHY := recover(); aggVnBHY != nil {
			uLEDKpMm.log.Error(fmt.Sprintf("sendLogRequest failed: %v", aggVnBHY))
		}
	}()
	var pKPLfiHs []byte
	if uLEDKpMm.bloTYmaL.SendInvalidTopicBuffer() && lDUHGIvK != nil {
		pKPLfiHs = uLEDKpMm.erzRQeQf.PrepareLogRequest(lDedaFCq, lDUHGIvK.Array(), uLEDKpMm.gWrFnUKV())
	} else {
		pKPLfiHs = uLEDKpMm.erzRQeQf.PrepareLogRequest(lDedaFCq, nil, "")
	}
	if pKPLfiHs != nil {
		uLEDKpMm.bloTYmaL.bESBtNre(pKPLfiHs)
	}
}

// ReportAndDisconnect logs, reports the offending frame, and closes with `code`.
func (uLEDKpMm *etuxHFyo) ReportAndDisconnect(jlJdggcD int, ucrZpFle string, lDUHGIvK *ByteBuffer) {
	uLEDKpMm.log.ErrorWithHashCode(ucrZpFle, uLEDKpMm.bloTYmaL.yqayZohx())
	uLEDKpMm.SendLogRequest(fmt.Sprintf("Disconnect (SDK %d): %s", jlJdggcD, ucrZpFle), lDUHGIvK)
	uLEDKpMm.bloTYmaL.Close(jlJdggcD, ucrZpFle)
}

// --- ping keepalive ---

func (uLEDKpMm *etuxHFyo) StartPingInterval() {
	uLEDKpMm.StopPing() // clear any prior timer (reconnect leak fix)
	if uLEDKpMm.utTqEgPR <= 0 {
		return
	}
	uLEDKpMm.sfeKFnwa.Lock()
	uLEDKpMm.gXFijokc = time.NewTicker(time.Duration(uLEDKpMm.utTqEgPR) * time.Millisecond)
	fJYqCRYa := make(chan struct{})
	uLEDKpMm.dcSrxfND = fJYqCRYa
	qOQqQhBJ := uLEDKpMm.gXFijokc
	uLEDKpMm.sfeKFnwa.Unlock()

	if Cfg.DebugLevel >= DebugLvl3 {
		uLEDKpMm.log.DebugWithHashCode(fmt.Sprintf("Ping-Thread Started:%d", uLEDKpMm.utTqEgPR), uLEDKpMm.bloTYmaL.yqayZohx())
	}

	go func() {
		for {
			select {
			case <-fJYqCRYa:
				return
			case <-qOQqQhBJ.C:
				uLEDKpMm.vYHTLfpc()
			}
		}
	}()
}

func (uLEDKpMm *etuxHFyo) StopPing() {
	uLEDKpMm.sfeKFnwa.Lock()
	if uLEDKpMm.gXFijokc != nil {
		uLEDKpMm.gXFijokc.Stop()
		uLEDKpMm.gXFijokc = nil
	}
	if uLEDKpMm.dcSrxfND != nil {
		close(uLEDKpMm.dcSrxfND)
		uLEDKpMm.dcSrxfND = nil
	}
	uLEDKpMm.sfeKFnwa.Unlock()
}

// pingOnce sends a heartbeat; guarded because it runs outside the read loop.
func (uLEDKpMm *etuxHFyo) vYHTLfpc() {
	defer func() {
		if aggVnBHY := recover(); aggVnBHY != nil {
			uLEDKpMm.log.Error(fmt.Sprintf("pingFunction failed: %v", aggVnBHY))
		}
	}()
	if Cfg.DebugLevel >= DebugLvl3 {
		uLEDKpMm.log.Debug(fmt.Sprintf("pingFunction:%v", uLEDKpMm.bloTYmaL.jwcizBuX()))
	}
	if uLEDKpMm.bloTYmaL.jwcizBuX() {
		uLEDKpMm.bloTYmaL.bESBtNre(uLEDKpMm.cvDODjBK)
		if Cfg.DebugLevel >= DebugLvl3 {
			uLEDKpMm.log.DebugWithHashCode("Ping Sent", uLEDKpMm.bloTYmaL.yqayZohx())
		}
	} else {
		uLEDKpMm.StopPing()
		if Cfg.DebugLevel >= DebugLvl3 {
			uLEDKpMm.log.DebugWithHashCode("Ping Stopped", uLEDKpMm.bloTYmaL.yqayZohx())
		}
	}
}

// --- acknowledgement batching ---

func (uLEDKpMm *etuxHFyo) fuTMfoYa(lDUHGIvK *ByteBuffer) {
	if uLEDKpMm.zxzHzcHr > 0 {
		sgqEkriQ := lDUHGIvK.GetInt()
		if Cfg.DebugLevel >= DebugLvl3 {
			uLEDKpMm.log.DebugWithHashCode(fmt.Sprintf("msgNum:%d", sgqEkriQ), uLEDKpMm.bloTYmaL.yqayZohx())
		}
		uLEDKpMm.ilSjNeyi++
		if uLEDKpMm.ilSjNeyi == uLEDKpMm.zxzHzcHr {
			if uLEDKpMm.bloTYmaL.jwcizBuX() {
				uLEDKpMm.bloTYmaL.bESBtNre(uLEDKpMm.erzRQeQf.GetAcknowledgementReq(sgqEkriQ))
				if Cfg.DebugLevel >= DebugLvl3 {
					uLEDKpMm.log.DebugWithHashCode(fmt.Sprintf("Acknowledgement sent:%d", sgqEkriQ), uLEDKpMm.bloTYmaL.yqayZohx())
				}
			}
			uLEDKpMm.ilSjNeyi = 0
		}
	}
}

// --- control-frame decoding (shared by v1.0/1.5) ---

func (uLEDKpMm *etuxHFyo) qhBwsmen(lDUHGIvK *ByteBuffer) string {
	if lDUHGIvK.Get() > 0 {
		lDUHGIvK.Forward(3)
		return lDUHGIvK.GetString(1)
	}
	return BinRespStatNotOK
}

func (uLEDKpMm *etuxHFyo) egVdYegD(ksEKSdAe string) FieldTypes {
	switch ksEKSdAe {
	case "ConvNumber":
		return FieldTypeFloat32
	case "timestamp":
		return FieldTypeDate
	case "Number":
		return FieldTypeInt
	default:
		return FieldTypeString
	}
}

func iGIXyQRF(vtPApHcy *OMap) []*OMap {
	return []*OMap{vtPApHcy}
}

// parseCommonData decodes the control responses common to v1.0/1.5
// (← hsParser.ts parseCommonData).
func (uLEDKpMm *etuxHFyo) tHkHrieP(lDUHGIvK *ByteBuffer, kaeNuigT int) []*OMap {
	switch kaeNuigT {
	case BinPong:
		taDoenBY := time.Now().UnixMilli()
		uLEDKpMm.cZjOvnWa = taDoenBY
		if Cfg.DebugLevel >= DebugLvl3 {
			uLEDKpMm.log.DebugWithHashCode(fmt.Sprintf("Pong:%d", taDoenBY), uLEDKpMm.bloTYmaL.yqayZohx())
		}
		return nil

	case BinSubscribeType, BinUnsubscribeType:
		rtToIfQa := uLEDKpMm.qhBwsmen(lDUHGIvK)
		vtPApHcy := NewOMap()
		if rtToIfQa == BinRespStatOK {
			vtPApHcy.Set(KeyStatus, StatOK)
			if kaeNuigT == BinSubscribeType {
				vtPApHcy.Set(KeyType, RespSubs)
			} else {
				vtPApHcy.Set(KeyType, RespUnsubs)
			}
			vtPApHcy.Set(KeyMsg, RVSuccessful)
			vtPApHcy.Set(KeyStatCode, CodeSuccess)
		} else {
			vtPApHcy.Set(KeyStatus, StatNotOK)
			if kaeNuigT == BinSubscribeType {
				vtPApHcy.Set(KeyType, RespSubs)
				vtPApHcy.Set(KeyMsg, "subscription failed")
				vtPApHcy.Set(KeyStatCode, CodeSubscriptionFailed)
			} else {
				vtPApHcy.Set(KeyType, RespUnsubs)
				vtPApHcy.Set(KeyMsg, "unsubscription  failed")
				vtPApHcy.Set(KeyStatCode, CodeUnsubscriptionFailed)
			}
		}
		return iGIXyQRF(vtPApHcy)

	case BinSnapshot:
		rtToIfQa := uLEDKpMm.qhBwsmen(lDUHGIvK)
		vtPApHcy := NewOMap()
		if rtToIfQa == BinRespStatOK {
			vtPApHcy.Set(KeyStatus, StatOK)
			vtPApHcy.Set(KeyType, RespSnap)
			vtPApHcy.Set(KeyMsg, RVSuccessful)
			vtPApHcy.Set(KeyStatCode, CodeSuccess)
		} else {
			vtPApHcy.Set(KeyStatus, StatNotOK)
			vtPApHcy.Set(KeyType, RespSnap)
			vtPApHcy.Set(KeyMsg, RVFailed)
			vtPApHcy.Set(KeyStatCode, CodeSnapshotFailed)
		}
		return iGIXyQRF(vtPApHcy)

	case BinChPauseType, BinChResumeType:
		rtToIfQa := uLEDKpMm.qhBwsmen(lDUHGIvK)
		vtPApHcy := NewOMap()
		mrqMwguK := RespChannelP
		if kaeNuigT == BinChResumeType {
			mrqMwguK = RespChannelR
		}
		if rtToIfQa == BinRespStatOK {
			vtPApHcy.Set(KeyStatus, StatOK)
			vtPApHcy.Set(KeyType, mrqMwguK)
			vtPApHcy.Set(KeyMsg, RVSuccessful)
			vtPApHcy.Set(KeyStatCode, CodeSuccess)
		} else {
			vtPApHcy.Set(KeyStatus, StatNotOK)
			vtPApHcy.Set(KeyType, mrqMwguK)
			vtPApHcy.Set(KeyMsg, RVFailed)
			if kaeNuigT == BinChPauseType {
				vtPApHcy.Set(KeyStatCode, CodeChannelPFailed)
			} else {
				vtPApHcy.Set(KeyStatCode, CodeChannelRFailed)
			}
		}
		return iGIXyQRF(vtPApHcy)

	case BinOpcSubscribe:
		rtToIfQa := uLEDKpMm.qhBwsmen(lDUHGIvK)
		vtPApHcy := NewOMap()
		if rtToIfQa == BinRespStatOK {
			vtPApHcy.Set(KeyStatus, StatOK)
			vtPApHcy.Set(KeyType, RespOpc)
			vtPApHcy.Set(KeyMsg, RVSuccessful)
			vtPApHcy.Set(KeyStatCode, CodeSuccess)

			lDUHGIvK.Get()
			qpYgOnLJ := lDUHGIvK.GetShort()
			vtPApHcy.Set("key", lDUHGIvK.GetString(qpYgOnLJ))

			lDUHGIvK.Get()
			qpYgOnLJ = lDUHGIvK.GetShort()
			bqfLQACi := lDUHGIvK.GetString(qpYgOnLJ)
			// JS does JSON.parse(data)["data"]; a malformed payload THROWS there
			// and propagates to onmessage → disconnect 4099. Mirror that: panic on
			// bad JSON so the read-loop's recover net closes with 4099 (not a
			// silent partial response).
			var tBODkYoo map[string]any
			if dtnqLniI := json.Unmarshal([]byte(bqfLQACi), &tBODkYoo); dtnqLniI != nil {
				panic(dtnqLniI)
			}
			vtPApHcy.Set("scrips", tBODkYoo["data"])
		} else {
			vtPApHcy.Set(KeyStatus, StatNotOK)
			vtPApHcy.Set(KeyType, RespOpc)
			vtPApHcy.Set(KeyMsg, RVFailed)
			vtPApHcy.Set(KeyStatCode, 11040)
		}
		return iGIXyQRF(vtPApHcy)
	}
	return nil
}

// --- mapping helpers (shared by v1.5/v2.0 dynamic loaders) ---

func osgXgZTB(syXAcpUj []any, kaJKiDEU string) int {
	for zSdrsoNt, jfPWiwuL := range syXAcpUj {
		if aVjQTwzD, zmdzklLf := jfPWiwuL.(string); zmdzklLf && aVjQTwzD == kaJKiDEU {
			return zSdrsoNt
		}
	}
	return -1
}

func gAWukZRt(jfPWiwuL any) []any {
	if lmMXQRCL, zmdzklLf := jfPWiwuL.([]any); zmdzklLf {
		return lmMXQRCL
	}
	return nil
}

func eegOHvbr(jfPWiwuL any) map[string]any {
	if zCUwlrEH, zmdzklLf := jfPWiwuL.(map[string]any); zmdzklLf {
		return zCUwlrEH
	}
	return nil
}

func wZSrLooY(jfPWiwuL any) int {
	switch zAdDRFpX := jfPWiwuL.(type) {
	case float64:
		return int(zAdDRFpX)
	case int:
		return zAdDRFpX
	}
	return 0
}
