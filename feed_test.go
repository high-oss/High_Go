// Copyright (c) 2026 Truestock
// SPDX-License-Identifier: MIT

package highopenapi

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func recv[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case v, ok := <-ch:
		if !ok {
			t.Fatal("channel closed")
		}
		return v
	case <-time.After(fakeTimeout):
		t.Fatal("timed out")
	}
	var zero T
	return zero
}

func expectRequests(t *testing.T, requests <-chan string, want ...string) {
	t.Helper()
	for _, w := range want {
		if got := recv(t, requests); got != w {
			t.Fatalf("request = %q, want %q", got, w)
		}
	}
}

const modeRequest = "mode [2 5] full=true"

// recorder accepts, records every request, and hands each connection to the
// test so that it can push data.
func recorder(t *testing.T, maxPerConn, maxPerReq int) (*FeedTestServer, <-chan string, <-chan *FakeFeedConn) {
	t.Helper()
	requests := make(chan string, 256)
	conns := make(chan *FakeFeedConn, 8)
	srv := StartFakeDatafeed(func(c *FakeFeedConn) {
		if _, err := c.Auth(); err != nil {
			return
		}
		if err := c.Accept(maxPerConn, maxPerReq); err != nil {
			return
		}
		conns <- c
		for {
			r, err := c.Next()
			if err != nil {
				return
			}
			requests <- r.String()
		}
	})
	t.Cleanup(srv.Close)
	return srv, requests, conns
}

func connectedFeed(t *testing.T, url string) *Feed {
	t.Helper()
	feed, err := NewFeed(Options{WSBaseURL: url, AccessToken: "tok"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = feed.Close() })
	if err := feed.Connect(context.Background()); err != nil {
		t.Fatal(err)
	}
	return feed
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Connect does not return, and nothing can be subscribed, before the
// acknowledgement; the channel modes are the first request after it. The
// server withholds the acknowledgement until the test releases it, so the
// order does not depend on timing.
func TestFeedNothingSentBeforeAcknowledgement(t *testing.T) {
	authed := make(chan []byte, 1)
	release := make(chan struct{})
	requests := make(chan string, 8)
	srv := StartFakeDatafeed(func(c *FakeFeedConn) {
		auth, err := c.Auth()
		if err != nil {
			return
		}
		authed <- auth
		<-release
		if err := c.Accept(1000, 200); err != nil {
			return
		}
		for {
			r, err := c.Next()
			if err != nil {
				return
			}
			requests <- r.String()
		}
	})
	defer srv.Close()

	feed, err := NewFeed(Options{WSBaseURL: srv.WSURL(), AccessToken: "tok123"})
	must(t, err)
	defer feed.Close()

	connected := make(chan error, 1)
	go func() { connected <- feed.Connect(context.Background()) }()

	if auth := recv(t, authed); !strings.Contains(string(auth), "tok123") {
		t.Error("the authentication request does not carry the access token")
	}
	err = feed.SubscribeQuotes(context.Background(), []string{"NSE@2885"})
	if !errors.Is(err, errFeedNotConnected) {
		t.Errorf("subscribe before the acknowledgement = %v, want %v", err, errFeedNotConnected)
	}
	select {
	case err := <-connected:
		t.Fatalf("Connect returned before the acknowledgement: %v", err)
	default:
	}

	close(release)
	must(t, recv(t, connected))
	must(t, feed.SubscribeQuotes(context.Background(), []string{"NSE@2885"}))
	expectRequests(t, requests, modeRequest, "sub ch2 sf|nse_cm|2885")
}

// The library reports a refusal without the server's code or text.
func TestFeedAuthRefusedNotRetried(t *testing.T) {
	var connections int32
	srv := StartFakeDatafeed(func(c *FakeFeedConn) {
		atomic.AddInt32(&connections, 1)
		if _, err := c.Auth(); err != nil {
			return
		}
		_ = c.Reject()
		c.Drain()
	})
	defer srv.Close()

	feed, err := NewFeed(Options{WSBaseURL: srv.WSURL(), AccessToken: "tok"})
	must(t, err)
	defer feed.Close()

	err = feed.Connect(context.Background())
	var authErr *FeedAuthError
	if !errors.As(err, &authErr) {
		t.Fatalf("err = %v (%T), want *FeedAuthError", err, err)
	}
	if authErr.StCode != 11001 || authErr.Kind != FeedAuthErrorUnknown {
		t.Errorf("authErr = %+v", authErr)
	}
	time.Sleep(700 * time.Millisecond) // longer than the first reconnect delay
	if got := atomic.LoadInt32(&connections); got != 1 {
		t.Fatalf("connections = %d, want 1: a refused token must never be retried", got)
	}
}

func TestClassifyFeedAuthError(t *testing.T) {
	for _, c := range []struct {
		code int
		msg  string
		kind FeedAuthErrorKind
	}{
		{11002, "invalid field count", FeedAuthErrorMalformedRequest},
		{40101, "No active data plan for this account", FeedAuthErrorNoDataPlan},
		{40103, "Session token expired", FeedAuthErrorInvalidToken},
		{11001, "failed", FeedAuthErrorUnknown},
	} {
		if got := classifyFeedAuthError(c.code, c.msg); got.Kind != c.kind {
			t.Errorf("classify(%d, %q) = %v, want %v", c.code, c.msg, got.Kind, c.kind)
		}
	}
}

// Every kind and mode goes to its channel, and the two modes of one
// instrument are held and dropped independently.
func TestFeedChannelsAndModes(t *testing.T) {
	srv, requests, _ := recorder(t, 1000, 200)
	feed := connectedFeed(t, srv.WSURL())
	ctx := context.Background()
	expectRequests(t, requests, modeRequest)

	nse := []string{"NSE@2885"}
	nifty := []string{"NSE@26000"}
	must(t, feed.SubscribeQuotes(ctx, nse))
	must(t, feed.SubscribeQuotes(ctx, nse, FeedModeLite))
	must(t, feed.SubscribeDepth(ctx, nse))
	must(t, feed.SubscribeIndices(ctx, nifty))
	must(t, feed.SubscribeIndicesRequest(ctx, FeedRequest{ScripKeys: []ScripKey{{FeedExchangeNSE, "26000"}}, Mode: FeedModeFull}))
	expectRequests(t, requests,
		"sub ch2 sf|nse_cm|2885",
		"sub ch1 sf|nse_cm|2885",
		"sub ch3 dp|nse_cm|2885",
		"sub ch4 if|nse_cm|Nifty 50",
		"sub ch5 if|nse_cm|Nifty 50")

	must(t, feed.UnsubscribeQuotes(ctx, nse, FeedModeLite))
	must(t, feed.UnsubscribeQuotes(ctx, nse, FeedModeLite)) // no longer held: nothing sent
	must(t, feed.UnsubscribeQuotes(ctx, nse))
	must(t, feed.UnsubscribeDepthRequest(ctx, FeedRequest{ScripKeys: []ScripKey{{FeedExchangeNSE, "2885"}}}))
	must(t, feed.UnsubscribeIndices(ctx, nifty))
	expectRequests(t, requests,
		"unsub ch1 sf|nse_cm|2885",
		"unsub ch2 sf|nse_cm|2885",
		"unsub ch3 dp|nse_cm|2885",
		"unsub ch4 if|nse_cm|Nifty 50")

	if err := feed.SubscribeQuotes(ctx, nse, "half"); err == nil {
		t.Error("expected an unknown mode to be refused")
	}
	if err := feed.SubscribeQuotes(ctx, nse, FeedModeLite, FeedModeFull); err == nil {
		t.Error("expected two modes to be refused")
	}
	if err := feed.SubscribeQuotesRequest(ctx, FeedRequest{ScripKeys: []ScripKey{{"MCX", "1"}}}); err == nil {
		t.Error("expected MCX spot to be refused")
	}
}

// Binary frames go through the vendored decoder; ticks are deltas and are
// merged per instrument.
func TestFeedQuoteDecodedAndMerged(t *testing.T) {
	srv, requests, conns := recorder(t, 1000, 200)
	feed := connectedFeed(t, srv.WSURL())
	ticks := feed.Ticks()
	conn := recv(t, conns)
	must(t, feed.SubscribeQuotes(context.Background(), []string{"NSE@2885"}))
	expectRequests(t, requests, modeRequest, "sub ch2 sf|nse_cm|2885")

	traded := time.Date(2026, 1, 2, 4, 30, 15, 0, time.UTC)
	must(t, conn.Snapshot("sf|nse_cm|2885", "RELIANCE-EQ", FakeValues{
		"ltp": 190565, "c": 188000, "v": 1000, "ap": 190000, "oi": 120, "poi": 100, "op": 190000,
		"bp": 190560, "bq": 10, "sp": 190570, "bs": 20, "ltt": uint32(traded.Unix()),
	}))

	quote := recv(t, feed.Quotes())
	got := fmt.Sprint(quote.ScripKey, " ", quote.TradingSymbol, " ", quote.LastTradedPrice, " ", quote.PreviousClose, " ",
		quote.Change, " ", quote.ChangePercent, " ", quote.Volume, " ", quote.Turnover, " ",
		quote.BestBidPrice, " ", quote.BestAskPrice, " ", quote.Multiplier, " ", quote.Precision)
	want := "NSE@2885 RELIANCE-EQ 1905.65 1880.00 25.65 1.36 1000 1900000.00 1905.60 1905.70 1 2"
	if got != want {
		t.Errorf("quote = %s\nwant    %s", got, want)
	}
	if quote.BestBidQuantity == nil || *quote.BestBidQuantity != 10 || quote.PreviousOpenInterest == nil ||
		*quote.PreviousOpenInterest != 100 || quote.OpenInterestChange == nil || *quote.OpenInterestChange != 20 ||
		quote.OpenInterestChangePercent != "20.00" {
		t.Errorf("quote = %+v", quote)
	}
	if !quote.LastTradedTime.Equal(traded) || quote.LastTradedTime.Hour() != 10 {
		t.Errorf("LastTradedTime = %v, want %v in IST", quote.LastTradedTime, traded)
	}
	if quote.ReceivedTime.IsZero() {
		t.Error("ReceivedTime not set")
	}

	depth := recv(t, feed.Depths())
	if depth.Levels != 1 || depth.Source != DepthSourceQuote || depth.Bids[0].Price != "1905.60" || depth.Asks[0].Quantity != 20 {
		t.Errorf("depth = %+v", depth)
	}

	for _, kind := range []FeedTickKind{FeedTickQuote, FeedTickDepth} {
		tick := recv(t, ticks)
		if tick.Kind != kind || tick.ScripKey != "NSE@2885" || len(tick.ChangedFields) == 0 {
			t.Errorf("tick = %+v, want kind %s", tick, kind)
		}
	}

	must(t, conn.Delta("sf|nse_cm|2885", FakeValues{"ltp": 190600}))
	quote = recv(t, feed.Quotes())
	if quote.LastTradedPrice != "1906.00" || quote.Volume != 1000 || quote.TradingSymbol != "RELIANCE-EQ" {
		t.Errorf("merged quote = %+v", quote)
	}
	if !slices.Contains(quote.Changed, "LastTradedPrice") || slices.Contains(quote.Changed, "Volume") {
		t.Errorf("Changed = %v", quote.Changed)
	}
}

func TestFeedDepthAndIndexDecoded(t *testing.T) {
	srv, requests, conns := recorder(t, 1000, 200)
	feed := connectedFeed(t, srv.WSURL())
	conn := recv(t, conns)
	ctx := context.Background()
	must(t, feed.SubscribeDepth(ctx, []string{"NSE@2885"}))
	must(t, feed.SubscribeIndices(ctx, []string{"NSE@26000"}, FeedModeFull))
	expectRequests(t, requests, modeRequest, "sub ch3 dp|nse_cm|2885", "sub ch5 if|nse_cm|Nifty 50")

	must(t, conn.Snapshot("dp|nse_cm|2885", "RELIANCE-EQ", FakeValues{
		"bp": 190560, "bp4": 190500, "sp": 190570, "bq": 10, "bs": 20, "bno1": 3, "sno1": 4,
	}))
	depth := recv(t, feed.Depths())
	if depth.Levels != 5 || depth.Source != DepthSourceDepth || depth.TradingSymbol != "RELIANCE-EQ" ||
		depth.Bids[0] != (DepthLevel{"1905.60", 10, 3}) || depth.Bids[4].Price != "1905.00" ||
		depth.Asks[0] != (DepthLevel{"1905.70", 20, 4}) || depth.Precision != 2 {
		t.Errorf("depth = %+v", depth)
	}

	must(t, conn.Snapshot("if|nse_cm|Nifty 50", "Nifty 50", FakeValues{
		"iv": 2400050, "ic": 2390000, "highPrice": 2401000, "lowPrice": 2380000, "openingPrice": 2395000,
		"tvalue": uint32(time.Date(2026, 1, 2, 4, 0, 0, 0, time.UTC).Unix()),
	}))
	index := recv(t, feed.Indices())
	got := fmt.Sprint(index.ScripKey, "|", index.IndexName, "|", index.IndexValue, "|", index.PreviousClose, "|",
		index.Open, "|", index.High, "|", index.Low, "|", index.Change, "|", index.ChangePercent, "|", index.FeedTime.Format("15:04"))
	want := "NSE@26000|Nifty 50|24000.50|23900.00|23950.00|24010.00|23800.00|100.50|0.42|09:30"
	if got != want {
		t.Errorf("index = %s, want %s (extra %v)", got, want, index.Extra)
	}
}

// A held instrument is snapshotted with a snapshot request; any other is
// subscribed until its first tick.
func TestFeedSnapshot(t *testing.T) {
	srv, requests, conns := recorder(t, 1000, 200)
	feed := connectedFeed(t, srv.WSURL())
	conn := recv(t, conns)
	ctx := context.Background()
	expectRequests(t, requests, modeRequest)

	must(t, feed.SnapshotQuotes(ctx, []string{"NSE@2885"}))
	expectRequests(t, requests, "sub ch2 sf|nse_cm|2885")
	must(t, conn.Snapshot("sf|nse_cm|2885", "RELIANCE-EQ", FakeValues{"ltp": 100, "c": 100}))
	if q := recv(t, feed.Quotes()); q.LastTradedPrice != "1.00" {
		t.Errorf("quote = %+v", q)
	}
	expectRequests(t, requests, "unsub ch2 sf|nse_cm|2885")

	must(t, feed.SubscribeDepth(ctx, []string{"NSE@2885"}))
	must(t, feed.SnapshotDepth(ctx, []string{"NSE@2885"}))
	expectRequests(t, requests, "sub ch3 dp|nse_cm|2885", "snap dp|nse_cm|2885")
}

func TestFeedLimitsHonoured(t *testing.T) {
	srv, requests, _ := recorder(t, 5, 2)
	feed := connectedFeed(t, srv.WSURL())
	ctx := context.Background()
	expectRequests(t, requests, modeRequest)

	must(t, feed.SubscribeQuotes(ctx, []string{"NSE@1", "NSE@2", "NSE@3"}))
	expectRequests(t, requests, "sub ch2 sf|nse_cm|1&sf|nse_cm|2", "sub ch2 sf|nse_cm|3")

	err := feed.SubscribeQuotes(ctx, []string{"NSE@4", "NSE@5", "NSE@6"})
	var limitErr *FeedLimitError
	if !errors.As(err, &limitErr) || limitErr.Max != 5 || limitErr.Requested != 6 {
		t.Fatalf("err = %v, want a FeedLimitError with Max 5, Requested 6", err)
	}
	// The same instruments in another mode take no new slots.
	must(t, feed.SubscribeQuotes(ctx, []string{"NSE@1"}, FeedModeLite))
	expectRequests(t, requests, "sub ch1 sf|nse_cm|1")
}

// scripKeys builds NSE@from .. NSE@(from+n-1).
func scripKeys(from, n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("NSE@%d", from+i)
	}
	return out
}

// sizes reads requests until their scrips add up to total, and returns how
// many each carried, in order, grouped under the request's type and channel.
func sizes(t *testing.T, requests <-chan string, total int) map[string][]int {
	t.Helper()
	out := map[string][]int{}
	for total > 0 {
		r := recv(t, requests)
		if r == modeRequest {
			continue
		}
		// "<type> [<channel>] <segment>|<id>&..."
		name := r[:strings.LastIndex(r[:strings.Index(r, "|")], " ")]
		n := strings.Count(r, "&") + 1
		out[name] = append(out[name], n)
		total -= n
	}
	return out
}

func expectSizes(t *testing.T, requests <-chan string, total int, want map[string][]int) {
	t.Helper()
	if got := sizes(t, requests, total); !reflect.DeepEqual(got, want) {
		t.Errorf("requests = %v, want %v", got, want)
	}
}

// Every call over 100 keys is split, and so is the replay, whatever larger
// sizes the server declares.
func TestFeedLargeCallsAreSplit(t *testing.T) {
	srv, requests, conns := recorder(t, 3000, 200)
	feed := connectedFeed(t, srv.WSURL())
	conn := recv(t, conns)
	ctx := context.Background()
	keys := scripKeys(1000, 250)
	split := []int{100, 100, 50}

	must(t, feed.SubscribeQuotes(ctx, keys))
	expectSizes(t, requests, 250, map[string][]int{"sub ch2": split})
	must(t, feed.SubscribeQuotes(ctx, keys, FeedModeLite)) // mode switch
	must(t, feed.UnsubscribeQuotes(ctx, keys, FeedModeFull))
	expectSizes(t, requests, 500, map[string][]int{"sub ch1": split, "unsub ch2": split})
	must(t, feed.SubscribeDepth(ctx, keys))
	expectSizes(t, requests, 250, map[string][]int{"sub ch3": split})
	must(t, feed.SnapshotQuotes(ctx, keys))
	got := sizes(t, requests, 250)
	for name, n := range got {
		if !reflect.DeepEqual(n, split) {
			t.Errorf("snapshot request %s = %v, want %v", name, n, split)
		}
	}

	conn.Drop()
	recv(t, conns)
	expectSizes(t, requests, 500, map[string][]int{"sub ch1": split, "sub ch3": split})
}

// The connection holds 2000 unique scrip keys even if the server declares
// more. A key held as a quote and as depth counts once.
func TestFeedTwoThousandScripLimit(t *testing.T) {
	srv, requests, _ := recorder(t, 3000, 200)
	feed := connectedFeed(t, srv.WSURL())
	ctx := context.Background()
	full := make([]int, 20)
	for i := range full {
		full[i] = 100
	}
	refused := func(err error) {
		t.Helper()
		var limitErr *FeedLimitError
		if !errors.As(err, &limitErr) || limitErr.Max != 2000 || limitErr.Requested != 2001 {
			t.Errorf("err = %v, want a FeedLimitError with Max 2000, Requested 2001", err)
		}
	}

	refused(feed.SubscribeQuotes(ctx, scripKeys(1000, 2001)))
	must(t, feed.SubscribeQuotes(ctx, scripKeys(1000, 2000)))
	// Nothing of the refused call was sent: the first requests are these.
	expectSizes(t, requests, 2000, map[string][]int{"sub ch2": full})
	must(t, feed.SubscribeDepth(ctx, scripKeys(1000, 2000)))
	expectSizes(t, requests, 2000, map[string][]int{"sub ch3": full})
	refused(feed.SubscribeDepth(ctx, []string{"NSE@9999"}))
	refused(feed.SubscribeIndices(ctx, []string{"NSE@26000"}))
	select {
	case r := <-requests:
		t.Errorf("a refused call sent %q", r)
	case <-time.After(200 * time.Millisecond):
	}
}

// A server that declares no usable limit leaves the SDK's in force, not the
// library's smaller ones.
func TestFeedUndeclaredLimits(t *testing.T) {
	srv, requests, _ := recorder(t, 0, 0)
	feed := connectedFeed(t, srv.WSURL())
	must(t, feed.SubscribeQuotes(context.Background(), scripKeys(1000, 600)))
	expectSizes(t, requests, 600, map[string][]int{"sub ch2": {100, 100, 100, 100, 100, 100}})
}

// A reconnect that declares a lower limit resubscribes only what fits and
// reports the rest.
func TestFeedReconnectHonoursLowerLimit(t *testing.T) {
	var connections int32
	requests := make(chan string, 64)
	conns := make(chan *FakeFeedConn, 2)
	srv := StartFakeDatafeed(func(c *FakeFeedConn) {
		if _, err := c.Auth(); err != nil {
			return
		}
		limit := 10
		if atomic.AddInt32(&connections, 1) > 1 {
			limit = 2
		}
		if c.Accept(limit, 100) != nil {
			return
		}
		conns <- c
		for {
			r, err := c.Next()
			if err != nil {
				return
			}
			requests <- r.String()
		}
	})
	defer srv.Close()
	feed := connectedFeed(t, srv.WSURL())
	must(t, feed.SubscribeQuotes(context.Background(), scripKeys(1, 4)))
	expectRequests(t, requests, modeRequest, "sub ch2 sf|nse_cm|1&sf|nse_cm|2&sf|nse_cm|3&sf|nse_cm|4")

	recv(t, conns).Drop()
	var limitErr *FeedLimitError
	if err := recv(t, feed.Errors()); !errors.As(err, &limitErr) || limitErr.Max != 2 || limitErr.Requested != 4 {
		t.Errorf("Errors() = %v, want a FeedLimitError with Max 2, Requested 4", err)
	}
	expectRequests(t, requests, modeRequest, "sub ch2 sf|nse_cm|1&sf|nse_cm|2")
}

// A server that acknowledges and then closes at once, as it might over its
// connections-per-key limit, is retried with a growing delay, not every half
// second.
func TestFeedShortLivedSessionsBackOff(t *testing.T) {
	seen := make(chan time.Time, 16)
	srv := StartFakeDatafeed(func(c *FakeFeedConn) {
		if _, err := c.Auth(); err != nil {
			return
		}
		seen <- time.Now()
		if c.Accept(2000, 100) != nil {
			return
		}
		_, _ = c.Next() // the channel modes: the session is up
		c.Drop()
	})
	defer srv.Close()
	connectedFeed(t, srv.WSURL())

	var at [4]time.Time
	for i := range at {
		at[i] = recv(t, seen)
	}
	for i, least := range []time.Duration{500 * time.Millisecond, time.Second, 2 * time.Second} {
		if gap := at[i+1].Sub(at[i]); gap < least {
			t.Errorf("reconnect %d came after %v, want at least %v", i+1, gap, least)
		}
	}
}

// A dropped connection is re-established: channel modes first, then every
// subscription.
func TestFeedReconnectAndResubscribe(t *testing.T) {
	srv, requests, conns := recorder(t, 1000, 200)
	feed := connectedFeed(t, srv.WSURL())
	first := recv(t, conns)
	ctx := context.Background()
	must(t, feed.SubscribeQuotes(ctx, []string{"NSE@2885", "NSE@11536"}))
	must(t, feed.SubscribeIndices(ctx, []string{"NSE@26000"}))
	expectRequests(t, requests, modeRequest, "sub ch2 sf|nse_cm|2885&sf|nse_cm|11536", "sub ch4 if|nse_cm|Nifty 50")

	first.Drop()
	second := recv(t, conns)
	expectRequests(t, requests, modeRequest, "sub ch2 sf|nse_cm|11536&sf|nse_cm|2885", "sub ch4 if|nse_cm|Nifty 50")

	must(t, second.Snapshot("sf|nse_cm|2885", "RELIANCE-EQ", FakeValues{"ltp": 100, "c": 100}))
	if q := recv(t, feed.Quotes()); q.ScripKey != "NSE@2885" {
		t.Errorf("quote = %+v", q)
	}
}

func TestFeedOneConnectionPerProcess(t *testing.T) {
	srv, _, _ := recorder(t, 1000, 200)
	first := connectedFeed(t, srv.WSURL())

	second, err := NewFeed(Options{WSBaseURL: srv.WSURL(), AccessToken: "tok"})
	must(t, err)
	defer second.Close()
	if err := second.Connect(context.Background()); !errors.Is(err, ErrFeedInUse) {
		t.Fatalf("err = %v, want ErrFeedInUse", err)
	}
	if err := first.Connect(context.Background()); err == nil {
		t.Fatal("expected a second Connect on a connected Feed to fail")
	}

	must(t, first.Close())
	must(t, first.Close())
	if err := first.Connect(context.Background()); err == nil {
		t.Fatal("expected Connect on a closed Feed to fail")
	}
	must(t, second.Connect(context.Background()))
}

func TestFeedSandboxRefusedAtConstruction(t *testing.T) {
	_, err := NewFeed(Options{Environment: EnvironmentSandbox, AccessToken: "tok"})
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "sandbox") {
		t.Errorf("err = %v, want it to mention sandbox", err)
	}
	_, err = NewFeed(Options{AccessToken: "tok", getenv: func(k string) string {
		if k == "HIGH_ENVIRONMENT" {
			return "sandbox"
		}
		return ""
	}})
	if err == nil {
		t.Fatal("expected an error for HIGH_ENVIRONMENT=sandbox")
	}
}

func TestFeedTokenPreflight(t *testing.T) {
	feed, err := NewFeed(Options{WSBaseURL: "ws://127.0.0.1:1", AccessToken: "bad\ntoken"})
	must(t, err)
	err = feed.Connect(context.Background())
	if err == nil || strings.Contains(err.Error(), "bad") {
		t.Errorf("err = %v, want a refusal that does not quote the token", err)
	}
}

// The access token must never reach a log line or a formatted Feed.
func TestFeedCredentialsAbsentFromLogs(t *testing.T) {
	lines, sink := newCaptureSink()
	srv, requests, _ := recorder(t, 1000, 200)

	const secretToken = "super-secret-access-token-value"
	feed, err := NewFeed(Options{
		WSBaseURL: srv.WSURL(), AccessToken: secretToken,
		LogLevel: LogLevelDebug, LogSink: sink,
	})
	must(t, err)
	defer feed.Close()
	must(t, feed.Connect(context.Background()))
	expectRequests(t, requests, modeRequest)

	if rendered := fmt.Sprintf("%v / %+v / %#v", feed, feed, feed); strings.Contains(rendered, secretToken) {
		t.Fatalf("formatting the Feed leaked the access token: %s", rendered)
	}
	must(t, feed.Close()) // no more logging after this
	if len(*lines) == 0 {
		t.Fatal("expected debug log lines")
	}
	for _, line := range *lines {
		if strings.Contains(line.message+fmt.Sprint(line.detail), secretToken) {
			t.Fatalf("a log line leaked the access token: %+v", line)
		}
	}
}

// Cancelling Connect's context closes the socket and every delivery channel.
func TestFeedContextCancellationClosesCleanly(t *testing.T) {
	serverSawClose := make(chan struct{}, 1)
	srv := StartFakeDatafeed(func(c *FakeFeedConn) {
		if _, err := c.Auth(); err != nil {
			return
		}
		if err := c.Accept(1000, 200); err != nil {
			return
		}
		c.Drain()
		serverSawClose <- struct{}{}
	})
	defer srv.Close()

	feed, err := NewFeed(Options{WSBaseURL: srv.WSURL(), AccessToken: "tok"})
	must(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	must(t, feed.Connect(ctx))
	cancel()

	recv(t, serverSawClose)
	done := make(chan struct{}, 1)
	go func() {
		for range feed.Quotes() {
		}
		for range feed.Depths() {
		}
		for range feed.Indices() {
		}
		for range feed.Errors() {
		}
		for range feed.Ticks() {
		}
		done <- struct{}{}
	}()
	recv(t, done)
	must(t, feed.Close())
}

// echoRefusal is how the live server refuses a connection request: the first
// 13 bytes of the request with byte 5 overwritten by 'N', then a normal close.
// The lengths in it overrun the frame, and the vendored decoder fails on it.
func echoRefusal(c *FakeFeedConn, request []byte) {
	echo := append([]byte(nil), request[:13]...)
	echo[5] = 'N'
	_ = c.write(echo)
	_ = c.conn.Close(websocket.StatusNormalClosure, "")
}

func TestFeedEchoRefusalOnConnect(t *testing.T) {
	for name, reply := range map[string]func(*FakeFeedConn, []byte){
		"echo of this client's request": echoRefusal,
		// Captured from the live server, in reply to another SDK.
		"captured bytes": func(c *FakeFeedConn, _ []byte) {
			_ = c.write([]byte{0x00, 0x64, 0x01, 0x06, 0x01, 0x4E, 0x25, 0x6F, 0x62, 0x76, 0x69, 0x6F, 0x75})
			_ = c.conn.Close(websocket.StatusNormalClosure, "")
		},
	} {
		t.Run(name, func(t *testing.T) {
			var connections int32
			srv := StartFakeDatafeed(func(c *FakeFeedConn) {
				atomic.AddInt32(&connections, 1)
				auth, err := c.Auth()
				if err != nil {
					return
				}
				reply(c, auth)
			})
			defer srv.Close()

			feed, err := NewFeed(Options{WSBaseURL: srv.WSURL(), AccessToken: "fake-token-for-handshake-check"})
			must(t, err)
			defer feed.Close()

			err = feed.Connect(context.Background())
			var authErr *FeedAuthError
			if !errors.As(err, &authErr) {
				t.Fatalf("err = %v (%T), want *FeedAuthError", err, err)
			}
			if got := atomic.LoadInt32(&connections); got != 1 {
				t.Fatalf("connections = %d, want 1", got)
			}
		})
	}
}

// A connection lost before the acknowledgement is a transport failure.
func TestFeedDropBeforeAcknowledgement(t *testing.T) {
	for name, end := range map[string]func(*FakeFeedConn){
		"cut":          func(c *FakeFeedConn) { c.Drop() },
		"normal close": func(c *FakeFeedConn) { _ = c.conn.Close(websocket.StatusNormalClosure, "") },
	} {
		t.Run(name, func(t *testing.T) {
			srv := StartFakeDatafeed(func(c *FakeFeedConn) {
				if _, err := c.Auth(); err == nil {
					end(c)
				}
			})
			defer srv.Close()
			feed, err := NewFeed(Options{WSBaseURL: srv.WSURL(), AccessToken: "tok"})
			must(t, err)
			defer feed.Close()

			err = feed.Connect(context.Background())
			var authErr *FeedAuthError
			if err == nil || errors.As(err, &authErr) {
				t.Fatalf("err = %v (%T), want a transport error", err, err)
			}
		})
	}
}

// refusalSink runs a hook on the goroutine that reports a refusal, before the
// report reaches Errors() and before the Feed closes its channels.
type refusalSink struct{ onRefusal func() }

func (s refusalSink) Error(_ string, data any) {
	if strings.Contains(fmt.Sprint(data), "auth failed") {
		s.onRefusal()
	}
}
func (refusalSink) Warn(string, any)  {}
func (refusalSink) Info(string, any)  {}
func (refusalSink) Debug(string, any) {}

// During a reconnect a plain drop is retried and a refusal ends the retries.
func TestFeedReconnectDropRetriedRefusalNot(t *testing.T) {
	var connections int32
	first := make(chan *FakeFeedConn, 1)
	srv := StartFakeDatafeed(func(c *FakeFeedConn) {
		n := atomic.AddInt32(&connections, 1)
		auth, err := c.Auth()
		if err != nil {
			return
		}
		switch n {
		case 1:
			if c.Accept(1000, 200) == nil {
				first <- c
				c.Drain()
			}
		case 2:
			c.Drop()
		default:
			echoRefusal(c, auth)
		}
	})
	defer srv.Close()
	var feed *Feed
	during := make(chan error, 1)
	sink := refusalSink{onRefusal: func() {
		during <- feed.SubscribeQuotes(context.Background(), []string{"NSE@2885"})
	}}
	feed, err := NewFeed(Options{WSBaseURL: srv.WSURL(), AccessToken: "tok",
		LogLevel: LogLevelError, LogSink: sink})
	must(t, err)
	defer feed.Close()
	must(t, feed.Connect(context.Background()))
	recv(t, first).Drop()

	// Nothing is accepted from the moment the refusal is known.
	if err := recv(t, during); !errors.Is(err, errFeedNotConnected) {
		t.Errorf("subscribe as the refusal is reported = %v, want %v", err, errFeedNotConnected)
	}
	var authErr *FeedAuthError
	if err := recv(t, feed.Errors()); !errors.As(err, &authErr) {
		t.Fatalf("Errors() = %v, want *FeedAuthError", err)
	}
	// By the time the refusal is reported the Feed accepts nothing that it
	// would never send, and another Feed can connect and subscribe.
	ctx := context.Background()
	if err := feed.SubscribeQuotes(ctx, []string{"NSE@2885"}); !errors.Is(err, errFeedNotConnected) {
		t.Errorf("subscribe after the refusal = %v, want %v", err, errFeedNotConnected)
	}
	if err := feed.Connect(ctx); err == nil {
		t.Error("expected Connect on a refused Feed to fail")
	}
	other, requests, _ := recorder(t, 1000, 200)
	next := connectedFeed(t, other.WSURL())
	must(t, next.SubscribeQuotes(ctx, []string{"NSE@2885"}))
	expectRequests(t, requests, modeRequest, "sub ch2 sf|nse_cm|2885")
	must(t, next.Close())
	// Errors closes once the Feed has stopped for good.
	select {
	case _, open := <-feed.Errors():
		if open {
			t.Fatal("unexpected second error")
		}
	case <-time.After(fakeTimeout):
		t.Fatal("the Feed did not stop")
	}
	if got := atomic.LoadInt32(&connections); got != 3 {
		t.Fatalf("connections = %d, want 3", got)
	}
}

// A server that goes silent, neither reading nor writing, leaves the
// connection half-open. The Feed probes it, gives up and reconnects.
func TestFeedHalfOpenConnectionReconnects(t *testing.T) {
	var connections int32
	var probes int32
	silence := make(chan struct{})
	release := make(chan struct{})
	resubscribed := make(chan string, 8)
	srv := StartFakeDatafeed(func(c *FakeFeedConn) {
		n := atomic.AddInt32(&connections, 1)
		if _, err := c.Auth(); err != nil {
			return
		}
		if err := c.Accept(1000, 200); err != nil {
			return
		}
		for {
			r, err := c.Next()
			if err != nil {
				return
			}
			if n > 1 {
				resubscribed <- r.String()
			}
			if r.Type != "mode" {
				continue
			}
			select {
			case <-silence:
				if n == 1 {
					<-release
					return
				}
			default:
			}
			atomic.AddInt32(&probes, 1)
			_ = c.AckMode()
		}
	})
	defer srv.Close()
	defer close(release)

	feed, err := NewFeed(Options{WSBaseURL: srv.WSURL(), AccessToken: "tok"})
	must(t, err)
	feed.idleTimeout, feed.probeTimeout = 200*time.Millisecond, 200*time.Millisecond
	defer feed.Close()
	must(t, feed.Connect(context.Background()))
	must(t, feed.SubscribeQuotes(context.Background(), []string{"NSE@2885"}))

	// A quiet server that answers the probes is left alone.
	deadline := time.Now().Add(fakeTimeout)
	for atomic.LoadInt32(&probes) < 4 {
		if time.Now().After(deadline) {
			t.Fatal("no probes")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := atomic.LoadInt32(&connections); got != 1 {
		t.Fatalf("connections = %d, want 1", got)
	}

	close(silence)
	expectRequests(t, resubscribed, modeRequest, "sub ch2 sf|nse_cm|2885")
}

var fullQuoteValues = FakeValues{
	"ltp": 190565, "c": 188000, "v": 1000, "ap": 190000, "oi": 120, "poi": 100, "op": 190000,
	"bp": 190560, "bq": 10, "sp": 190570, "bs": 20, "ltt": 1767328215,
}

// expectLiteQuote fails unless q holds the lite fields and nothing else.
func expectLiteQuote(t *testing.T, q Quote, price Decimal) {
	t.Helper()
	q.Changed, q.ReceivedTime = nil, time.Time{}
	want := Quote{ScripKey: "NSE@2885", TradingSymbol: "RELIANCE-EQ", LastTradedPrice: price,
		PreviousClose: "1880.00", Change: q.Change, ChangePercent: q.ChangePercent, Multiplier: 1, Precision: 2}
	if !reflect.DeepEqual(q, want) || q.Change == "" {
		t.Errorf("lite quote = %+v\nwant %+v", q, want)
	}
}

func noDepth(t *testing.T, feed *Feed) {
	t.Helper()
	select {
	case d := <-feed.Depths():
		t.Errorf("unexpected depth %+v", d)
	default:
	}
}

func TestFeedQuoteFullFieldsClearedWithFull(t *testing.T) {
	const topic = "sf|nse_cm|2885"
	nse := []string{"NSE@2885"}
	ctx := context.Background()
	full := func(t *testing.T, feed *Feed, conn *FakeFeedConn, requests <-chan string) {
		t.Helper()
		must(t, conn.Snapshot(topic, "RELIANCE-EQ", fullQuoteValues))
		if q := recv(t, feed.Quotes()); q.Volume != 1000 || q.Open != "1900.00" || q.BestBidQuantity == nil {
			t.Fatalf("full quote = %+v", q)
		}
		recv(t, feed.Depths())
	}

	for name, toLite := range map[string]func(*testing.T, *Feed){
		"switch": func(t *testing.T, feed *Feed) {
			must(t, feed.SubscribeQuotes(ctx, nse, FeedModeLite))
			must(t, feed.UnsubscribeQuotes(ctx, nse))
		},
		"unsubscribe then lite": func(t *testing.T, feed *Feed) {
			must(t, feed.UnsubscribeQuotes(ctx, nse))
			must(t, feed.SubscribeQuotes(ctx, nse, FeedModeLite))
		},
	} {
		t.Run(name, func(t *testing.T) {
			srv, requests, conns := recorder(t, 1000, 200)
			feed := connectedFeed(t, srv.WSURL())
			conn := recv(t, conns)
			must(t, feed.SubscribeQuotes(ctx, nse))
			recv(t, requests)
			recv(t, requests)
			full(t, feed, conn, requests)

			toLite(t, feed)
			recv(t, requests)
			recv(t, requests)
			must(t, conn.Delta(topic, FakeValues{"ltp": 190600}))
			expectLiteQuote(t, recv(t, feed.Quotes()), "1906.00")

			// A full snapshot arriving late adds nothing.
			must(t, conn.Snapshot(topic, "RELIANCE-EQ", fullQuoteValues))
			expectLiteQuote(t, recv(t, feed.Quotes()), "1905.65")
			noDepth(t, feed)

			// Full again brings everything back.
			must(t, feed.SubscribeQuotes(ctx, nse))
			recv(t, requests)
			full(t, feed, conn, requests)
		})
	}

	// A full snapshot of an instrument that is not held leaves nothing behind.
	t.Run("snapshot then lite", func(t *testing.T) {
		srv, requests, conns := recorder(t, 1000, 200)
		feed := connectedFeed(t, srv.WSURL())
		conn := recv(t, conns)
		recv(t, requests)
		must(t, feed.SnapshotQuotes(ctx, nse))
		recv(t, requests)
		full(t, feed, conn, requests)
		expectRequests(t, requests, "unsub ch2 "+topic)

		must(t, feed.SubscribeQuotes(ctx, nse, FeedModeLite))
		recv(t, requests)
		must(t, conn.Delta(topic, FakeValues{"ltp": 190600}))
		expectLiteQuote(t, recv(t, feed.Quotes()), "1906.00")
	})
}

// An index carries the same fields in both modes: nothing is filtered out of a
// lite subscription, and nothing is cleared when the full one is dropped.
func TestFeedIndexKeepsFieldsInLite(t *testing.T) {
	const topic = "if|nse_cm|Nifty 50"
	nifty := []string{"NSE@26000"}
	ctx := context.Background()

	srv, requests, conns := recorder(t, 1000, 200)
	feed := connectedFeed(t, srv.WSURL())
	conn := recv(t, conns)
	recv(t, requests)
	must(t, feed.SubscribeIndices(ctx, nifty, FeedModeFull))
	recv(t, requests)
	must(t, conn.Snapshot(topic, "Nifty 50", FakeValues{"iv": 2400050, "ic": 2390000, "openingPrice": 2395000}))
	recv(t, feed.Indices())

	must(t, feed.SubscribeIndices(ctx, nifty))
	must(t, feed.UnsubscribeIndices(ctx, nifty, FeedModeFull))
	recv(t, requests)
	recv(t, requests)
	must(t, conn.Delta(topic, FakeValues{"highPrice": 2401000, "lowPrice": 2380000}))
	i := recv(t, feed.Indices())
	if i.Open != "23950.00" || i.High != "24010.00" || i.Low != "23800.00" || i.IndexValue != "24000.50" {
		t.Errorf("lite index = %+v", i)
	}
}

type panickingSink struct{}

func (panickingSink) Error(string, any) { panic("sink") }
func (panickingSink) Warn(string, any)  { panic("sink") }
func (panickingSink) Info(string, any)  { panic("sink") }
func (panickingSink) Debug(string, any) { panic("sink") }

// A panicking LogSink, including on the warning logged under the Feed's lock
// when a channel is full, neither wedges the Feed nor stops it reconnecting.
func TestFeedPanickingLogSink(t *testing.T) {
	srv, requests, conns := recorder(t, 1000, 200)
	feed, err := NewFeed(Options{WSBaseURL: srv.WSURL(), AccessToken: "tok",
		LogLevel: LogLevelDebug, LogSink: panickingSink{}})
	must(t, err)
	defer feed.Close()
	ctx := context.Background()
	must(t, feed.Connect(ctx))
	first := recv(t, conns)
	must(t, feed.SubscribeQuotes(ctx, []string{"NSE@2885"}))
	must(t, feed.SubscribeIndices(ctx, []string{"NSE@26000"}))
	expectRequests(t, requests, modeRequest, "sub ch2 sf|nse_cm|2885", "sub ch4 if|nse_cm|Nifty 50")

	must(t, first.Snapshot("sf|nse_cm|2885", "RELIANCE-EQ", FakeValues{"ltp": 100, "c": 100}))
	for i := 0; i < feedChannelBuffer+5; i++ { // nobody reads: the channel fills
		must(t, first.Delta("sf|nse_cm|2885", FakeValues{"ltp": uint32(101 + i)}))
	}
	// Ticks are handled in order, so the index tick says the quotes are done
	// with. Subscribing while they were still arriving would trip the race
	// inside the vendored library.
	must(t, first.Snapshot("if|nse_cm|Nifty 50", "Nifty 50", FakeValues{"iv": 2400050}))
	recv(t, feed.Indices())
	done := make(chan error, 1)
	go func() { done <- feed.SubscribeQuotes(ctx, []string{"NSE@22"}) }()
	must(t, recv(t, done))
	expectRequests(t, requests, "sub ch2 sf|nse_cm|22")

	first.Drop()
	recv(t, conns)
	expectRequests(t, requests, modeRequest, "sub ch2 sf|nse_cm|22&sf|nse_cm|2885",
		"sub ch4 if|nse_cm|Nifty 50")
}
