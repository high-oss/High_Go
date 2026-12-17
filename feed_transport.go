// Copyright (c) 2026 Truestock
// SPDX-License-Identifier: MIT

package highopenapi

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	hs "github.com/high-oss/High_Go/internal/hsgolib"
)

// This file is the only one that touches the vendored datafeed library.
//
// The library's transport is a process-wide singleton with unsynchronised
// callback fields and no notion of which connection a callback belongs to.
// So: the callbacks are installed once, one connection ("session") exists at a
// time, and a new one is opened only after the previous one's read loop has
// reported that it is finished.

// ErrFeedInUse is returned by Connect while another Feed in this process holds
// the datafeed connection. The underlying datafeed library supports one live
// connection per process; Close the other Feed first.
var ErrFeedInUse = errors.New("datafeed: another Feed in this process is already connected; only one live feed connection per process is supported, Close it first")

const (
	// feedMaxScripPerConn is the most unique scrip keys one connection holds,
	// and feedMaxChunk the most scrips in one request. A server that declares
	// lower limits is obeyed; one that declares higher limits is not.
	feedMaxScripPerConn = 2000
	feedMaxChunk        = 100

	// vendorScripCeiling is the library's own per-connection cap once the SDK
	// has read the server's. The library counts quote, depth and index
	// subscriptions of one scrip key separately, and silently drops a request
	// over its cap, so it has to allow all three.
	vendorScripCeiling = 3 * feedMaxScripPerConn

	// vendorUserMode and vendorSource are the values the library's own demo
	// passes to ConnectWithXAccessToken.
	vendorUserMode = "N"
	vendorSource   = "app"

	sessionCloseTimeout = 10 * time.Second

	// feedRefusedStCode is the code the library gives a refused connection.
	feedRefusedStCode = 11001
)

var vendor struct {
	mu      sync.Mutex
	install sync.Once
	owner   *Feed
	current *feedSession
}

func claimVendor(f *Feed) error {
	vendor.mu.Lock()
	defer vendor.mu.Unlock()
	if vendor.owner != nil && vendor.owner != f {
		return ErrFeedInUse
	}
	vendor.owner = f
	return nil
}

func releaseVendor(f *Feed) {
	vendor.mu.Lock()
	defer vendor.mu.Unlock()
	if vendor.owner == f {
		vendor.owner = nil
	}
}

// feedSession is one connection attempt and, if it succeeds, the connection.
type feedSession struct {
	onMessage func(string)

	ack     chan rawFrame
	dialErr chan error

	// authenticated is set when the acknowledgement arrives.
	authenticated atomic.Bool
	// rejected is set when the server's answer to the connection request could
	// not be decoded (see noteVendorLog).
	rejected atomic.Bool
	// lastReceived is when the latest message arrived, as time since started.
	started      time.Time
	lastReceived atomic.Int64
	// probeable is set once the server has answered a channel-mode request,
	// which makes that request usable as a liveness probe.
	probeable atomic.Bool

	// opened is set when the library has started a read loop for this
	// session, which then always ends by calling OnClose.
	opened atomic.Bool
	// finished is closed once no further callback can arrive.
	finished     chan struct{}
	finishedOnce sync.Once

	// Guarded by vendor.mu.
	returned  bool
	abandoned bool
}

// received records that a message arrived.
func (s *feedSession) received(message string) {
	s.lastReceived.Store(int64(time.Since(s.started)))
	// The library labels this acknowledgement "lit" whichever mode was set.
	if strings.Contains(message, `"type":"lit"`) || strings.Contains(message, `"type":"ful"`) {
		s.probeable.Store(true)
	}
}

// noteVendorLog picks one fact out of the library's error log and discards the
// line, which may quote a request and its token.
//
// The live server refuses a connection request by echoing its first bytes with
// one overwritten by 'N', then closing normally. The library reads that as an
// acknowledgement whose lengths overrun the frame, and panics; its recovery
// line is the only trace of this that leaves the library. A dropped network
// connection cannot produce it, since only whole messages are decoded.
func noteVendorLog(line string) {
	if !strings.Contains(line, "onmessage uncaught:") || !strings.Contains(line, "out of range") {
		return
	}
	if s := currentSession(); s != nil && !s.authenticated.Load() {
		s.rejected.Store(true)
	}
}

func (s *feedSession) finish() { s.finishedOnce.Do(func() { close(s.finished) }) }

func currentSession() *feedSession {
	vendor.mu.Lock()
	defer vendor.mu.Unlock()
	return vendor.current
}

func installVendorCallbacks() {
	// The library logs through its own logger, to stdout, and its messages can
	// quote whole requests, the auth request and its token included. Every line
	// goes to noteVendorLog, which keeps none of it. The hook is set before the
	// level is raised from off.
	log := hs.GetLogger()
	log.OnLog = noteVendorLog
	log.SetLevel(hs.LogError)

	ws := hs.GetInstance()
	// Multiplier and precision are only delivered when asked for.
	ws.SetMultiPrecisionFlag(true)
	ws.OnOpen = func() {
		if s := currentSession(); s != nil {
			s.opened.Store(true)
		}
	}
	ws.OnMessage = func(message string) {
		if s := currentSession(); s != nil {
			s.received(message)
			s.onMessage(message)
		}
	}
	ws.OnError = func(err error) {
		if s := currentSession(); s != nil {
			select {
			case s.dialErr <- err:
			default:
			}
		}
	}
	ws.OnClose = func(int, string) {
		if s := currentSession(); s != nil {
			s.finish()
		}
	}
}

// openSession connects, authenticates and waits for the acknowledgement.
// onMessage receives every later message, on the library's read goroutine.
// The returned error is a *FeedAuthError when the server refused the token.
func openSession(ctx context.Context, url, token string, onMessage func(string)) (*feedSession, rawFrame, error) {
	vendor.install.Do(installVendorCallbacks)

	vendor.mu.Lock()
	previous := vendor.current
	vendor.mu.Unlock()
	if previous != nil {
		select {
		case <-previous.finished:
		case <-ctx.Done():
			return nil, nil, newTransportError("datafeed: an earlier connection is still closing", ctx.Err())
		}
	}

	s := &feedSession{
		ack:      make(chan rawFrame, 1),
		dialErr:  make(chan error, 1),
		finished: make(chan struct{}),
		started:  time.Now(),
	}
	s.onMessage = func(message string) {
		if !s.authenticated.Load() {
			frames, err := splitFrames([]byte(message))
			if err == nil {
				for _, frame := range frames {
					if frameIsConnectionAck(frame) {
						s.authenticated.Store(true)
						s.ack <- frame
						return
					}
				}
			}
		}
		onMessage(message)
	}

	vendor.mu.Lock()
	vendor.current = s
	vendor.mu.Unlock()

	// No connection is live here, so these library globals have no reader.
	hs.Cfg.MaxScripsPerConn = feedMaxScripPerConn
	hs.Cfg.MaxScripsPerReq = feedMaxChunk

	go func() {
		// Blocks until the socket is open (or the dial has failed); it takes
		// no context, hence the goroutine.
		hs.GetInstance().ConnectWithXAccessToken(url, token, vendorUserMode, vendorSource)
		vendor.mu.Lock()
		s.returned = true
		abandoned := s.abandoned
		vendor.mu.Unlock()
		switch {
		case !s.opened.Load():
			s.finish()
		case abandoned:
			hs.GetInstance().Close(1000, "closing")
		}
	}()

	var ack rawFrame
	select {
	case ack = <-s.ack:
	case err := <-s.dialErr:
		return nil, nil, newTransportError("datafeed: failed to connect", err)
	case <-s.finished:
		// A refusal closes the connection right behind its acknowledgement.
		select {
		case ack = <-s.ack:
		default:
			if s.rejected.Load() {
				closeSession(s)
				return nil, nil, &FeedAuthError{StCode: feedRefusedStCode, Msg: "the server rejected the connection request"}
			}
			select {
			case err := <-s.dialErr:
				return nil, nil, newTransportError("datafeed: failed to connect", err)
			default:
				return nil, nil, newTransportError("datafeed: the connection closed before the auth acknowledgement", nil)
			}
		}
	case <-ctx.Done():
		closeSession(s)
		return nil, nil, newTransportError("datafeed: failed to connect", ctx.Err())
	}

	if stat, _ := fieldString(ack, "stat"); stat != "Ok" {
		closeSession(s)
		code, _, _ := fieldInt64(ack, "stCode")
		msg, _ := fieldString(ack, "msg")
		return nil, nil, classifyFeedAuthError(int(code), msg)
	}
	return s, ack, nil
}

// closeSession closes s and waits for its read loop to end. A dial still in
// flight cannot be interrupted; its connection is closed as soon as it opens.
func closeSession(s *feedSession) {
	vendor.mu.Lock()
	s.abandoned = true
	returned := s.returned
	vendor.mu.Unlock()
	if !returned {
		if !s.opened.Load() {
			return
		}
		// Open, but the connect call has not returned yet: close below.
	}
	// Also stops the heartbeat of a connection the server dropped.
	hs.GetInstance().Close(1000, "closing")
	select {
	case <-s.finished:
	case <-time.After(sessionCloseTimeout):
	}
}

// vendorSend hands one JSON request to the library, which encodes it in the
// protocol's binary form. The library reports no outcome.
func vendorSend(request []byte) { hs.GetInstance().Send(string(request)) }

// adoptVendorLimits returns the limits in force on a freshly acknowledged
// connection, the server's where they are lower than the SDK's, and lifts the
// library's per-connection cap, which the SDK enforces itself. Call it once
// per connection, before anything is subscribed on it.
func adoptVendorLimits() (perConn, perReq int) {
	perConn, perReq = hs.Cfg.MaxScripsPerConn, hs.Cfg.MaxScripsPerReq
	if perConn <= 0 || perConn > feedMaxScripPerConn {
		perConn = feedMaxScripPerConn
	}
	if perReq <= 0 || perReq > feedMaxChunk {
		perReq = feedMaxChunk
	}
	hs.Cfg.MaxScripsPerConn = vendorScripCeiling
	hs.Cfg.MaxScripsPerReq = perReq
	return perConn, perReq
}
