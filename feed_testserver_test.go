// Copyright (c) 2026 Truestock
// SPDX-License-Identifier: MIT

package highopenapi

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// The fake datafeed: a real local WebSocket server speaking the binary
// protocol, version 2.0, that the vendored library decodes. It stands in for
// the real host; what the real server sends is not verified by these tests.

// FeedTestServer is an httptest.Server that upgrades every request.
type FeedTestServer struct {
	*httptest.Server

	mu    sync.Mutex
	conns []*websocket.Conn
}

// StartFeedTestServer starts a FeedTestServer. handle owns one connection.
func StartFeedTestServer(handle func(ctx context.Context, conn *websocket.Conn)) *FeedTestServer {
	fts := &FeedTestServer{}
	fts.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		fts.mu.Lock()
		fts.conns = append(fts.conns, conn)
		fts.mu.Unlock()
		handle(r.Context(), conn)
	}))
	return fts
}

// WSURL is the server's URL as a ws:// URL, suitable for Options.WSBaseURL.
func (fts *FeedTestServer) WSURL() string {
	return "ws" + strings.TrimPrefix(fts.Server.URL, "http")
}

// Close closes every accepted connection and shuts the server down.
func (fts *FeedTestServer) Close() {
	fts.mu.Lock()
	conns := append([]*websocket.Conn(nil), fts.conns...)
	fts.mu.Unlock()
	for _, c := range conns {
		_ = c.CloseNow()
	}
	fts.Server.Close()
}

// FakeRequest is one decoded client request.
type FakeRequest struct {
	Type     string // "sub", "unsub", "snap" or "mode"
	Scrips   []string
	Channel  int
	Channels []int // "mode" only
	Full     bool  // "mode" only
}

func (r FakeRequest) String() string {
	switch r.Type {
	case "mode":
		return fmt.Sprintf("mode %v full=%t", r.Channels, r.Full)
	case "snap":
		return "snap " + strings.Join(r.Scrips, "&")
	}
	return fmt.Sprintf("%s ch%d %s", r.Type, r.Channel, strings.Join(r.Scrips, "&"))
}

// FakeFeedConn is one client connection to the fake datafeed.
type FakeFeedConn struct {
	ctx  context.Context
	conn *websocket.Conn

	mu     sync.Mutex
	topics map[string]int // "sf|nse_cm|2885" -> topic id, as the client assigned it
}

// StartFakeDatafeed starts a fake datafeed. handle owns one connection.
func StartFakeDatafeed(handle func(*FakeFeedConn)) *FeedTestServer {
	return StartFeedTestServer(func(ctx context.Context, conn *websocket.Conn) {
		handle(&FakeFeedConn{ctx: ctx, conn: conn, topics: map[string]int{}})
	})
}

// Auth reads the authentication request and returns its raw bytes.
func (c *FakeFeedConn) Auth() ([]byte, error) {
	_, data, err := c.conn.Read(c.ctx)
	return data, err
}

// Drop cuts the connection without a close handshake.
func (c *FakeFeedConn) Drop() { _ = c.conn.CloseNow() }

// Drain reads until the client goes away, completing its close handshake.
func (c *FakeFeedConn) Drain() {
	for {
		if _, err := c.Next(); err != nil {
			return
		}
	}
}

// Next returns the next subscribe, unsubscribe, snapshot or channel-mode
// request, skipping anything else.
func (c *FakeFeedConn) Next() (FakeRequest, error) {
	for {
		_, data, err := c.conn.Read(c.ctx)
		if err != nil {
			return FakeRequest{}, err
		}
		if request, ok := c.decode(data); ok {
			return request, nil
		}
	}
}

func (c *FakeFeedConn) decode(data []byte) (FakeRequest, bool) {
	if len(data) < 6 {
		return FakeRequest{}, false
	}
	be := binary.BigEndian
	body := data[2:]
	scripArray := func(array []byte, withTopic bool) []string {
		count := int(be.Uint16(array))
		array = array[2:]
		out := make([]string, 0, count)
		for i := 0; i < count; i++ {
			topic := -1
			if withTopic {
				topic = int(be.Uint16(array))
				array = array[2:]
			}
			n := int(array[0])
			out = append(out, string(array[1:1+n]))
			if withTopic {
				c.mu.Lock()
				c.topics[out[i]] = topic
				c.mu.Unlock()
			}
			array = array[1+n:]
		}
		return out
	}
	switch int(int16(be.Uint16(body))) {
	case -32504, -32505: // type, request id (2), long (8), count (1)
		subscribe := int(int16(be.Uint16(body))) == -32504
		rest := body[13:]
		n := int(be.Uint16(rest[1:]))
		request := FakeRequest{Type: "unsub", Scrips: scripArray(rest[3:3+n], subscribe), Channel: int(rest[len(rest)-1])}
		if subscribe {
			request.Type = "sub"
		}
		return request, true
	case -32509: // type, count (1), field id (1), length (2)
		n := int(be.Uint16(body[4:]))
		return FakeRequest{Type: "snap", Scrips: scripArray(body[6:6+n], false)}, true
	case -32512: // type, request id (2), long (8), count, field id, length, bits
		rest := body[13:]
		low := be.Uint32(rest[7:])
		request := FakeRequest{Type: "mode", Full: rest[len(rest)-1] == 70}
		for i := 0; i < 32; i++ {
			if low&(1<<i) != 0 {
				request.Channels = append(request.Channels, i)
			}
		}
		return request, true
	}
	return FakeRequest{}, false
}

// The fake server's field tables. A field's wire id is its position.
type fakeField struct{ fid, name, dataType string }

func fakeText(fid, name string) fakeField { return fakeField{fid, name, "String"} }
func fakeInt(fid, name string) fakeField  { return fakeField{fid, name, "Number"} }
func fakeDec(fid, name string) fakeField  { return fakeField{fid, name, "ConvNumber"} }
func fakeTime(fid, name string) fakeField { return fakeField{fid, name, "timestamp"} }

var fakeHead = []fakeField{fakeText("s0", "e"), fakeText("s1", "tk"), fakeText("s2", "ts")}

var fakeFields = map[string][]fakeField{
	"sf": append(fakeHead[:3:3],
		fakeDec("s105", "ltp"), fakeDec("s121", "c"), fakeInt("s104", "v"), fakeDec("s113", "ap"),
		fakeInt("s122", "oi"), fakeInt("s123", "poi"), fakeDec("s120", "op"),
		fakeDec("s111", "bp"), fakeDec("s112", "sp"), fakeInt("s108", "bq"), fakeInt("s109", "bs"),
		fakeTime("s106", "ltt"), fakeTime("s107", "fdtm")),
	"if": append(fakeHead[:3:3],
		fakeDec("i102", "iv"), fakeDec("i103", "ic"), fakeTime("i104", "tvalue"),
		fakeDec("i105", "highPrice"), fakeDec("i106", "lowPrice"), fakeDec("i107", "openingPrice")),
	"dp": append(fakeHead[:3:3],
		fakeDec("d1", "bp"), fakeDec("d2", "bp1"), fakeDec("d3", "bp4"), fakeDec("d4", "sp"),
		fakeInt("d5", "bq"), fakeInt("d6", "bs"), fakeInt("d7", "bno1"), fakeInt("d8", "sno1")),
}

// The fields the library derives itself, keyed by its own ids.
var fakeDerived = []fakeField{
	fakeDec("f101", "cng"), fakeDec("f102", "nc"), fakeDec("f103", "to"), fakeDec("f104", "cng"), fakeDec("f105", "nc"),
	fakeInt("f106", "mul"), fakeInt("f107", "prec"), fakeInt("f108", "mul"), fakeInt("f109", "prec"),
	fakeInt("f110", "mul"), fakeInt("f111", "prec"),
}

func (c *FakeFeedConn) write(data []byte) error {
	return c.conn.Write(c.ctx, websocket.MessageBinary, data)
}

// handshakeFrame is [length][type 1][body].
func handshakeFrame(body []byte) []byte {
	frame := binary.BigEndian.AppendUint16(nil, uint16(len(body)+1))
	return append(append(frame, 1), body...)
}

func appendItem(dst []byte, value []byte) []byte {
	dst = append(dst, 0) // field id, unused by the client
	dst = binary.BigEndian.AppendUint16(dst, uint16(len(value)))
	return append(dst, value...)
}

// Accept acknowledges the authentication with these limits.
func (c *FakeFeedConn) Accept(maxPerConn, maxPerReq int) error {
	var fields []map[string]any
	lists := map[string][]string{}
	add := func(f fakeField) {
		fields = append(fields, map[string]any{"fid": f.fid, "fld": f.name, "dataType": f.dataType, "rule": 0})
	}
	for _, f := range fakeHead {
		add(f)
	}
	for kind, list := range fakeFields {
		for i, f := range list {
			lists[kind] = append(lists[kind], f.fid)
			if i >= len(fakeHead) {
				add(f)
			}
		}
	}
	for _, f := range fakeDerived {
		add(f)
	}
	mapping, err := json.Marshal(map[string]any{
		"protocol": "2.0", "constTmSec": 0, "fields": fields,
		"scrip": lists["sf"], "index": lists["if"], "depth": lists["dp"],
	})
	if err != nil {
		return err
	}
	body := []byte{5} // item count
	body = appendItem(body, []byte("K"))
	body = appendItem(body, []byte{0, 0, 0, 0}) // no data acknowledgements wanted
	body = appendItem(body, mapping)
	body = appendItem(body, binary.BigEndian.AppendUint32(nil, uint32(maxPerConn)))
	body = appendItem(body, binary.BigEndian.AppendUint32(nil, uint32(maxPerReq)))
	return c.write(handshakeFrame(body))
}

// AckMode acknowledges a channel-mode request.
func (c *FakeFeedConn) AckMode() error { return c.write([]byte{0, 1, 0x81, 0x00, 'K'}) }

// Reject refuses the authentication.
func (c *FakeFeedConn) Reject() error {
	return c.write(handshakeFrame(appendItem([]byte{1}, []byte("N"))))
}

// FakeValues are raw wire integers by field name. Prices are in hundredths and
// times in epoch seconds.
type FakeValues map[string]uint32

func (c *FakeFeedConn) data(topic string, snapshot bool, symbol string, values FakeValues) error {
	c.mu.Lock()
	id, ok := c.topics[topic]
	c.mu.Unlock()
	if !ok {
		return fmt.Errorf("fake datafeed: %q was never subscribed", topic)
	}
	kind := topic[:2]
	le := binary.LittleEndian
	var fields []byte
	count := 0
	for i, f := range fakeFields[kind] {
		if v, ok := values[f.name]; ok && i >= len(fakeHead) {
			fields = le.AppendUint32(append(fields, byte(i<<3|3)), v)
			count++
		}
	}
	if count != len(values) {
		return fmt.Errorf("fake datafeed: unknown field in %v", values)
	}
	frame := []byte{0, 1, byte(id)}
	if snapshot {
		frame = append(frame, byte((count+1)<<3), 248, byte(len(symbol)))
		frame = append(frame, symbol...)
		frame = le.AppendUint16(frame, 1) // multiplier
		frame = append(frame, 2)          // precision
		frame = le.AppendUint32(frame, 0) // base price
		if kind != "if" {
			frame = le.AppendUint16(le.AppendUint16(frame, 1), 1) // tick and lot size
		}
	} else {
		frame = append(frame, byte(count<<3))
	}
	return c.write(append(frame, fields...))
}

// Snapshot sends the first, complete message of a topic.
func (c *FakeFeedConn) Snapshot(topic, symbol string, values FakeValues) error {
	return c.data(topic, true, symbol, values)
}

// Delta sends changed fields of a topic already given a Snapshot.
func (c *FakeFeedConn) Delta(topic string, values FakeValues) error {
	return c.data(topic, false, "", values)
}

// fakeTimeout bounds every wait in the feed tests.
const fakeTimeout = 10 * time.Second
