// Copyright (c) 2026 Truestock
// SPDX-License-Identifier: MIT

package highopenapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// Feed is the HIGH live datafeed client, built from the same Options as Client
// but talking to a separate, production-only host
// (wss://open-feed.high.live). There is no sandbox feed -- NewFeed refuses to
// build one for Options.Environment: EnvironmentSandbox rather than quietly
// connecting to production.
//
// The wire protocol is handled by the HyperSync datafeed library vendored in
// internal/hsgolib. It supports one live connection per process: while one
// Feed is connected, another Feed's Connect returns ErrFeedInUse.
//
// A Feed is safe for concurrent use. Once closed it cannot be reconnected;
// build a new one.
//
//	feed, err := highopenapi.NewFeed(highopenapi.Options{AccessToken: accessToken})
//	if err := feed.Connect(ctx); err != nil { ... }
//	defer feed.Close()
//	if err := feed.SubscribeQuotes(ctx, []string{"NSE@2885"}); err != nil { ... }
//	for quote := range feed.Quotes() {
//		fmt.Println(quote.ScripKey, quote.LastTradedPrice)
//	}
type Feed struct {
	config *resolvedConfig

	// opMu serialises every call into the datafeed library, which is not
	// safe for concurrent sends. Lock order: opMu, then mu.
	opMu sync.Mutex

	// mu guards everything below.
	mu         sync.Mutex
	session    *feedSession // nil while reconnecting
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	connecting bool
	running    bool
	// closed is set once the delivery channels have been closed.
	closed bool
	// refused is set when re-authentication was refused; the Feed is finished
	// from then on.
	refused bool

	maxScripPerConn int
	maxScripPerReq  int

	// idleTimeout is how long the server may be silent before it is probed,
	// and probeTimeout how long it then has to answer. Fixed once connected.
	idleTimeout  time.Duration
	probeTimeout time.Duration

	// subs is every instrument held on the server, by frameTopic.
	subs map[string]*feedSubscription

	quoteState map[string]*Quote
	// topOfBook holds the one-level book split out of a full quote tick,
	// [0] bid / [1] ask, keyed by scrip key -- separate from depthState,
	// which is the five-level feed's own state.
	topOfBook  map[string]*[2]DepthLevel
	depthState map[string]*depthBookState
	indexState map[string]*Index

	quoteCh chan Quote
	depthCh chan Depth
	indexCh chan Index
	errCh   chan error
	tickCh  chan FeedTick // nil until Ticks is called
}

// feedSubscription is one instrument of one kind.
type feedSubscription struct {
	kind feedKind
	key  translatedFeedKey
	// held are the channels the caller subscribed on. They are replayed
	// after a reconnect.
	held map[FeedChannel]bool
	// pending are channels subscribed only to serve a snapshot, released on
	// the first tick.
	pending map[FeedChannel]bool
}

// depthBookState is the persisted five-level book for one instrument.
type depthBookState struct {
	bids [5]DepthLevel
	asks [5]DepthLevel
	// info carries the Depth fields outside the two ladders.
	info Depth
}

// feedChannelBuffer sizes the delivery channels. Delivery is non-blocking: a
// full channel means the caller is not draining it fast enough, and the next
// snapshot still carries the fully merged state -- only the intermediate event
// is missed, not the value.
const feedChannelBuffer = 1024

const feedErrorChannelBuffer = 16

const (
	feedReconnectInitialDelay = 500 * time.Millisecond
	feedReconnectMaxDelay     = 30 * time.Second
	feedReconnectTimeout      = 15 * time.Second
	feedIdleTimeout           = 30 * time.Second
	feedProbeTimeout          = 10 * time.Second
)

var errFeedNotConnected = errors.New("datafeed: not connected; call Connect first")

// NewFeed builds a Feed from the same Options as New. Environment resolution
// is identical to the REST client's (contract §2) with one addition: there
// is no sandbox feed, so an Options.Environment of EnvironmentSandbox (or
// HIGH_ENVIRONMENT=sandbox) fails here, at construction, rather than at
// Connect or by quietly reaching production.
func NewFeed(opts Options) (*Feed, error) {
	if opts.getenv == nil {
		opts.getenv = defaultGetenv
	}
	config, err := resolveConfig(opts)
	if err != nil {
		return nil, err
	}
	if config.environment == EnvironmentSandbox {
		return nil, fmt.Errorf(
			"datafeed: there is no sandbox feed; the datafeed is production-only (%s). Build the Feed with Environment: EnvironmentProduction, or leave Environment unset",
			Environments[EnvironmentProduction].WS)
	}
	if config.wsBaseURL == "" {
		return nil, fmt.Errorf(
			"datafeed: no datafeed host is configured; set Options.WSBaseURL or HIGH_WS_BASE_URL, or use Environment: EnvironmentProduction")
	}

	// The LogSink is the only caller code the Feed runs on its own goroutines,
	// some of it under its locks: a panic there must not reach them.
	config.logger.sink = recoveringSink{config.logger.sink}

	return &Feed{
		config:       config,
		idleTimeout:  feedIdleTimeout,
		probeTimeout: feedProbeTimeout,
		subs:         map[string]*feedSubscription{},
		quoteState:   map[string]*Quote{},
		topOfBook:    map[string]*[2]DepthLevel{},
		depthState:   map[string]*depthBookState{},
		indexState:   map[string]*Index{},
		quoteCh:      make(chan Quote, feedChannelBuffer),
		depthCh:      make(chan Depth, feedChannelBuffer),
		indexCh:      make(chan Index, feedChannelBuffer),
		errCh:        make(chan error, feedErrorChannelBuffer),
	}, nil
}

// recoveringSink swallows a panic from the caller's LogSink.
type recoveringSink struct{ sink LogSink }

func (s recoveringSink) Error(m string, d any) { defer func() { _ = recover() }(); s.sink.Error(m, d) }
func (s recoveringSink) Warn(m string, d any)  { defer func() { _ = recover() }(); s.sink.Warn(m, d) }
func (s recoveringSink) Info(m string, d any)  { defer func() { _ = recover() }(); s.sink.Info(m, d) }
func (s recoveringSink) Debug(m string, d any) { defer func() { _ = recover() }(); s.sink.Debug(m, d) }

// String never includes credentials, matching Client.String (contract §7).
func (f *Feed) String() string {
	return "highopenapi.Feed{wsBaseURL: " + f.config.wsBaseURL + ", environment: redacted-credentials}"
}

// GoString backs %#v the same way String backs %v/%s.
func (f *Feed) GoString() string { return f.String() }

// Quotes delivers a complete, merged Quote snapshot every time a subscribed
// instrument's quote fields change. The top of the book carried by a full
// quote is also delivered on Depths as a one-level book.
func (f *Feed) Quotes() <-chan Quote { return f.quoteCh }

// Depths delivers a complete, merged order-book snapshot every time a
// subscribed instrument's book changes -- both the one-level top-of-book
// carried alongside a quote tick (Source DepthSourceQuote, Levels 1) and the
// five-level book (Source DepthSourceDepth, Levels 5). Check Levels/Source
// before assuming five levels are populated.
func (f *Feed) Depths() <-chan Depth { return f.depthCh }

// Indices delivers a complete, merged Index snapshot every time a subscribed
// index changes.
func (f *Feed) Indices() <-chan Index { return f.indexCh }

// Ticks delivers every update of every kind on one channel, as an
// alternative to Quotes, Depths and Indices. Updates are delivered here only
// from the first call of Ticks on, so call it before subscribing.
func (f *Feed) Ticks() <-chan FeedTick {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.tickCh == nil {
		f.tickCh = make(chan FeedTick, feedChannelBuffer)
		if f.closed {
			close(f.tickCh)
		}
	}
	return f.tickCh
}

// Errors delivers asynchronous feed failures that happen after Connect
// returns: a reconnect giving up because re-authentication was refused (never
// retried -- see FeedAuthError), and a limit the server lowered below what is
// already subscribed.
func (f *Feed) Errors() <-chan error { return f.errCh }

// Connect opens the feed, authenticates with the access token and blocks
// until the acknowledgement arrives. A refused token is a *FeedAuthError and
// is never retried. ErrFeedInUse means another Feed in this process is
// connected.
//
// Cancelling ctx, during Connect or at any time afterwards, shuts the Feed
// down exactly as Close does.
func (f *Feed) Connect(ctx context.Context) error {
	if f.config.accessToken == "" {
		return newPreflightError("This operation needs an accessToken. Pass it to the client, or set HIGH_ACCESS_TOKEN.")
	}
	if strings.IndexFunc(f.config.accessToken, func(r rune) bool { return r <= ' ' || r > '~' }) >= 0 {
		return newPreflightError("The accessToken contains spaces, control characters or non-ASCII characters.")
	}

	runCtx, cancel := context.WithCancel(ctx)

	f.mu.Lock()
	var refused error
	switch {
	case f.closed || f.refused:
		refused = errors.New("datafeed: this Feed is closed; build a new one with NewFeed")
	case f.running || f.connecting:
		refused = errors.New("datafeed: already connected")
	default:
		f.connecting = true
		f.cancel = cancel
	}
	f.mu.Unlock()
	if refused != nil {
		cancel()
		return refused
	}

	fail := func(err error) error {
		cancel()
		f.mu.Lock()
		f.connecting = false
		f.cancel = nil
		f.mu.Unlock()
		return err
	}

	if err := claimVendor(f); err != nil {
		return fail(err)
	}
	s, _, err := openSession(runCtx, f.config.wsBaseURL, f.config.accessToken, f.dispatch)
	if err != nil {
		releaseVendor(f)
		return fail(err)
	}

	f.opMu.Lock()
	f.mu.Lock()
	f.connecting = false
	f.running = true
	f.session = s
	f.maxScripPerConn, f.maxScripPerReq = adoptVendorLimits()
	f.wg.Add(1)
	f.mu.Unlock()
	f.sendChannelModes()
	f.opMu.Unlock()

	go f.runLoop(runCtx, s)
	return nil
}

// Close shuts the Feed down: it closes the connection, waits for the
// background work to finish and closes every delivery channel. Safe to call
// even if Connect was never called, and safe to call more than once.
func (f *Feed) Close() error {
	f.mu.Lock()
	cancel := f.cancel
	f.mu.Unlock()

	if cancel == nil {
		return nil
	}
	cancel()
	f.wg.Wait()
	return nil
}

// --- Quotes -----------------------------------------------------------

// SubscribeQuotes subscribes to quote updates for scripKeys ("NSE@2885"),
// delivered on Quotes -- and, for the top-of-book fields, on Depths as a
// one-level book. mode is FeedModeFull (the default) or FeedModeLite; the two
// are independent, and one instrument may be held on both. An index key is
// refused -- use SubscribeIndices.
func (f *Feed) SubscribeQuotes(ctx context.Context, scripKeys []string, mode ...FeedMode) error {
	m, err := optionalMode(mode)
	if err != nil {
		return err
	}
	return f.subscribe(ctx, feedKindQuote, scripKeys, m)
}

// UnsubscribeQuotes reverses SubscribeQuotes for one mode (full by default),
// leaving the other mode subscribed.
func (f *Feed) UnsubscribeQuotes(ctx context.Context, scripKeys []string, mode ...FeedMode) error {
	m, err := optionalMode(mode)
	if err != nil {
		return err
	}
	return f.unsubscribe(ctx, feedKindQuote, scripKeys, m)
}

// SnapshotQuotes requests a one-shot quote for scripKeys, delivered the same
// way an ordinary tick is. For an instrument that is not subscribed, the Feed
// subscribes to it (on mode's channel), and unsubscribes on the first tick.
func (f *Feed) SnapshotQuotes(ctx context.Context, scripKeys []string, mode ...FeedMode) error {
	m, err := optionalMode(mode)
	if err != nil {
		return err
	}
	return f.snapshot(ctx, feedKindQuote, scripKeys, m)
}

// SubscribeQuotesRequest is SubscribeQuotes with typed arguments.
func (f *Feed) SubscribeQuotesRequest(ctx context.Context, req FeedRequest) error {
	keys, err := scripKeyStrings(req.ScripKeys)
	if err != nil {
		return err
	}
	return f.subscribe(ctx, feedKindQuote, keys, req.Mode)
}

// UnsubscribeQuotesRequest is UnsubscribeQuotes with typed arguments.
func (f *Feed) UnsubscribeQuotesRequest(ctx context.Context, req FeedRequest) error {
	keys, err := scripKeyStrings(req.ScripKeys)
	if err != nil {
		return err
	}
	return f.unsubscribe(ctx, feedKindQuote, keys, req.Mode)
}

// SnapshotQuotesRequest is SnapshotQuotes with typed arguments.
func (f *Feed) SnapshotQuotesRequest(ctx context.Context, req FeedRequest) error {
	keys, err := scripKeyStrings(req.ScripKeys)
	if err != nil {
		return err
	}
	return f.snapshot(ctx, feedKindQuote, keys, req.Mode)
}

// --- Depth --------------------------------------------------------------

// SubscribeDepth subscribes to the five-level order book for scripKeys,
// delivered on Depths with Levels 5 and Source DepthSourceDepth. An index key
// is refused -- use SubscribeIndices.
func (f *Feed) SubscribeDepth(ctx context.Context, scripKeys []string) error {
	return f.subscribe(ctx, feedKindDepth, scripKeys, "")
}

// UnsubscribeDepth reverses SubscribeDepth.
func (f *Feed) UnsubscribeDepth(ctx context.Context, scripKeys []string) error {
	return f.unsubscribe(ctx, feedKindDepth, scripKeys, "")
}

// SnapshotDepth requests a one-shot five-level book for scripKeys, delivered
// on Depths.
func (f *Feed) SnapshotDepth(ctx context.Context, scripKeys []string) error {
	return f.snapshot(ctx, feedKindDepth, scripKeys, "")
}

// SubscribeDepthRequest is SubscribeDepth with typed arguments. req.Mode is
// ignored.
func (f *Feed) SubscribeDepthRequest(ctx context.Context, req FeedRequest) error {
	keys, err := scripKeyStrings(req.ScripKeys)
	if err != nil {
		return err
	}
	return f.SubscribeDepth(ctx, keys)
}

// UnsubscribeDepthRequest is UnsubscribeDepth with typed arguments.
func (f *Feed) UnsubscribeDepthRequest(ctx context.Context, req FeedRequest) error {
	keys, err := scripKeyStrings(req.ScripKeys)
	if err != nil {
		return err
	}
	return f.UnsubscribeDepth(ctx, keys)
}

// SnapshotDepthRequest is SnapshotDepth with typed arguments.
func (f *Feed) SnapshotDepthRequest(ctx context.Context, req FeedRequest) error {
	keys, err := scripKeyStrings(req.ScripKeys)
	if err != nil {
		return err
	}
	return f.SnapshotDepth(ctx, keys)
}

// --- Indices --------------------------------------------------------------

// SubscribeIndices subscribes to index updates for scripKeys, delivered on
// Indices. Every key must be present in the committed index table
// (feed_index_table.go); anything else is refused. mode is FeedModeLite (the
// default) or FeedModeFull; the two carry the same fields.
func (f *Feed) SubscribeIndices(ctx context.Context, scripKeys []string, mode ...FeedMode) error {
	m, err := optionalMode(mode)
	if err != nil {
		return err
	}
	return f.subscribe(ctx, feedKindIndex, scripKeys, m)
}

// UnsubscribeIndices reverses SubscribeIndices for one mode (lite by
// default), leaving the other mode subscribed.
func (f *Feed) UnsubscribeIndices(ctx context.Context, scripKeys []string, mode ...FeedMode) error {
	m, err := optionalMode(mode)
	if err != nil {
		return err
	}
	return f.unsubscribe(ctx, feedKindIndex, scripKeys, m)
}

// SnapshotIndices requests a one-shot index update for scripKeys, delivered
// on Indices.
func (f *Feed) SnapshotIndices(ctx context.Context, scripKeys []string, mode ...FeedMode) error {
	m, err := optionalMode(mode)
	if err != nil {
		return err
	}
	return f.snapshot(ctx, feedKindIndex, scripKeys, m)
}

// SubscribeIndicesRequest is SubscribeIndices with typed arguments.
func (f *Feed) SubscribeIndicesRequest(ctx context.Context, req FeedRequest) error {
	keys, err := scripKeyStrings(req.ScripKeys)
	if err != nil {
		return err
	}
	return f.subscribe(ctx, feedKindIndex, keys, req.Mode)
}

// UnsubscribeIndicesRequest is UnsubscribeIndices with typed arguments.
func (f *Feed) UnsubscribeIndicesRequest(ctx context.Context, req FeedRequest) error {
	keys, err := scripKeyStrings(req.ScripKeys)
	if err != nil {
		return err
	}
	return f.unsubscribe(ctx, feedKindIndex, keys, req.Mode)
}

// SnapshotIndicesRequest is SnapshotIndices with typed arguments.
func (f *Feed) SnapshotIndicesRequest(ctx context.Context, req FeedRequest) error {
	keys, err := scripKeyStrings(req.ScripKeys)
	if err != nil {
		return err
	}
	return f.snapshot(ctx, feedKindIndex, keys, req.Mode)
}

// --- Subscription core ----------------------------------------------------

// prepare validates the arguments of one call, before anything is sent.
func prepare(kind feedKind, scripKeys []string, mode FeedMode) ([]translatedFeedKey, FeedChannel, error) {
	channel, err := channelFor(kind, mode)
	if err != nil {
		return nil, 0, err
	}
	translate := translateNonIndexKey
	if kind == feedKindIndex {
		translate = translateIndexKey
	}
	out := make([]translatedFeedKey, 0, len(scripKeys))
	for _, key := range scripKeys {
		t, err := translate(key)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, t)
	}
	return out, channel, nil
}

// full says whether a quote's full-mode channel is subscribed, by the caller
// or for a snapshot in flight. It is false for depth and indices, whose lite
// and full data are the same, so nothing of theirs is ever dropped.
func (s *feedSubscription) full() bool {
	return s.kind == feedKindQuote && (s.held[FeedChannelFull] || s.pending[FeedChannelFull])
}

// settleLocked forgets what only a full quote subscription keeps up to date,
// once the last full one is gone. Caller holds f.mu.
func (f *Feed) settleLocked(sub *feedSubscription, hadFull bool) {
	if !hadFull || sub.full() {
		return
	}
	delete(f.topOfBook, sub.key.scripKey)
	if state := f.quoteState[sub.key.scripKey]; state != nil {
		*state = state.liteOnly()
	}
}

func subscriptionTopic(kind feedKind, key translatedFeedKey) string {
	return topicKey(kind.tickName(), key.wireScrip())
}

// usableLocked says whether a call may proceed. Caller holds f.mu.
func (f *Feed) usableLocked(ctx context.Context) error {
	if !f.running {
		return errFeedNotConnected
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("datafeed: %w", err)
	}
	return nil
}

// checkLimitLocked refuses, as a whole, a call that would take the connection
// over its limit of unique scrip keys. A key held as a quote, as depth and as
// an index counts once. Caller holds f.mu.
func (f *Feed) checkLimitLocked(keys []translatedFeedKey) error {
	held := make(map[string]bool, len(f.subs))
	for _, sub := range f.subs {
		held[sub.key.scripKey] = true
	}
	before := len(held)
	total := before
	for _, key := range keys {
		if !held[key.scripKey] {
			held[key.scripKey] = true
			total++
		}
	}
	if total > before && total > f.maxScripPerConn {
		return &FeedLimitError{Limit: "maxScripPerConn", Max: f.maxScripPerConn, Requested: total}
	}
	return nil
}

func (f *Feed) subscriptionLocked(kind feedKind, key translatedFeedKey) *feedSubscription {
	topic := subscriptionTopic(kind, key)
	sub := f.subs[topic]
	if sub == nil {
		sub = &feedSubscription{kind: kind, held: map[FeedChannel]bool{}, pending: map[FeedChannel]bool{}}
		f.subs[topic] = sub
	}
	sub.key = key
	return sub
}

func (f *Feed) subscribe(ctx context.Context, kind feedKind, scripKeys []string, mode FeedMode) error {
	if len(scripKeys) == 0 {
		return nil
	}
	keys, channel, err := prepare(kind, scripKeys, mode)
	if err != nil {
		return err
	}

	f.opMu.Lock()
	defer f.opMu.Unlock()

	f.mu.Lock()
	err = f.usableLocked(ctx)
	if err == nil {
		err = f.checkLimitLocked(keys)
	}
	if err != nil {
		f.mu.Unlock()
		return err
	}
	for _, key := range keys {
		sub := f.subscriptionLocked(kind, key)
		delete(sub.pending, channel)
		sub.held[channel] = true
	}
	// While reconnecting, the subscription is only recorded; it is sent with
	// the replay.
	connected := f.session != nil
	f.mu.Unlock()

	if !connected {
		return nil
	}
	return f.send(kind, "s", channel, keys)
}

func (f *Feed) unsubscribe(ctx context.Context, kind feedKind, scripKeys []string, mode FeedMode) error {
	if len(scripKeys) == 0 {
		return nil
	}
	keys, channel, err := prepare(kind, scripKeys, mode)
	if err != nil {
		return err
	}

	f.opMu.Lock()
	defer f.opMu.Unlock()

	f.mu.Lock()
	if err := f.usableLocked(ctx); err != nil {
		f.mu.Unlock()
		return err
	}
	var drop []translatedFeedKey
	for _, key := range keys {
		topic := subscriptionTopic(kind, key)
		sub := f.subs[topic]
		if sub == nil || !(sub.held[channel] || sub.pending[channel]) {
			continue
		}
		hadFull := sub.full()
		delete(sub.held, channel)
		delete(sub.pending, channel)
		f.settleLocked(sub, hadFull)
		if len(sub.held) == 0 && len(sub.pending) == 0 {
			delete(f.subs, topic)
		}
		drop = append(drop, key)
	}
	connected := f.session != nil
	f.mu.Unlock()

	if !connected {
		return nil
	}
	return f.send(kind, "u", channel, drop)
}

// snapshot asks for a one-shot update. The library can only decode data for
// an instrument it has subscribed, so an instrument that is not held is
// subscribed until its first tick.
func (f *Feed) snapshot(ctx context.Context, kind feedKind, scripKeys []string, mode FeedMode) error {
	if len(scripKeys) == 0 {
		return nil
	}
	keys, channel, err := prepare(kind, scripKeys, mode)
	if err != nil {
		return err
	}

	f.opMu.Lock()
	defer f.opMu.Unlock()

	f.mu.Lock()
	err = f.usableLocked(ctx)
	if err == nil && f.session == nil {
		err = errors.New("datafeed: reconnecting; request the snapshot again once the feed is back")
	}
	if err == nil {
		err = f.checkLimitLocked(keys)
	}
	if err != nil {
		f.mu.Unlock()
		return err
	}
	var held, temporary []translatedFeedKey
	for _, key := range keys {
		sub := f.subscriptionLocked(kind, key)
		if len(sub.held) > 0 {
			held = append(held, key)
			continue
		}
		sub.pending[channel] = true
		temporary = append(temporary, key)
	}
	f.mu.Unlock()

	if err := f.send(kind, "sp", 0, held); err != nil {
		return err
	}
	return f.send(kind, "s", channel, temporary)
}

// releaseSnapshot unsubscribes what was subscribed only for a snapshot.
func (f *Feed) releaseSnapshot(topic string) {
	f.opMu.Lock()
	defer f.opMu.Unlock()

	f.mu.Lock()
	sub := f.subs[topic]
	if sub == nil || f.session == nil {
		f.mu.Unlock()
		return
	}
	channels := sortedChannels(sub.pending)
	hadFull := sub.full()
	clear(sub.pending)
	f.settleLocked(sub, hadFull)
	if len(sub.held) == 0 {
		delete(f.subs, topic)
	}
	kind, key := sub.kind, sub.key
	f.mu.Unlock()

	for _, channel := range channels {
		if err := f.send(kind, "u", channel, []translatedFeedKey{key}); err != nil {
			f.config.logger.Warn("datafeed: could not release a snapshot subscription", err.Error())
		}
	}
}

func sortedChannels(set map[FeedChannel]bool) []FeedChannel {
	out := make([]FeedChannel, 0, len(set))
	for channel := range set {
		out = append(out, channel)
	}
	slices.Sort(out)
	return out
}

// send splits keys into requests of at most maxScripPerReq and hands them
// over. It stops at the first request that cannot be handed over; earlier ones
// stay sent, and the subscriptions stay recorded for the next replay. Caller
// holds f.opMu.
func (f *Feed) send(kind feedKind, suffix string, channel FeedChannel, keys []translatedFeedKey) error {
	f.mu.Lock()
	size := f.maxScripPerReq
	f.mu.Unlock()
	for chunk := range slices.Chunk(keys, size) {
		scrips := make([]string, len(chunk))
		for i, key := range chunk {
			scrips[i] = key.wireScrip()
		}
		if err := f.sendRequest(newSubRequest(kind, suffix, channel, scrips)); err != nil {
			return err
		}
	}
	return nil
}

func (f *Feed) sendRequest(request any) error {
	payload, err := json.Marshal(request)
	if err != nil {
		return fmt.Errorf("datafeed: failed to encode a request: %w", err)
	}
	f.logFrame("->", payload)
	vendorSend(payload)
	return nil
}

// sendChannelModes switches the full-mode channels. Caller holds f.opMu.
func (f *Feed) sendChannelModes() {
	if err := f.sendRequest(channelModeRequest{Type: "ful", ChannelNums: fullModeChannels}); err != nil {
		f.emitError(err)
	}
}

func (f *Feed) logFrame(direction string, payload []byte) {
	if f.config.logger == nil || !f.config.logger.enabled(LogLevelDebug) {
		return
	}
	f.config.logger.Debug(fmt.Sprintf("HIGH datafeed %s %d bytes", direction, len(payload)), redactBody(payload))
}

// --- Connection supervision ------------------------------------------------

// runLoop watches the connection for the Feed's lifetime, reconnecting when
// it drops or stops answering, until ctx is done (by the caller or Close) or
// re-authentication is refused.
func (f *Feed) runLoop(ctx context.Context, s *feedSession) {
	defer f.wg.Done()
	defer f.shutdown()

	// The delay carries over from one session to the next unless a session
	// lasted, so a server that accepts and then closes is not hammered.
	delay := feedReconnectInitialDelay
	for {
		started := time.Now()
		stop := f.watch(ctx, s)
		f.detach()
		closeSession(s)
		if stop {
			return
		}
		f.config.logger.Warn("datafeed: the connection was lost, reconnecting", nil)

		if time.Since(started) >= feedReconnectMaxDelay {
			delay = feedReconnectInitialDelay
		}
		var ok bool
		if s, delay, ok = f.reconnect(ctx, delay); !ok {
			return
		}
	}
}

// watch blocks while s is alive. It returns true when ctx is done, and false
// when the connection has closed or is half-open.
//
// A half-open connection never fails a read, and the library does not report
// the server's answers to its heartbeat. So a connection that has been silent
// for idleTimeout is sent the channel-mode request again, which the server
// acknowledges; no message within probeTimeout means it is gone. A server that
// never acknowledged the first such request is not probed.
func (f *Feed) watch(ctx context.Context, s *feedSession) bool {
	ticker := time.NewTicker(max(f.probeTimeout/4, time.Millisecond))
	defer ticker.Stop()
	var probedAt time.Duration
	for {
		select {
		case <-ctx.Done():
			return true
		case <-s.finished:
			return false
		case <-ticker.C:
		}
		now := time.Since(s.started)
		switch {
		case !s.probeable.Load():
		case now-time.Duration(s.lastReceived.Load()) < f.idleTimeout:
			probedAt = 0
		case probedAt == 0:
			probedAt = now
			f.opMu.Lock()
			f.sendChannelModes()
			f.opMu.Unlock()
		case now-probedAt >= f.probeTimeout:
			return false
		}
	}
}

// detach stops further sends on the current session and forgets snapshots in
// flight, which are not replayed.
func (f *Feed) detach() {
	f.opMu.Lock()
	defer f.opMu.Unlock()
	f.mu.Lock()
	defer f.mu.Unlock()
	f.session = nil
	for topic, sub := range f.subs {
		hadFull := sub.full()
		clear(sub.pending)
		f.settleLocked(sub, hadFull)
		if len(sub.held) == 0 {
			delete(f.subs, topic)
		}
	}
}

// reconnect dials and re-authenticates with capped exponential backoff,
// retrying transport failures until ctx is done. A refused token is never
// retried: it is reported on Errors and the Feed stops.
func (f *Feed) reconnect(ctx context.Context, delay time.Duration) (*feedSession, time.Duration, bool) {
	for {
		if sleepCtx(ctx, delay) != nil {
			return nil, delay, false
		}
		next := min(delay*2, feedReconnectMaxDelay)

		attempt, cancel := context.WithTimeout(ctx, feedReconnectTimeout)
		s, _, err := openSession(attempt, f.config.wsBaseURL, f.config.accessToken, f.dispatch)
		cancel()
		if err != nil {
			var authErr *FeedAuthError
			if errors.As(err, &authErr) {
				f.refuse()
				f.emitError(authErr)
				return nil, delay, false
			}
			f.config.logger.Warn("datafeed: reconnect failed, retrying", err.Error())
			delay = next
			continue
		}

		f.replay(s)
		f.config.logger.Info("datafeed: reconnected", nil)
		return s, next, true
	}
}

// refuse stops the Feed before the refusal is reported, so that whoever reads
// it can connect a new Feed at once, and nothing more is accepted here only to
// be never sent.
func (f *Feed) refuse() {
	releaseVendor(f)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refused = true
	f.running = false
	clear(f.subs)
}

// replay adopts a new session: channel modes first, then every subscription.
func (f *Feed) replay(s *feedSession) {
	type group struct {
		kind    feedKind
		channel FeedChannel
	}

	f.opMu.Lock()
	defer f.opMu.Unlock()

	f.mu.Lock()
	f.session = s
	f.maxScripPerConn, f.maxScripPerReq = adoptVendorLimits()
	limitErr := f.trimLocked()
	groups := map[group][]translatedFeedKey{}
	for _, sub := range f.subs {
		for channel := range sub.held {
			g := group{sub.kind, channel}
			groups[g] = append(groups[g], sub.key)
		}
	}
	f.mu.Unlock()

	if limitErr != nil {
		f.emitError(limitErr)
	}
	f.sendChannelModes()

	order := make([]group, 0, len(groups))
	for g := range groups {
		order = append(order, g)
	}
	slices.SortFunc(order, func(a, b group) int { return int(a.channel - b.channel) })
	for _, g := range order {
		keys := groups[g]
		slices.SortFunc(keys, func(a, b translatedFeedKey) int { return strings.Compare(a.wireScrip(), b.wireScrip()) })
		if err := f.send(g.kind, "s", g.channel, keys); err != nil {
			f.emitError(fmt.Errorf("datafeed: reconnected but failed to resubscribe everything: %w", err))
		}
	}
}

// trimLocked drops the subscriptions that no longer fit when a new connection
// declares a lower limit, keeping the scrip keys that sort first, and returns
// the *FeedLimitError to report. Caller holds f.mu.
func (f *Feed) trimLocked() error {
	unique := map[string]bool{}
	for _, sub := range f.subs {
		unique[sub.key.scripKey] = true
	}
	if len(unique) <= f.maxScripPerConn {
		return nil
	}
	keys := make([]string, 0, len(unique))
	for key := range unique {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys[f.maxScripPerConn:] {
		delete(unique, key)
	}
	for topic, sub := range f.subs {
		if !unique[sub.key.scripKey] {
			delete(f.subs, topic)
		}
	}
	return &FeedLimitError{Limit: "maxScripPerConn", Max: f.maxScripPerConn, Requested: len(keys)}
}

// shutdown releases the library and closes the delivery channels.
func (f *Feed) shutdown() {
	releaseVendor(f)

	f.mu.Lock()
	defer f.mu.Unlock()
	f.running = false
	f.session = nil
	f.closed = true
	close(f.quoteCh)
	close(f.depthCh)
	close(f.indexCh)
	close(f.errCh)
	if f.tickCh != nil {
		close(f.tickCh)
	}
}

// --- Tick dispatch and merge -----------------------------------------------

// dispatch handles one decoded message, on the library's read goroutine.
func (f *Feed) dispatch(message string) {
	data := []byte(message)
	f.logFrame("<-", data)
	frames, err := splitFrames(data)
	if err != nil {
		f.config.logger.Warn("datafeed: could not parse an incoming message", err.Error())
		return
	}
	for _, frame := range frames {
		if frameIsAck(frame) {
			f.handleAck(frame)
			continue
		}
		f.handleTick(frame)
	}
}

func (f *Feed) handleAck(frame rawFrame) {
	stat, _ := fieldString(frame, "stat")
	typ, _ := fieldString(frame, "type")
	msg, _ := fieldString(frame, "msg")
	if stat != "Ok" {
		f.config.logger.Warn(fmt.Sprintf("datafeed: %q not acknowledged", typ), msg)
	}
}

func (f *Feed) handleTick(frame rawFrame) {
	topic, ok := frameTopic(frame)
	if !ok {
		f.config.logger.Debug("datafeed: ignoring a message that is not a tick", frameName(frame))
		return
	}

	f.mu.Lock()
	sub := f.subs[topic]
	if sub == nil || f.closed {
		f.mu.Unlock()
		return
	}
	// A full quote can still arrive after only the lite subscription is left.
	// Nothing would keep its extra fields up to date, so they are not merged.
	if sub.kind == feedKindQuote && !sub.full() {
		frame = liteFrame(frame)
	}
	switch sub.kind {
	case feedKindQuote:
		f.quoteTickLocked(sub.key.scripKey, frame)
	case feedKindDepth:
		f.depthTickLocked(sub.key.scripKey, frame)
	case feedKindIndex:
		f.indexTickLocked(sub.key.scripKey, frame)
	}
	temporary := len(sub.pending) > 0
	f.mu.Unlock()

	if temporary {
		f.releaseSnapshot(topic)
	}
}

func (f *Feed) quoteTickLocked(scripKey string, frame rawFrame) {
	state := f.quoteState[scripKey]
	if state == nil {
		state = &Quote{ScripKey: scripKey}
		f.quoteState[scripKey] = state
	}
	tob := f.topOfBook[scripKey]
	if tob == nil {
		tob = &[2]DepthLevel{}
		f.topOfBook[scripKey] = tob
	}

	quoteChanged := mergeQuote(state, frame)
	depthChanged := mergeTopOfBook(&tob[0], &tob[1], frame)

	if len(quoteChanged) > 0 {
		out := *state
		out.Changed = quoteChanged
		out.Extra = copyStringMap(state.Extra)
		select {
		case f.quoteCh <- out:
		default:
			f.config.logger.Warn("datafeed: Quotes channel full, dropping a snapshot", scripKey)
		}
		f.tickLocked(FeedTickQuote, scripKey, out, quoteChanged)
	}
	if len(depthChanged) > 0 {
		f.depthLocked(Depth{
			ScripKey: scripKey, Levels: 1, Source: DepthSourceQuote,
			Bids: []DepthLevel{tob[0]}, Asks: []DepthLevel{tob[1]},
			Changed: depthChanged,
		})
	}
}

func (f *Feed) depthTickLocked(scripKey string, frame rawFrame) {
	book := f.depthState[scripKey]
	if book == nil {
		book = &depthBookState{info: Depth{ScripKey: scripKey, Levels: 5, Source: DepthSourceDepth}}
		f.depthState[scripKey] = book
	}
	changed := mergeDepth(&book.bids, &book.asks, frame)
	changed = append(changed, mergeDepthInfo(&book.info, frame)...)
	if len(changed) == 0 {
		return
	}
	sortUnique(changed)

	out := book.info
	out.Bids = slices.Clone(book.bids[:])
	out.Asks = slices.Clone(book.asks[:])
	out.Changed = changed
	out.Extra = copyStringMap(book.info.Extra)
	f.depthLocked(out)
}

func (f *Feed) indexTickLocked(scripKey string, frame rawFrame) {
	state := f.indexState[scripKey]
	if state == nil {
		state = &Index{ScripKey: scripKey}
		f.indexState[scripKey] = state
	}
	changed := mergeIndex(state, frame)
	if len(changed) == 0 {
		return
	}
	out := *state
	out.Changed = changed
	out.Extra = copyStringMap(state.Extra)
	select {
	case f.indexCh <- out:
	default:
		f.config.logger.Warn("datafeed: Indices channel full, dropping a snapshot", scripKey)
	}
	f.tickLocked(FeedTickIndex, scripKey, out, changed)
}

func (f *Feed) depthLocked(d Depth) {
	select {
	case f.depthCh <- d:
	default:
		f.config.logger.Warn("datafeed: Depths channel full, dropping a snapshot", d.ScripKey)
	}
	f.tickLocked(FeedTickDepth, d.ScripKey, d, d.Changed)
}

func (f *Feed) tickLocked(kind FeedTickKind, scripKey string, data FeedData, changed []string) {
	if f.tickCh == nil {
		return
	}
	select {
	case f.tickCh <- FeedTick{Kind: kind, ScripKey: scripKey, Data: data, ChangedFields: changed}:
	default:
		f.config.logger.Warn("datafeed: Ticks channel full, dropping a snapshot", scripKey)
	}
}

func copyStringMap(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func (f *Feed) emitError(err error) {
	f.config.logger.Error("datafeed", err.Error())
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return
	}
	select {
	case f.errCh <- err:
	default:
	}
}
