// hswebsocket.go ← hsWebSocket.ts : the singleton HSM transport + public API.
//
// JSON-string in / JSON-string out, exactly like the JS SDK: Send(jsonString)
// and the OnMessage(jsonString) callback. A single read goroutine drives the
// handshake (version detection), data parsing, and callback dispatch — mirroring
// JS's serial onmessage. Every async boundary is recover-guarded; corruption
// disconnects with the JS close codes (4000/4001/4002/4003/4099).
package hsgolib

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const lbMXsJUk = 16 * 1024 * 1024 // batch snapshots can be large

// HSWebSocket is the singleton market-data transport.
type HSWebSocket struct {
	url     string
	hDGtGUZx    *joDRRjtr
	nExDoHwX  sync.Mutex // guards conn + connect/close lifecycle
	uwgTeoYY sync.Mutex // serializes socket writes (coder/websocket: one writer)

	eosZbhCm atomic.Bool

	lzqmemFc   Parser
	csiQgVuN   BinRequester
	wbpBygiE      bool
	aejKvUTU bool

	tljxpdQD  string
	utTqEgPR int

	dcoAMQoc map[string][]int
	xFklRQhj    []string // scrip keys in stage order (JS Object.keys parity)
	kVkDxNBQ               int
	hsKoZaRo           int
	xVgRNqzZ       int
	bmsiZsyQ            int
	vyoGIaEj      map[string][]int
	ayqXfylP        bool

	pLplwNKS bool
	jbgLuBEQ int64

	cYODHsym *ByteBuffer

	jAtmgJwg int64
	uknbkyiD          int64

	fQKUgfdb context.CancelFunc
	// curDetach flags the live read-loop as "replaced". When Connect cleans up a
	// previous connection it flips the old loop's flag so that loop's terminal
	// handleClose fires neither OnClose nor a state-clobbering reset — reproducing
	// JS's callback-blanking (onopen/onmessage/onclose/onerror = {} before close).
	meHvEqFE *atomic.Bool

	log *HSLogger

	// pendingAuth is the connection (auth) request JSON to send automatically the
	// moment the socket opens. It is set by ConnectWithXAccessToken/ConnectWithJwt
	// so that connect and authenticate happen in a SINGLE call (like the Dart/Python
	// SDKs) instead of the app sending the "cn" itself. Empty = no auto-auth.
	qLvPlnhK string

	// callbacks (mirror the JS onX fields)
	OnOpen    func()
	OnClose   func(jlJdggcD int, ucrZpFle string)
	OnMessage func(string)
	OnError   func(error)
	OnInfo    func(string)
}

var (
	zvOuXkDS *HSWebSocket
	gPyocGom     sync.Once
)

// GetInstance returns the singleton HSWebSocket (← HSWebSocket.getInstance).
func GetInstance() *HSWebSocket {
	gPyocGom.Do(func() {
		zvOuXkDS = &HSWebSocket{
			tljxpdQD:             HSMV10,
			xVgRNqzZ:          SessionUninitialized,
			kVkDxNBQ:                  -1,
			vyoGIaEj:         map[string][]int{},
			jbgLuBEQ: 900000,
			cYODHsym:                 Allocate(0, false),
			csiQgVuN:               NewBinRequest(),
			log:                    GetLogger(),
		}
		zYzHZQzU := zvOuXkDS
		// Wire the v2.0 request builder's reqId/session accessors to this singleton.
		uDWStEUz = func() int { zYzHZQzU.kVkDxNBQ++; return zYzHZQzU.kVkDxNBQ }
		sJmhhreo = func() int { return zYzHZQzU.kVkDxNBQ }
		jiDOQwhh = func() int { return zYzHZQzU.hsKoZaRo }
		pLIZZKxc = func() int { return zYzHZQzU.bmsiZsyQ }
	})
	return zvOuXkDS
}

// Connect opens a new connection, replacing any previous one.
//
// Callbacks (OnOpen) and the read loop are invoked WITHOUT holding connMu: OnOpen
// typically calls Send -> sendRaw, which itself locks connMu, so holding it here
// would self-deadlock. The network Dial also runs outside the lock.
func (zYzHZQzU *HSWebSocket) Connect(url string, oTljKRpX int) {
	zYzHZQzU.nExDoHwX.Lock()
	zYzHZQzU.url = url
	if oTljKRpX <= 0 {
		oTljKRpX = Cfg.DefaultHeartbeatSec
	}
	zYzHZQzU.utTqEgPR = oTljKRpX * 1000
	if zYzHZQzU.hDGtGUZx != nil {
		// Blank the old read-loop's callbacks (detach=true) before closing it, so
		// its terminal onclose cannot fire into or clobber the new connection.
		zYzHZQzU.fihWXokm(1000, "Cleanup previous connection", true)
	}
	zYzHZQzU.nExDoHwX.Unlock()

	hDGtGUZx, _, dtnqLniI := websocket.Dial(context.Background(), url, nil)
	if dtnqLniI != nil {
		zYzHZQzU.log.Fatal("WebSocket not initialized: " + dtnqLniI.Error())
		if zYzHZQzU.OnError != nil {
			zYzHZQzU.OnError(dtnqLniI)
		}
		return
	}
	hDGtGUZx.SetReadLimit(lbMXsJUk)

	zYzHZQzU.nExDoHwX.Lock()
	zYzHZQzU.hDGtGUZx = odAGyuSh(hDGtGUZx)
	uOlzmbRS := &atomic.Bool{}
	zYzHZQzU.meHvEqFE = uOlzmbRS
	zYzHZQzU.eosZbhCm.Store(true)
	zYzHZQzU.uknbkyiD = 0
	zYzHZQzU.cYODHsym = Allocate(0, false)
	hBMqMycD, jZFzSWZw := context.WithCancel(context.Background())
	zYzHZQzU.fQKUgfdb = jZFzSWZw
	yIZjtvIh := zYzHZQzU.hDGtGUZx.xvXqOsMy
	zYzHZQzU.nExDoHwX.Unlock()

	zYzHZQzU.log.InfoWithHashCode("WS-Connection established", yIZjtvIh)
	go zYzHZQzU.gUwhqEOM(hBMqMycD, hDGtGUZx, yIZjtvIh, uOlzmbRS)

	zYzHZQzU.log.InfoWithHashCode("onopen", yIZjtvIh)
	// Combined connect+auth: if an auth request was staged (ConnectWithXAccessToken /
	// ConnectWithJwt), send it now, BEFORE the user's OnOpen — so authentication is
	// automatic and OnOpen stays free for the app (e.g. the bridge notifying a browser).
	if zYzHZQzU.qLvPlnhK != "" {
		zYzHZQzU.Send(zYzHZQzU.qLvPlnhK)
	}
	if zYzHZQzU.OnOpen != nil {
		zYzHZQzU.OnOpen()
	}
}

// ConnectWithXAccessToken opens the socket AND authenticates in one call (x-access
// token), replacing the old two-step "Connect then Send(cn)" flow. userMode ""
// defaults to Cfg.DefaultUserMode; source "" omits the source field. The heartbeat
// uses the SDK default (Cfg.DefaultHeartbeatSec) — like the JS/Dart SDKs, the caller
// does not pass it.
func (zYzHZQzU *HSWebSocket) ConnectWithXAccessToken(url, bxPRvWfe, uuGUWZaF, hFWYTKOh string) {
	if uuGUWZaF == "" {
		uuGUWZaF = Cfg.DefaultUserMode
	}
	if hFWYTKOh != "" {
		zYzHZQzU.qLvPlnhK = fmt.Sprintf(`{"type":"cn","sessionid":%q,"mode":%q,"source":%q}`, bxPRvWfe, uuGUWZaF, hFWYTKOh)
	} else {
		zYzHZQzU.qLvPlnhK = fmt.Sprintf(`{"type":"cn","sessionid":%q,"mode":%q}`, bxPRvWfe, uuGUWZaF)
	}
	zYzHZQzU.Connect(url, 0) // 0 => Cfg.DefaultHeartbeatSec
}

// ReconnectWithXAccessToken mirrors ConnectWithXAccessToken but queues a recn (reconnection)
// request instead of cn — opens the socket and auto-sends recn on open so the server RESUMES
// the session (like the flutter-web reconnect / Dart _connect isReconnection).
func (zYzHZQzU *HSWebSocket) ReconnectWithXAccessToken(url, bxPRvWfe, uuGUWZaF, hFWYTKOh string) {
	if uuGUWZaF == "" {
		uuGUWZaF = Cfg.DefaultUserMode
	}
	zYzHZQzU.qLvPlnhK = fmt.Sprintf(`{"type":"recn","sessionid":%q,"mode":%q,"source":%q}`, bxPRvWfe, uuGUWZaF, hFWYTKOh)
	zYzHZQzU.Connect(url, 0) // 0 => Cfg.DefaultHeartbeatSec
}

// ConnectWithJwt opens the socket AND authenticates in one call (JWT + redis key in
// the Sid field). userMode "" defaults to Cfg.DefaultUserMode. Heartbeat uses the SDK
// default (not passed by the caller), like the JS/Dart SDKs.
func (zYzHZQzU *HSWebSocket) ConnectWithJwt(url, rBcWeWMQ, rrXoZdeb, uuGUWZaF string) {
	if uuGUWZaF == "" {
		uuGUWZaF = Cfg.DefaultUserMode
	}
	zYzHZQzU.qLvPlnhK = fmt.Sprintf(`{"type":"cn","Authorization":%q,"Sid":%q,"mode":%q}`, rBcWeWMQ, rrXoZdeb, uuGUWZaF)
	zYzHZQzU.Connect(url, 0) // 0 => Cfg.DefaultHeartbeatSec
}

func (zYzHZQzU *HSWebSocket) gUwhqEOM(bbbMbAYu context.Context, hDGtGUZx *websocket.Conn, yIZjtvIh string, uOlzmbRS *atomic.Bool) {
	for {
		lLKrHuwF, bqfLQACi, dtnqLniI := hDGtGUZx.Read(bbbMbAYu)
		if dtnqLniI != nil {
			zYzHZQzU.wjNUgozb(dtnqLniI, yIZjtvIh, uOlzmbRS)
			return
		}
		if lLKrHuwF == websocket.MessageBinary {
			zYzHZQzU.dBqOsZdU(bqfLQACi)
		} else {
			zYzHZQzU.mENtVIlR(string(bqfLQACi))
		}
	}
}

func (zYzHZQzU *HSWebSocket) wjNUgozb(dtnqLniI error, yIZjtvIh string, uOlzmbRS *atomic.Bool) {
	if uOlzmbRS.Load() {
		// This read-loop belongs to a connection Connect() replaced; its terminal
		// close must not fire OnClose or clobber the live singleton (JS blanks the
		// old socket's callbacks before closing it).
		return
	}
	zYzHZQzU.eosZbhCm.Store(false)
	zYzHZQzU.ayqXfylP = false
	zYzHZQzU.dcoAMQoc = nil
	zYzHZQzU.xFklRQhj = nil
	zYzHZQzU.vyoGIaEj = map[string][]int{}
	jlJdggcD := websocket.CloseStatus(dtnqLniI)
	ucrZpFle := ""
	cxWlxgkr := true
	if jlJdggcD == -1 {
		jlJdggcD = 1006 // abnormal
		cxWlxgkr = false
	}
	zYzHZQzU.log.InfoWithHashCode(fmt.Sprintf("onclose::CloseCode:%d, Reason:%s, WasClean:%v", jlJdggcD, ucrZpFle, cxWlxgkr), yIZjtvIh)
	if zYzHZQzU.OnClose != nil {
		zYzHZQzU.OnClose(int(jlJdggcD), ucrZpFle)
	}
}

// handleMessage is the read-loop message handler (← onmessage). The outer
// recover is the 4099 safety net.
func (zYzHZQzU *HSWebSocket) dBqOsZdU(bqfLQACi []byte) {
	defer func() {
		if aggVnBHY := recover(); aggVnBHY != nil {
			zYzHZQzU.log.ErrorWithHashCode(fmt.Sprintf("onmessage uncaught: %v", aggVnBHY), zYzHZQzU.yqayZohx())
			if zYzHZQzU.lzqmemFc != nil {
				zYzHZQzU.lzqmemFc.SendLogRequest(fmt.Sprintf("Disconnect (SDK 4099): Uncaught onmessage error: %v", aggVnBHY), zYzHZQzU.cYODHsym)
			}
			zYzHZQzU.Close(4099, "Uncaught onmessage error")
		}
	}()

	tekpiTMb := time.Now().UnixMilli()
	zYzHZQzU.cYODHsym.Assign(bqfLQACi)
	if Cfg.DebugLevel >= DebugLvl3 {
		zYzHZQzU.log.DebugWithHashCode("onmessage", zYzHZQzU.yqayZohx())
		zYzHZQzU.log.Debug(fmt.Sprintf("ArrayBuffer-Size: %d", len(bqfLQACi)))
	}
	if Cfg.DebugLevel >= DebugLvl2 {
		zYzHZQzU.log.Debug(fmt.Sprintf("HSByteBuffer: %v", zYzHZQzU.cYODHsym.Array()))
	}
	var kjwXXvaI any

	if !zYzHZQzU.ayqXfylP || zYzHZQzU.tljxpdQD != HSMV20 {
		amVVUCWk := zYzHZQzU.cYODHsym.GetShort()
		kaeNuigT := zYzHZQzU.cYODHsym.Get()
		if Cfg.DebugLevel >= DebugLvl3 {
			zYzHZQzU.log.Debug("PacketLen:" + eyvqJxhv(amVVUCWk))
			zYzHZQzU.log.Debug("Type:" + eyvqJxhv(kaeNuigT))
		}
		switch kaeNuigT {
		case BinConnectionGbl:
			kjwXXvaI = zYzHZQzU.zbflUXIm()
		case BinReConnectionGbl:
			kjwXXvaI = zYzHZQzU.flumWusc()
		case BinClientMsgs:
			hpfpxiXm := zYzHZQzU.cYODHsym.Get()
			kjwXXvaI = NewOMap().Set(KeyType, RespClientMsgs).Set(KeyMsg, zYzHZQzU.cYODHsym.GetString(hpfpxiXm))
		default:
			kjwXXvaI = zYzHZQzU.lzqmemFc.ParseData(kaeNuigT, zYzHZQzU.cYODHsym, tekpiTMb)
		}
	} else {
		hXgKQrxM := zYzHZQzU.cYODHsym.GetShort()
		var syXAcpUj []*OMap
		var xirUydTC []*OMap
		for zSdrsoNt := 0; zSdrsoNt < hXgKQrxM; zSdrsoNt++ {
			if ckKQTFPa := zYzHZQzU.fPgLEcNp(&syXAcpUj, tekpiTMb, zSdrsoNt); ckKQTFPa {
				return
			}
			if Cfg.DebugLevel >= DebugLvl2 && ppVsKZJj != nil {
				xirUydTC = append(xirUydTC, ppVsKZJj)
			}
		}
		if Cfg.DebugLevel >= DebugLvl2 {
			zYzHZQzU.log.Debug(hGRnhGaq(NewOMap().Set("scripCount", hXgKQrxM).Set("topics", xirUydTC)))
		}
		if len(syXAcpUj) > 0 {
			kjwXXvaI = syXAcpUj
		}
	}

	// Suppress empty/typed-nil responses (e.g. Pong → nil []*OMap): JS `if
	// (jsonResponse)` is false for null, so nothing is emitted for control frames
	// that carry no client payload.
	if syXAcpUj, zmdzklLf := kjwXXvaI.([]*OMap); zmdzklLf && len(syXAcpUj) == 0 {
		kjwXXvaI = nil
	}
	if kjwXXvaI != nil {
		zYzHZQzU.ikHZxonw(kjwXXvaI)
	}
}

// parseTopicIteration handles one topic in the v2.0 batch loop; its recover is
// the 4003 net.
func (zYzHZQzU *HSWebSocket) fPgLEcNp(syXAcpUj *[]*OMap, tekpiTMb int64, zSdrsoNt int) (ckKQTFPa bool) {
	defer func() {
		if aggVnBHY := recover(); aggVnBHY != nil {
			zYzHZQzU.log.ErrorWithHashCode(fmt.Sprintf("Batch loop threw at i=%d: %v", zSdrsoNt, aggVnBHY), zYzHZQzU.yqayZohx())
			if zYzHZQzU.lzqmemFc != nil {
				zYzHZQzU.lzqmemFc.SendLogRequest(fmt.Sprintf("Disconnect (SDK 4003): Batch loop error at i=%d: %v", zSdrsoNt, aggVnBHY), zYzHZQzU.cYODHsym)
			}
			zYzHZQzU.Close(4003, "Batch loop error")
			ckKQTFPa = true
		}
	}()

	xIqwkXMQ := zYzHZQzU.cYODHsym.Get()
	if xIqwkXMQ > 127 {
		xIqwkXMQ = (xIqwkXMQ << 8) | zYzHZQzU.cYODHsym.Get()
		xIqwkXMQ = int(int16(uint16(xIqwkXMQ))) // sign-extend 16-bit
	}

	if xIqwkXMQ == BinV20ClientMsgs {
		hpfpxiXm := zYzHZQzU.cYODHsym.Get()
		zYzHZQzU.ikHZxonw(NewOMap().Set(KeyType, RespClientMsgs).Set(KeyMsg, zYzHZQzU.cYODHsym.GetString(hpfpxiXm)))
		return false
	}

	yTRQesrV := zYzHZQzU.lzqmemFc.ParseData(xIqwkXMQ, zYzHZQzU.cYODHsym, tekpiTMb)
	if !zYzHZQzU.eosZbhCm.Load() { // parser disconnected mid-frame → stop processing
		return true
	}
	if yTRQesrV != nil {
		*syXAcpUj = append(*syXAcpUj, yTRQesrV...)
	}
	return false
}

// handleConnectionGbl decodes the CONNECTION_GBL handshake and selects the parser
// version (← onmessage CONNECTION_GBL case).
func (zYzHZQzU *HSWebSocket) zbflUXIm() []*OMap {
	zYzHZQzU.kVkDxNBQ = -1 // resetReqId
	vtPApHcy := NewOMap()
	zYzHZQzU.ayqXfylP = true

	zkJYJOEx := zYzHZQzU.cYODHsym.Get()
	_ = zYzHZQzU.cYODHsym.Get() // fId
	oqDfBJEu := zYzHZQzU.cYODHsym.GetShort()
	rtToIfQa := zYzHZQzU.cYODHsym.GetString(oqDfBJEu)

	if rtToIfQa != BinRespStatOK {
		vtPApHcy.Set(KeyStatus, StatNotOK)
		vtPApHcy.Set(KeyType, RespConn)
		vtPApHcy.Set(KeyMsg, RVFailed)
		vtPApHcy.Set(KeyStatCode, CodeConnectionFailed)
		zYzHZQzU.Close(1000, "Connection failed")
		return []*OMap{vtPApHcy}
	}

	vtPApHcy.Set(KeyStatus, StatOK)
	vtPApHcy.Set(KeyType, RespConn)
	vtPApHcy.Set(KeyMsg, RVSuccessful)
	vtPApHcy.Set(KeyStatCode, CodeSuccess)

	if zkJYJOEx < 2 {
		zYzHZQzU.log.Error("AckCount is unavailable")
		return []*OMap{vtPApHcy}
	}

	_ = zYzHZQzU.cYODHsym.Get() // fId
	oqDfBJEu = zYzHZQzU.cYODHsym.GetShort()
	switch oqDfBJEu {
	case 4:
		zYzHZQzU.bmsiZsyQ = zYzHZQzU.cYODHsym.GetInt()
	case 2:
		zYzHZQzU.bmsiZsyQ = zYzHZQzU.cYODHsym.GetShort()
	default:
		zYzHZQzU.bmsiZsyQ = zYzHZQzU.cYODHsym.Get()
	}
	if Cfg.DebugLevel >= DebugLvl3 {
		zYzHZQzU.log.Debug("AckCount:" + eyvqJxhv(zYzHZQzU.bmsiZsyQ))
	}

	if zkJYJOEx < 3 {
		// v1.0 — default mappings.
		zYzHZQzU.dvoclgqf(HSMV10, 0)
		vtPApHcy.Set(KeyServerType, HSMV10)
		zYzHZQzU.aejKvUTU = false
		// JS wraps loadMappings(null) in try/catch → disconnect 4002 on throw.
		if dtnqLniI := zYzHZQzU.lzqmemFc.LoadMappings(nil); dtnqLniI != nil {
			zYzHZQzU.log.ErrorWithHashCode("loadMappings(null) threw: "+dtnqLniI.Error(), zYzHZQzU.yqayZohx())
			zYzHZQzU.lzqmemFc.SendLogRequest("Disconnect (SDK 4002): loadMappings(null) failed: "+dtnqLniI.Error(), zYzHZQzU.cYODHsym)
			zYzHZQzU.Close(4002, "loadMappings(null) failed")
			return nil
		}
		zYzHZQzU.lzqmemFc.StartPingInterval()
		return []*OMap{vtPApHcy}
	}

	_ = zYzHZQzU.cYODHsym.Get() // fId
	oqDfBJEu = zYzHZQzU.cYODHsym.GetShort()
	ovxNAZew := zYzHZQzU.cYODHsym.GetString(oqDfBJEu)
	if Cfg.DebugLevel >= DebugLvl3 {
		zYzHZQzU.log.Debug("Mapping received")
	}
	kQnqlMip := zYzHZQzU.xlsvLrOB(ovxNAZew)
	if kQnqlMip == nil {
		zYzHZQzU.log.ErrorWithHashCode("convertMappingsStringToJSON returned empty mapping", zYzHZQzU.yqayZohx())
		zYzHZQzU.Close(4002, "Invalid server mappings")
		return nil
	}

	if zkJYJOEx >= 5 {
		_ = zYzHZQzU.cYODHsym.Get()
		_ = zYzHZQzU.cYODHsym.GetShort()
		Cfg.MaxScripsPerConn = zYzHZQzU.cYODHsym.GetInt()
		vtPApHcy.Set(KeyMaxScripsPerConn, Cfg.MaxScripsPerConn)
		if Cfg.DebugLevel >= DebugLvl3 {
			zYzHZQzU.log.Debug("Max Scrip Per Connection : " + eyvqJxhv(Cfg.MaxScripsPerConn))
		}

		_ = zYzHZQzU.cYODHsym.Get()
		_ = zYzHZQzU.cYODHsym.GetShort()
		Cfg.MaxScripsPerReq = zYzHZQzU.cYODHsym.GetInt()
		vtPApHcy.Set(KeyMaxScripsPerReq, Cfg.MaxScripsPerReq)
		if Cfg.DebugLevel >= DebugLvl3 {
			zYzHZQzU.log.Debug("Max Scrip Per Subs : " + eyvqJxhv(Cfg.MaxScripsPerReq))
		}

		if zkJYJOEx >= 7 {
			_ = zYzHZQzU.cYODHsym.Get()
			_ = zYzHZQzU.cYODHsym.GetShort()
			zYzHZQzU.pLplwNKS = zYzHZQzU.cYODHsym.Get() == 1
			if Cfg.DebugLevel >= DebugLvl3 {
				zYzHZQzU.log.Debug(fmt.Sprintf("sendInvalidTopicBuffer:%v", zYzHZQzU.pLplwNKS))
			}

			_ = zYzHZQzU.cYODHsym.Get()
			_ = zYzHZQzU.cYODHsym.GetShort()
			zYzHZQzU.jbgLuBEQ = int64(zYzHZQzU.cYODHsym.GetInt()) * 60000
			if Cfg.DebugLevel >= DebugLvl3 {
				zYzHZQzU.log.Debug(fmt.Sprintf("InvalidTopicCooldown :%d minutes", zYzHZQzU.jbgLuBEQ/60000))
			}
		}
	}

	version := HSMV15
	ilGcArNb := int64(0)
	if zYzHZQzU.eheYzmrL(jZJLzdME(kQnqlMip["protocol"])) {
		version = HSMV20
		ilGcArNb = int64(wZSrLooY(kQnqlMip["constTmSec"]))
	}
	zYzHZQzU.dvoclgqf(version, ilGcArNb)
	vtPApHcy.Set(KeyServerType, version)
	zYzHZQzU.aejKvUTU = true

	if dtnqLniI := zYzHZQzU.lzqmemFc.LoadMappings(kQnqlMip); dtnqLniI != nil {
		zYzHZQzU.log.ErrorWithHashCode("loadMappings threw: "+dtnqLniI.Error(), zYzHZQzU.yqayZohx())
		zYzHZQzU.lzqmemFc.SendLogRequest("Disconnect (SDK 4002): loadMappings failed: "+dtnqLniI.Error(), zYzHZQzU.cYODHsym)
		zYzHZQzU.Close(4002, "loadMappings failed")
		return nil
	}

	zYzHZQzU.lzqmemFc.StartPingInterval()
	return []*OMap{vtPApHcy}
}

func (zYzHZQzU *HSWebSocket) flumWusc() []*OMap {
	vtPApHcy := NewOMap()
	zYzHZQzU.cYODHsym.GetShort() // skip reqId
	rtToIfQa := zYzHZQzU.cYODHsym.GetString(1)
	if rtToIfQa != BinRespStatOK {
		vtPApHcy.Set(KeyStatus, StatNotOK)
		vtPApHcy.Set(KeyType, RespConn)
		vtPApHcy.Set(KeyMsg, RVFailed)
		vtPApHcy.Set(KeyStatCode, CodeConnectionFailed)
		zYzHZQzU.Close(1000, "Reconnection failed")
		return []*OMap{vtPApHcy}
	}

	zYzHZQzU.xVgRNqzZ = zYzHZQzU.cYODHsym.Get()
	zYzHZQzU.cYODHsym.GetShort() // skip reqId
	zYzHZQzU.hsKoZaRo = zYzHZQzU.cYODHsym.GetInt()

	vtPApHcy.Set(KeyStatus, StatOK)
	if zYzHZQzU.xVgRNqzZ == SessionNew {
		vtPApHcy.Set(KeyType, RespConn)
	} else {
		vtPApHcy.Set(KeyType, RespReConn)
	}
	if zYzHZQzU.xVgRNqzZ == SessionJoin {
		vtPApHcy.Set(KeyServerType, zYzHZQzU.tljxpdQD)
		zYzHZQzU.ayqXfylP = true
	}
	vtPApHcy.Set(KeyMsg, RVSuccessful)
	vtPApHcy.Set(KeyStatCode, CodeSuccess)

	if zYzHZQzU.lzqmemFc != nil {
		zYzHZQzU.lzqmemFc.SetNewWebSocketConnection()
		zYzHZQzU.lzqmemFc.StartPingInterval()
	}
	return []*OMap{vtPApHcy}
}

// setupParser builds the parser + request builder for the detected version.
func (zYzHZQzU *HSWebSocket) dvoclgqf(version string, ilGcArNb int64) {
	stYKGtwM := NewMappingHandler()
	switch version {
	case HSMV20:
		zYzHZQzU.wbpBygiE = true
		zYzHZQzU.csiQgVuN = NewBinRequest20()
		zYzHZQzU.qZStkGXs()
		zYzHZQzU.lzqmemFc = icyikcvI(zYzHZQzU, stYKGtwM, zYzHZQzU.bmsiZsyQ, zYzHZQzU.utTqEgPR, ilGcArNb, 0)
	case HSMV15:
		zYzHZQzU.wbpBygiE = false
		zYzHZQzU.csiQgVuN = NewBinRequest15()
		zYzHZQzU.lzqmemFc = yNpzfpjR(zYzHZQzU, stYKGtwM, zYzHZQzU.bmsiZsyQ, zYzHZQzU.utTqEgPR)
	default:
		zYzHZQzU.wbpBygiE = false
		zYzHZQzU.csiQgVuN = NewBinRequest()
		zYzHZQzU.lzqmemFc = yzgaVvtD(zYzHZQzU, stYKGtwM, zYzHZQzU.bmsiZsyQ, zYzHZQzU.utTqEgPR)
	}
	zYzHZQzU.tljxpdQD = version
}

func (zYzHZQzU *HSWebSocket) xlsvLrOB(kaJKiDEU string) map[string]any {
	if kaJKiDEU == "" {
		zYzHZQzU.log.Fatal("Invalid Mappings for lite-mode")
		return nil
	}
	var zCUwlrEH map[string]any
	// JS convertMappingsStringToJSON does JSON.parse(str): malformed (non-empty)
	// JSON THROWS → onmessage → disconnect 4099. Only the empty-string case above
	// returns null → 4002. Mirror that split: panic on parse failure here.
	if dtnqLniI := json.Unmarshal([]byte(kaJKiDEU), &zCUwlrEH); dtnqLniI != nil {
		panic(dtnqLniI)
	}
	return zCUwlrEH
}

func (zYzHZQzU *HSWebSocket) eheYzmrL(version string) bool {
	aIldfpre := strings.Split(version, ".")
	if len(aIldfpre) == 0 {
		return false
	}
	bEBTlqPs := 0
	fmt.Sscanf(aIldfpre[0], "%d", &bEBTlqPs)
	return bEBTlqPs >= 2
}

// --- emit ---

func (zYzHZQzU *HSWebSocket) ikHZxonw(jfPWiwuL any) {
	kQwQkkgK := hGRnhGaq(jfPWiwuL) // ordered, no-HTML-escape (JS JSON.stringify parity)
	if Cfg.DebugLevel >= DebugLvl1 {
		zYzHZQzU.log.Debug(kQwQkkgK)
	}
	zYzHZQzU.mENtVIlR(kQwQkkgK)
}

// emitToClient dispatches to the host callback; a host panic must not disconnect.
func (zYzHZQzU *HSWebSocket) mENtVIlR(kQwQkkgK string) {
	defer func() {
		if aggVnBHY := recover(); aggVnBHY != nil {
			zYzHZQzU.log.Error(fmt.Sprintf("onMessage consumer callback threw: %v", aggVnBHY))
		}
	}()
	if zYzHZQzU.OnMessage != nil {
		zYzHZQzU.OnMessage(kQwQkkgK)
	}
}

// --- parserTransport implementation ---

func (zYzHZQzU *HSWebSocket) Close(jlJdggcD int, ucrZpFle string) {
	zYzHZQzU.nExDoHwX.Lock()
	defer zYzHZQzU.nExDoHwX.Unlock()
	zYzHZQzU.log.Info(fmt.Sprintf("close-%s", ucrZpFle))
	zYzHZQzU.fihWXokm(jlJdggcD, ucrZpFle, false)
}

func (zYzHZQzU *HSWebSocket) fihWXokm(jlJdggcD int, ucrZpFle string, uOlzmbRS bool) {
	if uOlzmbRS && zYzHZQzU.meHvEqFE != nil {
		zYzHZQzU.meHvEqFE.Store(true) // blank the outgoing read-loop's callbacks (JS parity)
	}
	if zYzHZQzU.lzqmemFc != nil {
		zYzHZQzU.lzqmemFc.StopPing()
	}
	if zYzHZQzU.fQKUgfdb != nil {
		zYzHZQzU.fQKUgfdb()
		zYzHZQzU.fQKUgfdb = nil
	}
	if zYzHZQzU.hDGtGUZx != nil {
		zYzHZQzU.log.InfoWithHashCode(fmt.Sprintf("closing the connection, code=%d reason=%s", jlJdggcD, ucrZpFle), zYzHZQzU.hDGtGUZx.xvXqOsMy)
		_ = zYzHZQzU.hDGtGUZx.hDGtGUZx.Close(websocket.StatusCode(jlJdggcD), ucrZpFle)
		zYzHZQzU.hDGtGUZx = nil
	}
	zYzHZQzU.eosZbhCm.Store(false)
	zYzHZQzU.ayqXfylP = false
}

func (zYzHZQzU *HSWebSocket) SendInvalidTopicBuffer() bool  { return zYzHZQzU.pLplwNKS }
func (zYzHZQzU *HSWebSocket) InvalidTopicCooldownMs() int64 { return zYzHZQzU.jbgLuBEQ }
func (zYzHZQzU *HSWebSocket) jwcizBuX() bool                  { return zYzHZQzU.eosZbhCm.Load() }
func (zYzHZQzU *HSWebSocket) yqayZohx() string {
	if zYzHZQzU.hDGtGUZx != nil {
		return zYzHZQzU.hDGtGUZx.xvXqOsMy
	}
	return ""
}

func (zYzHZQzU *HSWebSocket) bESBtNre(bqfLQACi []byte) {
	zYzHZQzU.nExDoHwX.Lock()
	hDGtGUZx := zYzHZQzU.hDGtGUZx
	zYzHZQzU.nExDoHwX.Unlock()
	if hDGtGUZx == nil || !zYzHZQzU.eosZbhCm.Load() {
		return
	}
	zYzHZQzU.uwgTeoYY.Lock()
	dtnqLniI := hDGtGUZx.hDGtGUZx.Write(context.Background(), websocket.MessageBinary, bqfLQACi)
	zYzHZQzU.uwgTeoYY.Unlock()
	if dtnqLniI != nil {
		zYzHZQzU.log.Error("sendRaw failed: " + dtnqLniI.Error())
	}
}

// IsConnected reports whether the socket is open.
func (zYzHZQzU *HSWebSocket) IsConnected() bool { return zYzHZQzU.eosZbhCm.Load() }

// SetMultiPrecisionFlag toggles always-send multiplier/precision.
func (zYzHZQzU *HSWebSocket) SetMultiPrecisionFlag(jfPWiwuL bool) { Cfg.SendMultiplierAndPrecisionAlways = jfPWiwuL }

// SetTradingSymbolFlag toggles always-send trading symbol.
func (zYzHZQzU *HSWebSocket) SetTradingSymbolFlag(jfPWiwuL bool) { Cfg.SendTradingSymbolAlways = jfPWiwuL }

func (zYzHZQzU *HSWebSocket) dLejLqhp() bool { return zYzHZQzU.wbpBygiE }

// Send is the outbound JSON-string API (← HSWebSocket.send). Runs outside the
// read loop, so the whole body is recover-guarded: a bad request is logged and
// dropped, never thrown into the host app.
func (zYzHZQzU *HSWebSocket) Send(gDpGgscB string) {
	defer func() {
		if aggVnBHY := recover(); aggVnBHY != nil {
			zYzHZQzU.log.Error(fmt.Sprintf("send() failed for request %q: %v", gDpGgscB, aggVnBHY))
		}
	}()

	var fXHHxYpx map[string]any
	if dtnqLniI := json.Unmarshal([]byte(gDpGgscB), &fXHHxYpx); dtnqLniI != nil {
		zYzHZQzU.log.Error("send() invalid JSON: " + dtnqLniI.Error())
		return
	}
	kaeNuigT := jZJLzdME(fXHHxYpx[JKType])
	imywTsoO := wZSrLooY(fXHHxYpx[JKChannelNum])
	peqaekub := uElOlygq(fXHHxYpx[JKChannelNums])

	var pKPLfiHs []byte
	var agZzPdHH string

	switch kaeNuigT {
	case ReqConnection:
		dlcHSWmK := zRcOXbYQ(fXHHxYpx, JKMode, Cfg.DefaultUserMode)
		if _, zmdzklLf := fXHHxYpx[JKSessionID]; zmdzklLf {
			if _, lqoeqKSr := fXHHxYpx[JKSource]; lqoeqKSr {
				pKPLfiHs = zYzHZQzU.csiQgVuN.PrepareConnectionSessionRequest(jZJLzdME(fXHHxYpx[JKSessionID]), dlcHSWmK, "-"+jZJLzdME(fXHHxYpx[JKSource]))
			} else {
				pKPLfiHs = zYzHZQzU.csiQgVuN.PrepareConnectionSessionRequest(jZJLzdME(fXHHxYpx[JKSessionID]), dlcHSWmK, "")
			}
		} else if _, zmdzklLf := fXHHxYpx[JKAuthorization]; zmdzklLf {
			if _, gOcaEbUU := fXHHxYpx[JKSid]; gOcaEbUU {
				pKPLfiHs = zYzHZQzU.csiQgVuN.PrepareConnectionJwtRedisRequest(jZJLzdME(fXHHxYpx[JKAuthorization]), jZJLzdME(fXHHxYpx[JKSid]), dlcHSWmK)
			}
		} else {
			zYzHZQzU.log.Error("Invalid conn mode !")
		}

	case ReqReConnection:
		dlcHSWmK := zRcOXbYQ(fXHHxYpx, JKMode, Cfg.DefaultUserMode)
		pKPLfiHs = zYzHZQzU.csiQgVuN.PrepareReconnectionRequest(jZJLzdME(fXHHxYpx[JKSessionID]), dlcHSWmK, "-"+jZJLzdME(fXHHxYpx[JKSource]))

	case ReqScripSubs, ReqIndexSubs, ReqDepthSubs, ReqScripUnsubs, ReqIndexUnsubs, ReqDepthUnsubs:
		nxaWxEZA := jZJLzdME(fXHHxYpx[JKScrips])
		mfbqfyTH := jXaByppN[kaeNuigT].Type
		if zYzHZQzU.eVsmzyUt(nxaWxEZA, kaeNuigT, imywTsoO, mfbqfyTH) {
			if zYzHZQzU.dLejLqhp() {
				pKPLfiHs = zYzHZQzU.csiQgVuN.PrepareSubsRequestWithTopicId(kaeNuigT, nxaWxEZA, imywTsoO, zYzHZQzU.lzqmemFc)
			} else {
				pKPLfiHs = zYzHZQzU.csiQgVuN.PrepareSubsUnSubsRequest(kaeNuigT, nxaWxEZA, imywTsoO)
			}
		}

	case ReqChannelPause, ReqChannelResume:
		pKPLfiHs = zYzHZQzU.csiQgVuN.PrepareChannelRequest(kaeNuigT, peqaekub)

	case ReqSnapMW, ReqSnapDP, ReqSnapIF:
		nxaWxEZA := jZJLzdME(fXHHxYpx[JKScrips])
		if zYzHZQzU.nULDqWKA(nxaWxEZA) {
			pKPLfiHs = zYzHZQzU.csiQgVuN.PrepareSnapshotRequest(kaeNuigT, nxaWxEZA)
		}

	case ReqOpcSubs:
		pKPLfiHs = zYzHZQzU.csiQgVuN.GetOpChainSubsRequest(kaeNuigT, jZJLzdME(fXHHxYpx[JKOpcKey]),
			int64(wZSrLooY(fXHHxYpx[JKStkPrc])), wZSrLooY(fXHHxYpx[JKHighStk]), wZSrLooY(fXHHxYpx[JKLowStk]), imywTsoO)

	case ReqLite, ReqFull:
		if zYzHZQzU.aejKvUTU {
			pKPLfiHs = zYzHZQzU.csiQgVuN.PrepareLiteChannelRequest(kaeNuigT, peqaekub)
		}

	case ReqChannelUnsubs:
		if zYzHZQzU.dLejLqhp() {
			pKPLfiHs = zYzHZQzU.csiQgVuN.PrepareUnSubsUsingChannelRequest(kaeNuigT, peqaekub)
		}

	case ReqLog:
		// no-op (server-driven log enable)

	case ReqStr:
		agZzPdHH = jZJLzdME(fXHHxYpx[JKScrips])

	case ReqAddBatchScrip:
		zYzHZQzU.lWStvAxs("sf", jZJLzdME(fXHHxYpx[JKScrips]), peqaekub)
		return
	case ReqAddBatchIndex:
		zYzHZQzU.lWStvAxs("if", jZJLzdME(fXHHxYpx[JKScrips]), peqaekub)
		return
	case ReqAddBatchDepth:
		zYzHZQzU.lWStvAxs("dp", jZJLzdME(fXHHxYpx[JKScrips]), peqaekub)
		return
	case ReqClearBatch:
		zYzHZQzU.qZStkGXs()
		return

	case ReqBatchSubs, ReqBatchUnsubs:
		pKPLfiHs = zYzHZQzU.csiQgVuN.PrepareBatchSubsUnSubsRequest(kaeNuigT, zYzHZQzU.dcoAMQoc, zYzHZQzU.xFklRQhj, zYzHZQzU.lzqmemFc)
		zYzHZQzU.qZStkGXs()
	}

	if agZzPdHH != "" {
		zYzHZQzU.xlDLXqsm(agZzPdHH)
		return
	}
	if pKPLfiHs != nil {
		zYzHZQzU.bESBtNre(pKPLfiHs)
	} else {
		// JS logs this at FATAL (fatalWithHashCode), not error.
		zYzHZQzU.log.FatalWithHashCode("Invalid Request: "+gDpGgscB, zYzHZQzU.yqayZohx())
	}
}

func (zYzHZQzU *HSWebSocket) xlDLXqsm(kaJKiDEU string) {
	zYzHZQzU.nExDoHwX.Lock()
	hDGtGUZx := zYzHZQzU.hDGtGUZx
	zYzHZQzU.nExDoHwX.Unlock()
	if hDGtGUZx == nil || !zYzHZQzU.eosZbhCm.Load() {
		return
	}
	zYzHZQzU.uwgTeoYY.Lock()
	_ = hDGtGUZx.hDGtGUZx.Write(context.Background(), websocket.MessageText, []byte(kaJKiDEU))
	zYzHZQzU.uwgTeoYY.Unlock()
}

func (zYzHZQzU *HSWebSocket) lWStvAxs(kLWuSvTs, nxaWxEZA string, peqaekub []int) {
	if zYzHZQzU.dcoAMQoc == nil {
		zYzHZQzU.dcoAMQoc = map[string][]int{}
	}
	for _, kaJKiDEU := range strings.Split(nxaWxEZA, "&") {
		gksBXVAd := kLWuSvTs + "|" + kaJKiDEU
		wsRRuTdh, lpbxsQhy := zYzHZQzU.dcoAMQoc[gksBXVAd]
		if !lpbxsQhy {
			// Record first-seen order so the batch frame's scrip/topicId ordering
			// is deterministic and matches JS's Object.keys insertion order.
			zYzHZQzU.xFklRQhj = append(zYzHZQzU.xFklRQhj, gksBXVAd)
		}
		for _, ipZueixV := range peqaekub {
			if !kutNUoeU(wsRRuTdh, ipZueixV) {
				wsRRuTdh = append(wsRRuTdh, ipZueixV)
			}
		}
		zYzHZQzU.dcoAMQoc[gksBXVAd] = wsRRuTdh
	}
}

// clearStagedBatch resets both the staged map and its order slice.
func (zYzHZQzU *HSWebSocket) qZStkGXs() {
	zYzHZQzU.dcoAMQoc = map[string][]int{}
	zYzHZQzU.xFklRQhj = nil
}

var eZvrSWcx = map[string]string{
	ReqScripSubs:   "sf|",
	ReqScripUnsubs: "sf|",
	ReqIndexSubs:   "if|",
	ReqIndexUnsubs: "if|",
	ReqDepthSubs:   "dp|",
	ReqDepthUnsubs: "dp|",
}

func (zYzHZQzU *HSWebSocket) eVsmzyUt(nxaWxEZA, gzCipTRg string, imywTsoO, kwydipYC int) bool {
	syXAcpUj := strings.Split(nxaWxEZA, "&")
	if len(syXAcpUj) > Cfg.MaxScripsPerReq {
		zYzHZQzU.log.Error(fmt.Sprintf("Maximum scrips allowed per request is %d", Cfg.MaxScripsPerReq))
		return false
	}
	kLWuSvTs, zmdzklLf := eZvrSWcx[gzCipTRg]
	if !zmdzklLf {
		zYzHZQzU.log.Error("Unknown scripType: " + gzCipTRg)
		return false
	}
	mVGENdob := make([]string, len(syXAcpUj))
	for zSdrsoNt, kaJKiDEU := range syXAcpUj {
		mVGENdob[zSdrsoNt] = kLWuSvTs + kaJKiDEU
	}
	if kwydipYC == BinUnsubscribeType {
		zYzHZQzU.vRXivyXn(mVGENdob, imywTsoO, true)
		return true
	}
	pirueADY := 0
	for _, kaJKiDEU := range mVGENdob {
		if _, lrLOdGRr := zYzHZQzU.vyoGIaEj[kaJKiDEU]; !lrLOdGRr {
			pirueADY++
		}
	}
	if len(zYzHZQzU.vyoGIaEj)+pirueADY > Cfg.MaxScripsPerConn {
		zYzHZQzU.log.Error(fmt.Sprintf("Maximum scrips allowed per connection is %d. Scrips subscribed: %d", Cfg.MaxScripsPerConn, len(zYzHZQzU.vyoGIaEj)))
		return false
	}
	zYzHZQzU.vRXivyXn(mVGENdob, imywTsoO, false)
	return true
}

func (zYzHZQzU *HSWebSocket) nULDqWKA(nxaWxEZA string) bool {
	if len(strings.Split(nxaWxEZA, "&")) > Cfg.MaxScripsPerReq {
		zYzHZQzU.log.Error(fmt.Sprintf("Maximum scrips allowed per request is %d", Cfg.MaxScripsPerReq))
		return false
	}
	return true
}

func (zYzHZQzU *HSWebSocket) vRXivyXn(nxaWxEZA []string, imywTsoO int, wCHaLSKl bool) {
	if wCHaLSKl {
		for _, kaJKiDEU := range nxaWxEZA {
			gpmlDEuS, zmdzklLf := zYzHZQzU.vyoGIaEj[kaJKiDEU]
			if !zmdzklLf {
				continue
			}
			tzgcxVxK := gpmlDEuS[:0:0]
			for _, ipZueixV := range gpmlDEuS {
				if ipZueixV != imywTsoO {
					tzgcxVxK = append(tzgcxVxK, ipZueixV)
				}
			}
			if len(tzgcxVxK) == 0 {
				delete(zYzHZQzU.vyoGIaEj, kaJKiDEU)
			} else {
				zYzHZQzU.vyoGIaEj[kaJKiDEU] = tzgcxVxK
			}
		}
		return
	}
	for _, kaJKiDEU := range nxaWxEZA {
		gpmlDEuS, zmdzklLf := zYzHZQzU.vyoGIaEj[kaJKiDEU]
		if !zmdzklLf {
			zYzHZQzU.vyoGIaEj[kaJKiDEU] = []int{imywTsoO}
		} else if !kutNUoeU(gpmlDEuS, imywTsoO) {
			zYzHZQzU.vyoGIaEj[kaJKiDEU] = append(gpmlDEuS, imywTsoO)
		}
	}
}

// --- small helpers ---

func uElOlygq(jfPWiwuL any) []int {
	lmMXQRCL, zmdzklLf := jfPWiwuL.([]any)
	if !zmdzklLf {
		return nil
	}
	gzhmxKOx := make([]int, 0, len(lmMXQRCL))
	for _, tkEyRcOe := range lmMXQRCL {
		gzhmxKOx = append(gzhmxKOx, wZSrLooY(tkEyRcOe))
	}
	return gzhmxKOx
}

func zRcOXbYQ(zCUwlrEH map[string]any, gksBXVAd, xRdYVGSw string) string {
	if jfPWiwuL, zmdzklLf := zCUwlrEH[gksBXVAd]; zmdzklLf {
		if kaJKiDEU, zmdzklLf := jfPWiwuL.(string); zmdzklLf {
			return kaJKiDEU
		}
	}
	return xRdYVGSw
}

func kutNUoeU(kaJKiDEU []int, jfPWiwuL int) bool {
	for _, tkEyRcOe := range kaJKiDEU {
		if tkEyRcOe == jfPWiwuL {
			return true
		}
	}
	return false
}
