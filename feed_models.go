// Copyright (c) 2026 Truestock
// SPDX-License-Identifier: MIT

package highopenapi

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// Decimal is a price, or another value the feed carries with the same care,
// as a decimal string.
//
// The datafeed library turns the wire's scaled integers into decimal text at
// the instrument's own precision, and this package carries that text to the
// caller unparsed: it does no arithmetic on these values, and Go's standard
// library has no decimal type. Decimal is a named type so it is not mistaken
// for an identifier like TradingSymbol. A caller who wants float math opts in
// with Float64. An empty Decimal means the value was never sent.
type Decimal string

// Float64 parses the value with strconv.ParseFloat. Nothing in this package
// calls it; every field that carries money stays a Decimal until a caller
// opts into the precision loss themselves.
func (d Decimal) Float64() (float64, error) {
	return strconv.ParseFloat(string(d), 64)
}

func (d Decimal) String() string { return string(d) }

// istLocation is a fixed UTC+05:30 offset, not a loaded "Asia/Kolkata" zone:
// India has no DST, so the offset never changes, and a fixed zone needs no
// system tzdata (not guaranteed present in a minimal container).
var istLocation = time.FixedZone("IST", 5*3600+30*60)

// feedTimeLayout is how the datafeed library renders every timestamp. It
// renders them in the process's local zone (time.Local).
const feedTimeLayout = "02/01/2006 15:04:05"

// parseFeedTime recovers the instant from the library's local-time text and
// returns it in IST. An empty string, or an epoch of zero or below (the
// wire's "not set"), is the zero time and no error. A malformed value is
// reported to the caller rather than silently zeroed.
func parseFeedTime(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, nil
	}
	t, err := time.ParseInLocation(feedTimeLayout, trimmed, time.Local)
	if err != nil || t.Unix() <= 0 {
		return time.Time{}, err
	}
	return t.In(istLocation), nil
}

// parseReceivedTime reads the library's receive stamp (`rt`, epoch
// milliseconds).
func parseReceivedTime(frame rawFrame) (time.Time, bool) {
	ms, present, err := fieldInt64(frame, "rt")
	if !present || err != nil || ms <= 0 {
		return time.Time{}, false
	}
	return time.UnixMilli(ms).In(istLocation), true
}

// liteOnly is the part of a Quote that a lite subscription keeps up to date.
func (q Quote) liteOnly() Quote {
	return Quote{
		ScripKey: q.ScripKey, TradingSymbol: q.TradingSymbol,
		LastTradedPrice: q.LastTradedPrice, PreviousClose: q.PreviousClose,
		Change: q.Change, ChangePercent: q.ChangePercent,
		Multiplier: q.Multiplier, Precision: q.Precision, ReceivedTime: q.ReceivedTime,
	}
}

// liteQuoteKeys are the wire keys behind the fields Quote.liteOnly keeps,
// routing keys included.
var liteQuoteKeys = map[string]bool{"e": true, "tk": true, "name": true, "rt": true, "ts": true,
	"ltp": true, "c": true, "cng": true, "nc": true, "mul": true, "prec": true}

// liteFrame drops everything a lite quote subscription does not carry.
func liteFrame(frame rawFrame) rawFrame {
	out := make(rawFrame, len(frame))
	for key, value := range frame {
		if liteQuoteKeys[key] {
			out[key] = value
		}
	}
	return out
}

// rawFrame is one element of a tick array as it arrives on the wire, decoded
// just far enough to route it: every value stays undecoded so the merge
// functions below can parse each field with its own rule (decimal, integer,
// or one of the two timestamp layouts) and so a field neither this package
// nor the caller has ever seen is preserved rather than dropped.
type rawFrame map[string]json.RawMessage

// fieldString reads one field as a string, whether the wire sent it quoted
// (the normal case -- prices, quantities and timestamps are all decimal or
// text strings) or as a bare JSON number or boolean. A field absent from
// this delta returns ok == false, distinct from a field present but empty.
func fieldString(frame rawFrame, key string) (string, bool) {
	raw, present := frame[key]
	if !present || len(raw) == 0 || string(raw) == "null" {
		return "", false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s, true
	}
	// Not a JSON string (a bare number, e.g. maxScripPerConn-style fields on
	// other frames) -- the raw JSON text is already the value.
	return string(raw), true
}

// fieldInt64 reads one field as an integer, tolerating the same
// quoted-or-bare shapes as fieldString and a leading/trailing space.
func fieldInt64(frame rawFrame, key string) (int64, bool, error) {
	s, present := fieldString(frame, key)
	if !present {
		return 0, false, nil
	}
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return 0, false, nil
	}
	// Some counters arrive as a decimal-looking string ("0.00"); truncate
	// through float64 rather than fail a whole tick over it.
	if v, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
		return v, true, nil
	}
	f, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, true, err
	}
	return int64(f), true, nil
}

// fieldDecimal reads one field as a Decimal: the trimmed wire string,
// unparsed. See the Decimal type comment for why this package never parses
// money to float64.
func fieldDecimal(frame rawFrame, key string) (Decimal, bool) {
	s, present := fieldString(frame, key)
	if !present {
		return "", false
	}
	return Decimal(strings.TrimSpace(s)), true
}

// DepthLevel is one price level of an order book.
type DepthLevel struct {
	Price    Decimal
	Quantity int64
	// Orders is the order count at this level. It is only populated by the
	// five-level depth feed; the one-level top-of-book split out of a quote
	// tick carries no order count, so Orders is 0 there.
	Orders int64
}

// DepthSource says which feed frame a Depth snapshot was built from.
type DepthSource string

const (
	// DepthSourceQuote is the one-level top-of-book carried alongside a
	// full-mode quote tick. Depth.Levels is always 1.
	DepthSourceQuote DepthSource = "quote"
	// DepthSourceDepth is the five-level order book. Depth.Levels is
	// always 5.
	DepthSourceDepth DepthSource = "depth"
)

// Quote is a market-watch snapshot: the complete, merged state of every quote
// field the feed has sent for this instrument, keyed by the caller's own scrip
// key. Ticks are deltas and this package owns the merge. A field the feed has
// not sent is the zero value: an empty Decimal or string, a zero time, a nil
// pointer, or 0 for the plain int64 fields. A lite subscription supplies only
// LastTradedPrice, PreviousClose, Change, ChangePercent, Multiplier,
// Precision, TradingSymbol and the timestamps the server includes.
type Quote struct {
	// ScripKey is the HIGH scrip key this snapshot was subscribed with.
	ScripKey string
	// TradingSymbol is the feed's own symbol for this instrument.
	TradingSymbol      string
	LastTradedPrice    Decimal
	LastTradedQuantity int64
	// LastTradedTime is in IST.
	LastTradedTime time.Time
	// Volume is the day's cumulative traded quantity.
	Volume   int64
	Turnover Decimal
	// AverageTradePrice is the day's volume-weighted average price.
	AverageTradePrice Decimal
	Open              Decimal
	High              Decimal
	Low               Decimal
	// PreviousClose is the prior session's close, not today's.
	PreviousClose Decimal
	YearHigh      Decimal
	YearLow       Decimal
	// Change is the absolute move and ChangePercent the percentage move
	// against PreviousClose.
	Change            Decimal
	ChangePercent     Decimal
	TotalBuyQuantity  int64
	TotalSellQuantity int64
	OpenInterest      int64
	LowerCircuitLimit Decimal
	UpperCircuitLimit Decimal
	// BestBidPrice, BestBidQuantity, BestAskPrice and BestAskQuantity are the
	// top of the book. The same values are also delivered on Depths as a
	// one-level Depth.
	BestBidPrice    Decimal
	BestBidQuantity *int64
	BestAskPrice    Decimal
	BestAskQuantity *int64
	// PreviousOpenInterest is the prior session's open interest.
	PreviousOpenInterest *int64
	// OpenInterestChange and OpenInterestChangePercent compare OpenInterest
	// with PreviousOpenInterest.
	OpenInterestChange        *int64
	OpenInterestChangePercent Decimal
	// FeedTime is the exchange update time, in IST.
	FeedTime time.Time
	// FeederTime and DDSTime are the stamps of the feed's own two relay
	// stages, in IST.
	FeederTime time.Time
	DDSTime    time.Time
	// ReceivedTime is when this process decoded the latest tick, in IST. It
	// is never listed in Changed.
	ReceivedTime time.Time
	// Multiplier and Precision are the instrument's price scaling. Prices
	// here are already scaled; these are informational.
	Multiplier int64
	Precision  int64

	// Changed lists the names of this struct's fields that this delta
	// touched, sorted.
	Changed []string
	// Extra carries any field this package does not know about (as sent,
	// keyed by the feed's name for it), so a vendor addition reaches the
	// caller instead of silently vanishing.
	Extra map[string]string
}

// Index is a merged index snapshot, keyed by the caller's own scrip key.
// Absent fields are zero values, as on Quote.
type Index struct {
	ScripKey string
	// IndexName is the feed's own name for this index, e.g. "Nifty 50".
	IndexName     string
	TradingSymbol string
	IndexValue    Decimal
	PreviousClose Decimal
	Open          Decimal
	High          Decimal
	Low           Decimal
	YearHigh      Decimal
	YearLow       Decimal
	Change        Decimal
	ChangePercent Decimal
	// FeedTime is the exchange update time, in IST.
	FeedTime   time.Time
	FeederTime time.Time
	DDSTime    time.Time
	// ReceivedTime is when this process decoded the latest tick, in IST.
	ReceivedTime time.Time
	Multiplier   int64
	Precision    int64

	Changed []string
	Extra   map[string]string
}

// IndexTick is Index under the name the other HIGH SDKs use.
type IndexTick = Index

// Depth is a merged order-book snapshot, keyed by the caller's own scrip
// key. Levels and Source together say exactly what this is: a one-level
// top-of-book split out of a quote tick (Levels 1, Source DepthSourceQuote),
// or the feed's own five-level book (Levels 5, Source DepthSourceDepth). The
// two are never mixed into one another.
type Depth struct {
	ScripKey string
	Levels   int
	Source   DepthSource
	Bids     []DepthLevel
	Asks     []DepthLevel

	// The fields below come with the five-level book only.
	TradingSymbol string
	FeederTime    time.Time
	DDSTime       time.Time
	ReceivedTime  time.Time
	Multiplier    int64
	Precision     int64

	Changed []string
	Extra   map[string]string
}

// FeedTickKind says which model a FeedTick carries.
type FeedTickKind string

const (
	FeedTickQuote FeedTickKind = "quote"
	FeedTickDepth FeedTickKind = "depth"
	FeedTickIndex FeedTickKind = "index"
)

// FeedData is implemented by Quote, Depth and Index (IndexTick).
type FeedData interface{ feedData() }

func (Quote) feedData() {}
func (Depth) feedData() {}
func (Index) feedData() {}

// FeedTick is one update of any kind, delivered on Feed.Ticks. Data holds the
// Quote, Depth or Index value that Kind names.
type FeedTick struct {
	Kind          FeedTickKind
	ScripKey      string
	Data          FeedData
	ChangedFields []string
}

// quoteFieldSetters maps a wire key to a setter that parses it into q and
// returns the Go field name that changed. Built once; see mergeQuote.
var quoteFieldSetters = map[string]func(q *Quote, frame rawFrame) (string, error){
	"ts": func(q *Quote, f rawFrame) (string, error) {
		if v, ok := fieldString(f, "ts"); ok {
			q.TradingSymbol = strings.TrimSpace(v)
			return "TradingSymbol", nil
		}
		return "", nil
	},
	"ltp":  decimalSetter(func(q *Quote) *Decimal { return &q.LastTradedPrice }, "ltp", "LastTradedPrice"),
	"ltq":  intSetter(func(q *Quote) *int64 { return &q.LastTradedQuantity }, "ltq", "LastTradedQuantity"),
	"ltt":  timeSetter(func(q *Quote) *time.Time { return &q.LastTradedTime }, "ltt", "LastTradedTime"),
	"v":    intSetter(func(q *Quote) *int64 { return &q.Volume }, "v", "Volume"),
	"to":   decimalSetter(func(q *Quote) *Decimal { return &q.Turnover }, "to", "Turnover"),
	"ap":   decimalSetter(func(q *Quote) *Decimal { return &q.AverageTradePrice }, "ap", "AverageTradePrice"),
	"op":   decimalSetter(func(q *Quote) *Decimal { return &q.Open }, "op", "Open"),
	"h":    decimalSetter(func(q *Quote) *Decimal { return &q.High }, "h", "High"),
	"lo":   decimalSetter(func(q *Quote) *Decimal { return &q.Low }, "lo", "Low"),
	"c":    decimalSetter(func(q *Quote) *Decimal { return &q.PreviousClose }, "c", "PreviousClose"),
	"yh":   decimalSetter(func(q *Quote) *Decimal { return &q.YearHigh }, "yh", "YearHigh"),
	"yl":   decimalSetter(func(q *Quote) *Decimal { return &q.YearLow }, "yl", "YearLow"),
	"cng":  decimalSetter(func(q *Quote) *Decimal { return &q.Change }, "cng", "Change"),
	"nc":   decimalSetter(func(q *Quote) *Decimal { return &q.ChangePercent }, "nc", "ChangePercent"),
	"tbq":  intSetter(func(q *Quote) *int64 { return &q.TotalBuyQuantity }, "tbq", "TotalBuyQuantity"),
	"tsq":  intSetter(func(q *Quote) *int64 { return &q.TotalSellQuantity }, "tsq", "TotalSellQuantity"),
	"oi":   intSetter(func(q *Quote) *int64 { return &q.OpenInterest }, "oi", "OpenInterest"),
	"lcl":  decimalSetter(func(q *Quote) *Decimal { return &q.LowerCircuitLimit }, "lcl", "LowerCircuitLimit"),
	"ucl":  decimalSetter(func(q *Quote) *Decimal { return &q.UpperCircuitLimit }, "ucl", "UpperCircuitLimit"),
	"fdtm": timeSetter(func(q *Quote) *time.Time { return &q.FeedTime }, "fdtm", "FeedTime"),
	"ftm0": timeSetter(func(q *Quote) *time.Time { return &q.FeederTime }, "ftm0", "FeederTime"),
	"dtm1": timeSetter(func(q *Quote) *time.Time { return &q.DDSTime }, "dtm1", "DDSTime"),

	"bp":    decimalSetter(func(q *Quote) *Decimal { return &q.BestBidPrice }, "bp", "BestBidPrice"),
	"bq":    optionalIntSetter(func(q *Quote) **int64 { return &q.BestBidQuantity }, "bq", "BestBidQuantity"),
	"sp":    decimalSetter(func(q *Quote) *Decimal { return &q.BestAskPrice }, "sp", "BestAskPrice"),
	"bs":    optionalIntSetter(func(q *Quote) **int64 { return &q.BestAskQuantity }, "bs", "BestAskQuantity"),
	"poi":   optionalIntSetter(func(q *Quote) **int64 { return &q.PreviousOpenInterest }, "poi", "PreviousOpenInterest"),
	"oicng": optionalIntSetter(func(q *Quote) **int64 { return &q.OpenInterestChange }, "oicng", "OpenInterestChange"),
	"oinc":  decimalSetter(func(q *Quote) *Decimal { return &q.OpenInterestChangePercent }, "oinc", "OpenInterestChangePercent"),
	"mul":   intSetter(func(q *Quote) *int64 { return &q.Multiplier }, "mul", "Multiplier"),
	"prec":  intSetter(func(q *Quote) *int64 { return &q.Precision }, "prec", "Precision"),
}

func (q *Quote) setExtra(key, value string) {
	if q.Extra == nil {
		q.Extra = map[string]string{}
	}
	q.Extra[key] = value
}

func timeSetter(field func(*Quote) *time.Time, wireKey, goName string) func(*Quote, rawFrame) (string, error) {
	return func(q *Quote, f rawFrame) (string, error) {
		v, ok := fieldString(f, wireKey)
		if !ok {
			return "", nil
		}
		t, err := parseFeedTime(v)
		if err != nil {
			q.setExtra(wireKey+"_unparsed", v)
			return goName, nil
		}
		*field(q) = t
		return goName, nil
	}
}

// optionalIntSetter stores a fresh pointer each time, so copies of a Quote
// handed to the caller never change underneath them.
func optionalIntSetter(field func(*Quote) **int64, wireKey, goName string) func(*Quote, rawFrame) (string, error) {
	return func(q *Quote, f rawFrame) (string, error) {
		v, present, err := fieldInt64(f, wireKey)
		if !present || err != nil {
			return "", nil
		}
		*field(q) = &v
		return goName, nil
	}
}

func decimalSetter(field func(*Quote) *Decimal, wireKey, goName string) func(*Quote, rawFrame) (string, error) {
	return func(q *Quote, f rawFrame) (string, error) {
		if v, ok := fieldDecimal(f, wireKey); ok {
			*field(q) = v
			return goName, nil
		}
		return "", nil
	}
}

func intSetter(field func(*Quote) *int64, wireKey, goName string) func(*Quote, rawFrame) (string, error) {
	return func(q *Quote, f rawFrame) (string, error) {
		v, present, err := fieldInt64(f, wireKey)
		if !present {
			return "", nil
		}
		if err != nil {
			return "", nil // malformed integer: leave the previous value, do not fail the whole tick
		}
		*field(q) = v
		return goName, nil
	}
}

// knownQuoteWireKeys is quoteFieldSetters' key set plus the routing and
// receive-stamp keys, so mergeQuote can tell a genuinely unknown field
// (destined for Extra) from one it handles elsewhere.
var knownQuoteWireKeys = buildKnownQuoteKeys()

func buildKnownQuoteKeys() map[string]bool {
	out := map[string]bool{"e": true, "tk": true, "name": true, "rt": true}
	for k := range quoteFieldSetters {
		out[k] = true
	}
	return out
}

// mergeQuote applies one delta frame onto the persisted quote state,
// returning the sorted Go field names this specific delta changed. Fields
// the wire did not send keep their previous value -- ticks are deltas, and
// this is the merge the plan requires so a caller never sees nulls for
// fields that simply did not move this time.
func mergeQuote(state *Quote, frame rawFrame) []string {
	if t, ok := parseReceivedTime(frame); ok {
		state.ReceivedTime = t
	}
	var changed []string
	for _, setter := range quoteFieldSetters {
		name, err := setter(state, frame)
		if err == nil && name != "" {
			changed = append(changed, name)
		}
	}
	for wireKey, raw := range frame {
		if knownQuoteWireKeys[wireKey] {
			continue
		}
		state.setExtra(wireKey, rawJSONText(raw))
		changed = append(changed, wireKey)
	}
	sortUnique(changed)
	return changed
}

// mergeTopOfBook applies the four top-of-book fields a full-mode quote tick
// carries onto a persisted one-level bid/ask pair, returning the sorted
// field names changed. Field names here match DepthLevel's own field names,
// prefixed Bid/Ask, so a caller reading Changed does not need to know the
// wire's bp/bq/sp/bs.
func mergeTopOfBook(bid, ask *DepthLevel, frame rawFrame) []string {
	var changed []string
	if v, ok := fieldDecimal(frame, "bp"); ok {
		bid.Price = v
		changed = append(changed, "BidPrice")
	}
	if v, present, err := fieldInt64(frame, "bq"); present && err == nil {
		bid.Quantity = v
		changed = append(changed, "BidQuantity")
	}
	if v, ok := fieldDecimal(frame, "sp"); ok {
		ask.Price = v
		changed = append(changed, "AskPrice")
	}
	if v, present, err := fieldInt64(frame, "bs"); present && err == nil {
		ask.Quantity = v
		changed = append(changed, "AskQuantity")
	}
	sortUnique(changed)
	return changed
}

// depthLevelSuffixes pairs each of the five levels' price/quantity suffix
// with its order-count suffix. The two numbering bases differ (plan, Phase
// 0): price and quantity start unsuffixed at level 1 and count 1..4 for
// levels 2..5, but order counts start at 1 for level 1 and count 1..5 --
// so level n is bp{n-1} (empty string for n=1) but bno{n}. Naive index
// pairing is the exact off-by-one trap the plan calls out; this table makes
// the pairing explicit instead of computed.
var depthLevelSuffixes = [5]struct{ priceQty, order string }{
	{"", "1"},
	{"1", "2"},
	{"2", "3"},
	{"3", "4"},
	{"4", "5"},
}

// mergeDepth applies a five-level `dp` delta onto persisted five-level bid
// and ask arrays, returning the sorted changed field names ("Bid1Price",
// "Ask3Orders", ...). Absent levels/fields on this delta keep their
// previous value, same as mergeQuote.
func mergeDepth(bids, asks *[5]DepthLevel, frame rawFrame) []string {
	var changed []string
	for i, suf := range depthLevelSuffixes {
		level := i + 1
		if v, ok := fieldDecimal(frame, "bp"+suf.priceQty); ok {
			bids[i].Price = v
			changed = append(changed, depthFieldName("Bid", level, "Price"))
		}
		if v, present, err := fieldInt64(frame, "bq"+suf.priceQty); present && err == nil {
			bids[i].Quantity = v
			changed = append(changed, depthFieldName("Bid", level, "Quantity"))
		}
		if v, present, err := fieldInt64(frame, "bno"+suf.order); present && err == nil {
			bids[i].Orders = v
			changed = append(changed, depthFieldName("Bid", level, "Orders"))
		}
		if v, ok := fieldDecimal(frame, "sp"+suf.priceQty); ok {
			asks[i].Price = v
			changed = append(changed, depthFieldName("Ask", level, "Price"))
		}
		if v, present, err := fieldInt64(frame, "bs"+suf.priceQty); present && err == nil {
			asks[i].Quantity = v
			changed = append(changed, depthFieldName("Ask", level, "Quantity"))
		}
		if v, present, err := fieldInt64(frame, "sno"+suf.order); present && err == nil {
			asks[i].Orders = v
			changed = append(changed, depthFieldName("Ask", level, "Orders"))
		}
	}
	sortUnique(changed)
	return changed
}

func depthFieldName(side string, level int, field string) string {
	return side + strconv.Itoa(level) + field
}

// mergeDepthInfo applies the non-ladder fields of a depth delta, returning
// the names changed, unknown fields included.
func mergeDepthInfo(state *Depth, frame rawFrame) []string {
	var changed []string
	if t, ok := parseReceivedTime(frame); ok {
		state.ReceivedTime = t
	}
	for wireKey, raw := range frame {
		var name string
		switch wireKey {
		case "e", "tk", "name", "rt":
			continue
		case "ts":
			state.TradingSymbol, name = strings.TrimSpace(rawJSONText(raw)), "TradingSymbol"
		case "ftm0":
			state.FeederTime, name = mergeTime(state.FeederTime, rawJSONText(raw)), "FeederTime"
		case "dtm1":
			state.DDSTime, name = mergeTime(state.DDSTime, rawJSONText(raw)), "DDSTime"
		case "mul":
			if v, _, err := fieldInt64(frame, wireKey); err == nil {
				state.Multiplier, name = v, "Multiplier"
			}
		case "prec":
			if v, _, err := fieldInt64(frame, wireKey); err == nil {
				state.Precision, name = v, "Precision"
			}
		default:
			if depthLadderKeys[wireKey] {
				continue
			}
			if state.Extra == nil {
				state.Extra = map[string]string{}
			}
			state.Extra[wireKey], name = rawJSONText(raw), wireKey
		}
		if name != "" {
			changed = append(changed, name)
		}
	}
	return changed
}

var depthLadderKeys = buildDepthLadderKeys()

func buildDepthLadderKeys() map[string]bool {
	out := map[string]bool{}
	for _, suf := range depthLevelSuffixes {
		out["bp"+suf.priceQty], out["bq"+suf.priceQty], out["bno"+suf.order] = true, true, true
		out["sp"+suf.priceQty], out["bs"+suf.priceQty], out["sno"+suf.order] = true, true, true
	}
	return out
}

// mergeTime keeps the previous value when raw does not parse.
func mergeTime(previous time.Time, raw string) time.Time {
	t, err := parseFeedTime(raw)
	if err != nil {
		return previous
	}
	return t
}

// mergeIndex applies one index delta onto the persisted index state,
// returning the sorted Go field names changed. `tk` is the index's name on
// this frame. The library's own names are camelCase (openingPrice), so keys
// are matched without regard to case.
func mergeIndex(state *Index, frame rawFrame) []string {
	var changed []string
	if t, ok := parseReceivedTime(frame); ok {
		state.ReceivedTime = t
	}
	if v, ok := fieldString(frame, "tk"); ok {
		state.IndexName = strings.TrimSpace(v)
		changed = append(changed, "IndexName")
	}
	for wireKey, raw := range frame {
		text := strings.TrimSpace(rawJSONText(raw))
		var name string
		switch strings.ToLower(wireKey) {
		case "e", "tk", "name", "rt":
			continue
		case "ts":
			state.TradingSymbol, name = text, "TradingSymbol"
		case "iv":
			state.IndexValue, name = Decimal(text), "IndexValue"
		case "ic":
			state.PreviousClose, name = Decimal(text), "PreviousClose"
		case "openingprice":
			state.Open, name = Decimal(text), "Open"
		case "highprice":
			state.High, name = Decimal(text), "High"
		case "lowprice":
			state.Low, name = Decimal(text), "Low"
		case "yh":
			state.YearHigh, name = Decimal(text), "YearHigh"
		case "yl":
			state.YearLow, name = Decimal(text), "YearLow"
		case "cng":
			state.Change, name = Decimal(text), "Change"
		case "nc":
			state.ChangePercent, name = Decimal(text), "ChangePercent"
		case "tvalue":
			state.FeedTime, name = mergeTime(state.FeedTime, text), "FeedTime"
		case "ftm0":
			state.FeederTime, name = mergeTime(state.FeederTime, text), "FeederTime"
		case "dtm1":
			state.DDSTime, name = mergeTime(state.DDSTime, text), "DDSTime"
		case "mul":
			if v, _, err := fieldInt64(frame, wireKey); err == nil {
				state.Multiplier, name = v, "Multiplier"
			}
		case "prec":
			if v, _, err := fieldInt64(frame, wireKey); err == nil {
				state.Precision, name = v, "Precision"
			}
		default:
			if state.Extra == nil {
				state.Extra = map[string]string{}
			}
			state.Extra[wireKey], name = rawJSONText(raw), wireKey
		}
		if name != "" {
			changed = append(changed, name)
		}
	}
	sortUnique(changed)
	return changed
}

func rawJSONText(raw json.RawMessage) string {
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return strings.TrimSpace(string(raw))
}

func sortUnique(items []string) {
	if len(items) < 2 {
		return
	}
	// Small slices (at most a few dozen fields) -- insertion sort plus a
	// dedupe pass is plenty and keeps this dependency-free.
	for i := 1; i < len(items); i++ {
		for j := i; j > 0 && items[j-1] > items[j]; j-- {
			items[j-1], items[j] = items[j], items[j-1]
		}
	}
}
