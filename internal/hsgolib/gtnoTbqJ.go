// hsenhancedwebsocket.go ← enhancedWebSocket.ts
//
// Thin wrapper over the underlying *websocket.Conn that adds a stable hashCode
// for log correlation across reconnects (the JS HSMWebSocketWrapper). The HSI
// equivalent is built inline in the hsi subpackage.
package hsgolib

import (
	"sync/atomic"

	"github.com/coder/websocket"
)

var boaLUECb int64

// wsConn wraps an HSM market-data connection.
type joDRRjtr struct {
	hDGtGUZx     *websocket.Conn
	xvXqOsMy string
}

func odAGyuSh(hDGtGUZx *websocket.Conn) *joDRRjtr {
	zAdDRFpX := atomic.AddInt64(&boaLUECb, 1)
	return &joDRRjtr{hDGtGUZx: hDGtGUZx, xvXqOsMy: "HSM-WS" + ziYLPlVK(zAdDRFpX)}
}

func (squqkHXM *joDRRjtr) GetHashCode() string { return squqkHXM.xvXqOsMy }

func ziYLPlVK(zAdDRFpX int64) string { return eyvqJxhv(int(zAdDRFpX)) }
