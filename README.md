# high-openapi

Official Go SDK for the [HIGH Open API](https://openapi.high.live). Typed
against the canonical OpenAPI contract, generated with
[oapi-codegen](https://github.com/oapi-codegen/oapi-codegen).

## Install

```bash
go get github.com/high-oss/High_Go
```

Go 1.23 or newer.

## Quickstart

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	highopenapi "github.com/high-oss/High_Go"
)

func main() {
	high, err := highopenapi.New(highopenapi.Options{
		Environment: highopenapi.EnvironmentSandbox, // or EnvironmentProduction (the default)
		APIKey:      os.Getenv("HIGH_API_KEY"),
		AccessToken: os.Getenv("HIGH_ACCESS_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}

	funds, err := high.Portfolio.Funds(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(funds.AvailableBalance)
}
```

See `Example` and `Example_errors` in `example_test.go` for a runnable,
`go test`-checked version of this against a local server.

## Configuration

| Option | Default | Notes |
|---|---|---|
| `Environment` | `EnvironmentProduction` | `EnvironmentProduction` or `EnvironmentSandbox` |
| `BaseURL` | from `Environment` | Overrides the REST host |
| `WSBaseURL` | from `Environment` | Datafeed socket host, used by `Feed` (see [Live datafeed](#live-datafeed)) |
| `VersionPath` | `"v1"` | The segment between host and operation path. `nil` means "not set"; `Ptr("")` is a valid, explicit unversioned host |
| `APIKey` | `HIGH_API_KEY` | Sent as `x-api-key`, for `Auth.GenerateAccessToken` |
| `AccessToken` | `HIGH_ACCESS_TOKEN` | Sent as `Authorization: Bearer` |
| `TimeoutMs` | `30000` | Per request, covering the whole exchange. `nil` means "not set"; must be `> 0` |
| `MaxRetries` | `2` | Idempotent reads only. `nil` means "not set"; must be `>= 0` |
| `MaxRetryDelayMs` | `30000` | Ceiling on one retry delay; a longer `Retry-After` fails fast. `nil` means "not set"; must be `> 0` |
| `LogLevel` | `LogLevelSilent` | `silent`, `error`, `warn`, `info`, `debug` |
| `LogSink` | stderr | Where log lines go |
| `UserAgent` | — | Appended to the SDK's own |
| `HTTPClient` | `http.DefaultClient` | Transport override |
| `InstrumentsAllowedHosts` | the instrument list's CDN host | Hosts the instrument list may be downloaded from; a file whose host is not on this list is refused before any request is made |

`TimeoutMs`, `MaxRetries`, `MaxRetryDelayMs` and `VersionPath` are `*int`/
`*string` rather than plain values, because their zero value is a real,
valid, explicitly-rejected or explicitly-meaningful input (an explicit
`TimeoutMs: 0` must fail construction naming the option, and an explicit
empty `VersionPath` is a legitimate unversioned host) — a bare `int`/`string`
field cannot tell "not set" apart from "set to the zero value". Use the
`Ptr` helper: `highopenapi.Options{TimeoutMs: highopenapi.Ptr(5000)}`.

Host resolution order: explicit `BaseURL`, then explicit `Environment`, then
`HIGH_BASE_URL`, then `HIGH_ENVIRONMENT`, then production. An unknown
environment returns an error from `New`, naming the valid values — never at
request time. An explicit `Environment` also suppresses `HIGH_BASE_URL` /
`HIGH_WS_BASE_URL`, so a value left in a shell profile cannot silently route
a client written as `Environment: EnvironmentSandbox` at production.

Sandbox and production issue **separate API keys**. Switching environment
means switching credentials too; the SDK does not rewrite them for you.

## Authentication

The SDK covers the **TOTP flow**, which is one call:

```go
high, _ := highopenapi.New(highopenapi.Options{APIKey: os.Getenv("HIGH_API_KEY")})

token, err := high.Auth.GenerateAccessToken(context.Background(), "C1", "123456")
if err != nil {
	log.Fatal(err)
}

// Use it for everything else.
trading, _ := highopenapi.New(highopenapi.Options{AccessToken: token.AccessToken})
```

A HIGH access token lasts 24 hours. The SDK attaches whatever you give it and
**does not refresh** — minting the next one needs a fresh TOTP, so the timing
is yours to choose. Configuration is settled at construction, so a new token
means a new client.

### What this SDK does not do

It wraps the TOTP endpoint and nothing else from the auth area. The redirect
consent flow (`/auth/generate-consent`, `/auth/login`, `/auth/consume-consent`)
is not part of the SDK; if you need it, call those endpoints directly.

`token.DataPlan` reports the Data API subscription as it was when the token
was issued. It is a pointer, and `PlanCode` and `ExpiresAt` are absent when
there is no active plan. It is informational: every Data API call checks the
subscription at that moment.

## Errors

Every failure is an `*APIError` — the one exported error type, recoverable
with `errors.As`. Transport failures and timeouts carry `Status: 0`. No raw
transport error and no JSON decode error escapes the SDK.

```go
import "errors"

_, err := high.Orders.Place(ctx, order)
var apiErr *highopenapi.APIError
if errors.As(err, &apiErr) {
	apiErr.Status    // HTTP status, or 0 for transport failures
	apiErr.Code      // e.g. "ORDER_REJECTED" — see ErrorCodes
	apiErr.RequestID // quote this in support tickets
	apiErr.OrderID   // set on some ORDER_REJECTED errors, see below
	apiErr.Messages  // validation errors return several
	apiErr.Body      // the parsed payload, for a non-standard error
}
```

`ErrorCodes` holds the documented catalogue. The gateway can return codes
outside it, so `Code` is a plain `string` — compare against the constants,
but do not assume the set is closed.

`OrderID` is set only on `ORDER_REJECTED`, when the broker registered the
order before rejecting it. That order is in the order book, so look it up
there before you place it again. It is empty otherwise.

## Retries

Retried: `GET` and `HEAD` only, on 429, 500, 502, 503 and 504, honouring
`Retry-After` in both its seconds and HTTP-date forms, with exponential
backoff and jitter otherwise. A `Retry-After` longer than `MaxRetryDelayMs`
(30s by default) is not waited out — the SDK gives up and returns an error,
rather than blocking your call inside a retry it cannot interrupt.

Never retried: `POST`, `PATCH` and `DELETE`. A retried `Orders.Place` would be
a duplicate order, and a retried square-off would be a second square-off.

## Logging

Off by default. Each level prints itself and everything more severe.

```go
high, _ := highopenapi.New(highopenapi.Options{AccessToken: token, LogLevel: highopenapi.LogLevelDebug})
// 2026-09-28T17:05:12.345Z DEBUG HIGH -> POST https://openapi.high.live/v1/orders
//   map[body:map[quantity:1 tradeSide:B tradingSymbol:RELIANCE-EQ …]]
// 2026-09-28T17:05:12.488Z DEBUG HIGH <- 200 in 143ms https://openapi.high.live/v1/orders
//   map[body:map[error: orderId:2609250000123456] requestId:a1b2c3]
```

| Level | What it prints |
|---|---|
| `error` | API error responses (status, code, requestId), timeouts, transport failures |
| `warn` | Each retry, and giving up when `Retry-After` exceeds the ceiling |
| `info` | One line per request: method and URL |
| `debug` | The above plus request and response bodies, and response timing |

Every line is prefixed with an ISO-8601 timestamp and the level.

Credentials never reach the log. Headers are not logged at all, and the
`tOtp`, `apiKey`, `accessToken`, `tokenId` and `stepToken` query parameters
are replaced with `REDACTED` — so debug logs are safe to ship to an
aggregator. Pass `LogSink` (anything satisfying the `LogSink` interface) to
route lines somewhere other than stderr.

## Cancellation

Every method takes a `context.Context` as its first argument — Go's
cancellation primitive, and the mechanism the whole-exchange timeout and the
retry policy are both built on. A caller's cancellation is surfaced
unchanged: never converted into a timeout, never retried, and honoured
during a retry's sleep as well as during the request itself.

```go
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()
quotes, err := high.Scrips.Quotes(ctx, highopenapi.QuotesRequest{
	Symbols: highopenapi.Ptr([]string{"RELIANCE-EQ"}),
})
```

## Resources

29 operations across six namespaces.

| Namespace | Methods |
|---|---|
| `Auth` | `GenerateAccessToken` |
| `Orders` | `Place` · `Modify` · `Get` · `Cancel` · `List` · `Trades` · `TradesFor` · `Charges` · `Margin` |
| `Portfolio` | `Positions` · `Holdings` · `Funds` · `ConvertPosition` · `SetStoploss` · `SetTarget` · `ExitAllPositions` · `ExitPosition` |
| `Profile` | `Get` |
| `Scrips` | `Quotes` · `Ohlc` · `Depth` · `Expiries` · `FutureData` · `Historical` · `Intraday` · `OptionChain` · `Technicals` |
| `Market` | `Status` |

Each method returns the response's `data` — the `{requestId, data}` envelope
is unwrapped for you, and `RequestID` reaches you on the error.

A few shapes worth knowing, because they are not what you might guess:

```go
// Quotes and Ohlc return a MAP keyed by trading symbol, not a slice.
quotes, _ := high.Scrips.Quotes(ctx, highopenapi.QuotesRequest{Symbols: highopenapi.Ptr([]string{"RELIANCE-EQ"})})
quotes["RELIANCE-EQ"].LTP

// Historical returns COLUMNAR arrays — index i across them is one candle —
// and takes FromTime/ToTime as epoch seconds (int). The instrument is named by
// TradingSymbol, or by ExchangeSegment + ScripCode; Intraday takes the same two.
candles, _ := high.Scrips.Historical(ctx, highopenapi.HistoricalRequest{
	TradingSymbol: highopenapi.Ptr("RELIANCE-EQ"), Interval: "1D",
	FromTime: 1789929000, ToTime: 1790330400,
})
candles.Close[0] // not candles[0].Close

// Positions and Holdings both have a Snapshot, with DIFFERENT shapes.
positions, _ := high.Portfolio.Positions(ctx)
positions.Snapshot.TotalPL
holdings, _ := high.Portfolio.Holdings(ctx)
holdings.Snapshot.Investment

// scripCode is a STRING on Order/Trade, an INT on ScripInfo — the generated
// types describe the API as it is; this SDK does not normalise it.

// Order.Error is nullable (*string), and Order.TradingSymbol may be absent
// (*string) when the instrument is not in the local master.

// An OptionLeg may be entirely empty (every field is optional), and its
// Touchline may be nil when the quote feed has no entry for that strike.
```

Intraday takes the same two ways of naming an instrument as Historical, and
returns the same columnar shape, for the most recent trading session:

```go
candles, _ := high.Scrips.Intraday(ctx, highopenapi.IntradayRequest{
	TradingSymbol: highopenapi.Ptr("RELIANCE-EQ"), Interval: "5m",
})
// or, by scrip code:
candles, _ = high.Scrips.Intraday(ctx, highopenapi.IntradayRequest{
	ExchangeSegment: highopenapi.Ptr(generated.IntradayJSONBodyExchangeSegmentNSE),
	ScripCode:       highopenapi.Ptr("2885"), Interval: "5m",
})
```

### Technical indicators

`Scrips.Technicals` returns indicator values for 1 to 5 NSE/BSE equity or
index instruments at one timeframe (`1`, `5`, `15` or `D`), with 1 to 30
indicators: SMA and EMA (5, 10, 20, 50, 100, 200), RSI, MACD, stochastics,
ATR, ADX, DMI and pivot points, among others. Each id is a `generated`
constant such as `generated.RSI14`. Only closed candles are used. It needs a
Data API subscription and is limited to 20 calls a minute and 1200 an hour.

```go
technicals, err := high.Scrips.Technicals(ctx, highopenapi.TechnicalsRequest{
	Scrips:     []highopenapi.TechnicalsScrip{{TradingSymbol: highopenapi.Ptr("RELIANCE-EQ")}},
	Timeframe:  generated.TechnicalsJSONBodyTimeframeD,
	Indicators: []generated.TechnicalsJSONBodyIndicators{generated.RSI14, generated.MACD},
})
if err != nil {
	log.Fatal(err)
}
for _, result := range technicals.Results {
	if result.Error != nil { // this scrip failed; the call did not
		log.Println(result.TradingSymbol, result.Error.Code)
		continue
	}
	if result.Data == nil {
		continue
	}
	data := *result.Data
	rsi, ok := highopenapi.IndicatorNumber(data["RSI_14"])  // one number
	macd, ok := highopenapi.IndicatorFields(data["MACD"])   // macd, signal, hist
}
```

A value is either a number or a set of named numbers, so read it with
`IndicatorNumber` or `IndicatorFields`. Sets come from `STOCH` (`k`, `d`),
`MACD` (`macd`, `signal`, `hist`), `DMI_14` (`adx`, `plusDi`, `minusDi`) and
the pivots (`pivot`, `r1` to `r3`, `s1` to `s3`; `PIVOT_CAMARILLA` also `r4`
and `s4`). An indicator without enough history is missing from `Data`, and
both helpers then return `ok == false`. `AsOf`, `Close` and `Data` are
pointers and are absent when there is nothing to report. See
`ExampleScripsResource_Technicals` for a runnable version.

### Option-chain Greeks

Set `IncludeGreeks` to add Black-Scholes implied volatility and Greeks to
`OptionChain`. `Rate` is the risk-free rate as a fraction, from 0 to 0.25
(default 0.065), and is used only with `IncludeGreeks`.

```go
chain, err := high.Scrips.OptionChain(ctx, highopenapi.OptionChainRequest{
	TradingSymbol: "RELIANCE-EQ",
	IncludeGreeks: highopenapi.Ptr(true),
	Rate:          highopenapi.Ptr(float32(0.065)),
})
if err != nil {
	log.Fatal(err)
}
for _, row := range chain.OptionChain {
	if a := row.Call.Analytics; a != nil && a.Delta != nil {
		fmt.Println(row.StrikePrice, *a.Delta)
	}
}
```

- Each leg's `Analytics` has `Iv` (percent), `Delta`, `Gamma`, `Theta` (per
  calendar day), `Vega` (per volatility point), `Rho`, `Intrinsic` and
  `TimeValue`.
- `chain.Summary` has the ATM strike and IV, straddle price, expected move,
  total call and put OI, PCR and max pain, over the strikes returned.
- `chain.Pricing` has the inputs used: model, price basis, spot, expiry,
  time to expiry, rate and dividend yield.

All of these are optional. A value that cannot be computed is absent, so check
each pointer for `nil`.

### Quantities and MCX

Order quantities are in **units** (lots × lot size) on every exchange,
including MCX: place, modify, the order book, trades, positions and exits.
On MCX, a quantity that is not a whole number of lots is rejected with
`QUANTITY_NOT_IN_LOTS`. If your code sent MCX quantities in lots, multiply
them by the lot size.

One exception on the way back: `Orders.Charges` takes units, but the
`Quantity` it returns (and `Funding.Quantity`) is in lots for instruments
with a lot size above 1.

### Other response fields

- `Funds.NormalMarginUtilised` and `Funds.MtfMarginUtilised`: margin utilised
  on normal and MTF positions, as positive amounts.
- `OrderCharges.Funding`: the split between your margin and broker funding.
  Present only for MTF on an MTF-eligible equity.
- `MarketStatus.Ocassion`: the holiday name, or `Weekend`; absent on a trading
  day. The spelling is the API's.
- `Touchline.Volume`: derivatives only, and currently usually absent.
- `Historical` and `Intraday` also accept the `NSECDS` and `MCX` exchange
  segments.

### Stop-loss and target

`SetStoploss` and `SetTarget` place an exit order for an open position, or
amend the existing one. The quantity comes from the live position, so you send
only the price. Both return a `generated.PositionRiskOrderResult`, with
`Action` (`PLACED` or `MODIFIED`), `OrderId` and `LimitPrice`.

```go
res, _ := high.Portfolio.SetStoploss(ctx, highopenapi.SetStoplossRequest{
	TradingSymbol: highopenapi.Ptr("RELIANCE-EQ"),
	ProductType:   generated.SetPositionStoplossJSONBodyProductTypeINTRADAY,
	Flavor:        generated.SetPositionStoplossJSONBodyFlavorREGULAR,
	TriggerPrice:  2400,
})
res, _ = high.Portfolio.SetTarget(ctx, highopenapi.SetTargetRequest{
	TradingSymbol: highopenapi.Ptr("RELIANCE-EQ"),
	ProductType:   generated.SetPositionTargetJSONBodyProductTypeINTRADAY,
	Flavor:        generated.SetPositionTargetJSONBodyFlavorREGULAR,
	TargetPrice:   2450,
})
```

These calls place live orders. They need a static IP registered with HIGH,
and they are never retried. After a timeout, check the position's orders
before you send the call again.

## Instrument list

`Instruments` fetches the scrip master — every scrip HIGH knows, per
category — as the `Instrument` type. It needs no credentials at all: no
`APIKey`, no `AccessToken`. Five categories are published:

| Category | Constant | Covers |
|---|---|---|
| `all` | `InstrumentAll` | Every scrip |
| `equity` | `InstrumentEquity` | NSE/BSE cash |
| `derivatives` | `InstrumentDerivatives` | NSE/BSE futures and options |
| `commodity` | `InstrumentCommodity` | MCX futures, options and spot |
| `etfs` | `InstrumentEtfs` | NSE/BSE ETFs |

The streaming form is the primary API — `all` and `derivatives` run into the
tens of megabytes, so reading the whole thing into memory first is
unfriendly by default:

```go
for instrument, err := range high.Instruments.Stream(ctx, highopenapi.InstrumentEquity) {
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(instrument.TradingSymbol, instrument.ScripCode)
}
```

`List` is the eager form, for when you genuinely want every row in memory at once:

```go
rows, err := high.Instruments.List(ctx, highopenapi.InstrumentEquity)
```

Both take `context.Context` first; breaking out of `Stream`'s loop early
closes the underlying connection cleanly. The two largest files can take
longer than the client's default 30s `TimeoutMs` to download on a slow
connection — that setting still governs ordinary operations, but a fetch
here is bounded only by the context you pass, so give it a longer deadline
rather than raising the client-wide default:

```go
ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
defer cancel()
rows, err := high.Instruments.List(ctx, highopenapi.InstrumentAll)
```

Each row is an `Instrument` with all 17 columns:

| Field | Type | Notes |
|---|---|---|
| `Exchange` | `string` | `NSE`, `BSE` or `MCX` |
| `Segment` | `string` | |
| `InstrumentType` | `string` | e.g. `EQUITY`, `IDX`, `FUTSTK`, `OPTSTK` |
| `TradingSymbol` | `string` | The symbol every other operation takes |
| `ScripKey` | `string` | e.g. `NSE@2885` |
| `ISIN` | `string` | Blank where not applicable |
| `ScripCode` | `int` | Broker-assigned numeric ID |
| `Symbol` | `string` | |
| `Name` | `string` | |
| `GroupSeries` | `string` | |
| `HasFnO` | `int` | `0`/`1` |
| `UnderlyingSymbol` | `string` | Blank for a non-derivative |
| `Expiry` | `string` | Date; blank outside derivatives |
| `OptionType` | `string` | Blank outside options |
| `StrikePrice` | `*float64` | `nil` when blank — see below |
| `PriceTick` | `int` | **Not normalised** — see below |
| `LotSize` | `int` | |

Every field is its plain zero value when the CSV cell is blank, except
`StrikePrice`. `ScripCode`, `HasFnO`, `PriceTick` and `LotSize` never take a
genuine zero in real data — no real broker token, lot size or price tick is
`0`, and `HasFnO`'s own false state *is* zero — so a blank cell and a real
value can never be confused for these four. `StrikePrice` is different:
every non-option row has no strike at all, and a caller might reasonably
compare a strike against `0` somewhere downstream, so leaving it a plain
`float64` would let a blank cell silently read as "strike price zero"
instead of "not applicable". It is `*float64`: `nil` means the cell was
blank.

`PriceTick` is carried exactly as published, unnormalised — its scale
(paise, rupees, or something else) varies by segment, and rescaling it here
would be a silent pricing bug baked into every caller.

The list is rebuilt once each trading morning and does not change
intraday — cache it for the day rather than re-fetching on every call.

## Live datafeed

`Feed` streams live quotes, market depth and index values over a WebSocket. It
is separate from the REST `Client`, but is built from the same `Options` and
credentials.

It is **production only**. The host is `wss://open-feed.high.live`, resolved
automatically; `Options.WSBaseURL` or `HIGH_WS_BASE_URL` overrides it. There
is no sandbox feed, so `NewFeed` returns an error for
`Environment: EnvironmentSandbox` (or `HIGH_ENVIRONMENT=sandbox`).

- [Requirements and install](#requirements-and-install)
- [Feed quick start](#feed-quick-start)
- [Scrip keys and exchanges](#scrip-keys-and-exchanges)
- [Subscribing](#subscribing)
- [Unsubscribing](#unsubscribing)
- [Channels and modes](#channels-and-modes)
- [Index feed](#index-feed)
- [Data models](#data-models)
- [Events, errors and reconnection](#events-errors-and-reconnection)
- [Limits and known limitations](#limits-and-known-limitations)

### Requirements and install

- Go 1.23 or newer.
- `go get github.com/high-oss/High_Go`. There is nothing else to install.
- An access token for an account with a Data API subscription, passed as
  `Options.AccessToken` or in `HIGH_ACCESS_TOKEN`.

The wire protocol is handled by the HyperSync datafeed library, vendored in
`internal/hsgolib`. It is third-party code and is not covered by this
repository's MIT licence; see
[`THIRD-PARTY-NOTICES.md`](THIRD-PARTY-NOTICES.md). The only additional module
dependency is [`github.com/coder/websocket`](https://github.com/coder/websocket).

### Feed quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	highopenapi "github.com/high-oss/High_Go"
)

func main() {
	feed, err := highopenapi.NewFeed(highopenapi.Options{
		AccessToken: os.Getenv("HIGH_ACCESS_TOKEN"),
	})
	if err != nil {
		log.Fatal(err)
	}
	defer feed.Close()

	// Ctrl+C cancels ctx, which closes the feed and ends the loop below.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := feed.Connect(ctx); err != nil {
		log.Fatal(err)
	}
	if err := feed.SubscribeQuotes(ctx, []string{"NSE@2885", "NSE@22"}); err != nil {
		log.Fatal(err)
	}

	for quote := range feed.Quotes() {
		fmt.Println(quote.ScripKey, quote.LastTradedPrice, quote.ChangePercent)
	}
}
```

`Example_feed` in `example_test.go` is a runnable, `go test`-checked example
against a local server.

### Scrip keys and exchanges

Every method takes HIGH scrip keys of the form `<Exchange>@<Token>`, such as
`NSE@2885`. These are the values of `Instrument.ScripKey` in the instrument
list.

| Prefix | `FeedExchange` constant |
|---|---|
| `NSE@` | `FeedExchangeNSE` |
| `NSEFO@` | `FeedExchangeNSEFO` |
| `BSE@` | `FeedExchangeBSE` |
| `BSEFO@` | `FeedExchangeBSEFO` |
| `MCXFO@` | `FeedExchangeMCXFO` |

MCX spot (`MCX@`) has no live feed and is refused.

Keys can be passed as strings, or built as typed values:

```go
key, err := highopenapi.ParseScripKey("NSE@2885") // rejects anything malformed
if err != nil {
	log.Fatal(err)
}
fmt.Println(key.Exchange, key.Token, key.String()) // NSE 2885 NSE@2885
```

### Subscribing

There are separate methods for each kind of data:

| Kind | Methods | Delivered on |
|---|---|---|
| Quotes | `SubscribeQuotes`, `UnsubscribeQuotes`, `SnapshotQuotes` | `Quotes()`; the best bid and ask also on `Depths()` |
| Five-level depth | `SubscribeDepth`, `UnsubscribeDepth`, `SnapshotDepth` | `Depths()` |
| Indices | `SubscribeIndices`, `UnsubscribeIndices`, `SnapshotIndices` | `Indices()` |

Call them after `Connect`. The quote and index methods take an optional
`FeedMode`.

```go
keys := []string{"NSE@2885"}

err = feed.SubscribeQuotes(ctx, keys) // full mode, the default for quotes
err = feed.SubscribeQuotes(ctx, keys, highopenapi.FeedModeLite)
err = feed.SubscribeDepth(ctx, keys)
```

Every method also has a `...Request` form that takes a typed `FeedRequest`:

```go
err = feed.SubscribeQuotesRequest(ctx, highopenapi.FeedRequest{
	ScripKeys: []highopenapi.ScripKey{{Exchange: highopenapi.FeedExchangeNSE, Token: "2885"}},
	Mode:      highopenapi.FeedModeFull,
})
```

A method validates all its keys before sending anything, so one bad key fails
the whole call.

**Snapshots** request a one-off update, delivered like any other. For an
instrument you already hold, the SDK asks the server for a snapshot. For one
you do not hold, it subscribes, delivers the first update and unsubscribes.

```go
err = feed.SnapshotQuotes(ctx, []string{"NSE@22"})
```

#### Argument models

| Type | Fields or values |
|---|---|
| `FeedRequest` | `ScripKeys []ScripKey`; `Mode FeedMode` (empty means full for quotes and lite for indices; ignored by the depth methods) |
| `ScripKey` | `Exchange FeedExchange`; `Token string` (digits only) |
| `FeedExchange` | The five constants listed above |
| `FeedMode` | `FeedModeLite` (`"lite"`), `FeedModeFull` (`"full"`) |
| `FeedChannel` | `FeedChannelLite` 1, `FeedChannelFull` 2, `FeedChannelDepth` 3, `FeedChannelIndex` 4, `FeedChannelIndexFull` 5 |

The connection itself is configured through `Options`: `AccessToken`,
`Environment`, `WSBaseURL`, `LogLevel` and `LogSink`.

### Unsubscribing

Each call removes exactly one kind, in one mode, for the keys you pass.

| Call | Removes | Keeps |
|---|---|---|
| `UnsubscribeQuotes(ctx, keys)` | full quotes | lite quotes, depth |
| `UnsubscribeQuotes(ctx, keys, FeedModeFull)` | full quotes | lite quotes, depth |
| `UnsubscribeQuotes(ctx, keys, FeedModeLite)` | lite quotes | full quotes, depth |
| `UnsubscribeDepth(ctx, keys)` | five-level depth | quotes in either mode |
| `UnsubscribeIndices(ctx, keys)` | **lite** index updates | full index updates |
| `UnsubscribeIndices(ctx, keys, FeedModeLite)` | lite index updates | full index updates |
| `UnsubscribeIndices(ctx, keys, FeedModeFull)` | full index updates | lite index updates |

Omitting the mode means the default mode, not "every mode". In particular, if
you subscribed to an index with `FeedModeFull`, you must pass `FeedModeFull`
to unsubscribe it.

To stop everything for an instrument you hold in both modes and in depth:

```go
keys := []string{"NSE@2885"}
for _, mode := range []highopenapi.FeedMode{highopenapi.FeedModeFull, highopenapi.FeedModeLite} {
	if err := feed.UnsubscribeQuotes(ctx, keys, mode); err != nil {
		log.Fatal(err)
	}
}
if err := feed.UnsubscribeDepth(ctx, keys); err != nil {
	log.Fatal(err)
}
```

Unsubscribing something you do not hold sends nothing and returns nil.
Updates for an instrument stop being delivered once its last mode of that kind
is removed.

### Channels and modes

The feed multiplexes numbered channels. The SDK chooses the channel from the
method and the mode; no method takes a channel number.

| Channel | Constant | Carries |
|---|---|---|
| 1 | `FeedChannelLite` | Quotes, `FeedModeLite` |
| 2 | `FeedChannelFull` | Quotes, `FeedModeFull` (default) |
| 3 | `FeedChannelDepth` | Five-level depth |
| 4 | `FeedChannelIndex` | Indices, `FeedModeLite` (default) |
| 5 | `FeedChannelIndexFull` | Indices, `FeedModeFull` |

Channels 2 and 5 are switched to full mode after every connect and reconnect.

For quotes, a **full** subscription carries every field. A **lite**
subscription carries the last traded price, previous close, change, change
percentage and price scaling, plus `ScripKey`, `TradingSymbol` and
`ReceivedTime`. Indices and depth carry the same fields in lite and full.

The two modes are independent subscriptions: an instrument can be held in
both. There is no single "change mode" call. To switch, subscribe in the new
mode and then unsubscribe the old one, which avoids a gap in updates:

```go
keys := []string{"NSE@2885"}

// Full to lite.
if err := feed.SubscribeQuotes(ctx, keys, highopenapi.FeedModeLite); err != nil {
	log.Fatal(err)
}
if err := feed.UnsubscribeQuotes(ctx, keys, highopenapi.FeedModeFull); err != nil {
	log.Fatal(err)
}

// Lite back to full.
if err := feed.SubscribeQuotes(ctx, keys, highopenapi.FeedModeFull); err != nil {
	log.Fatal(err)
}
if err := feed.UnsubscribeQuotes(ctx, keys, highopenapi.FeedModeLite); err != nil {
	log.Fatal(err)
}
```

When the last full quote subscription of an instrument is removed, the fields only
full mode keeps up to date are cleared, so later updates show them as zero
values rather than as old data. That also applies if you unsubscribe and then
subscribe in lite mode. A full update that arrives while only the lite
subscription is left is reduced to the lite fields. Clearing sends no event of
its own.

### Index feed

Indices have their own methods, because the feed identifies them by name
rather than by token. You still pass HIGH scrip keys:

```go
indices := []string{"NSE@26000", "BSE@19000"} // Nifty 50, SENSEX

err = feed.SubscribeIndices(ctx, indices, highopenapi.FeedModeFull)

for index := range feed.Indices() {
	fmt.Println(index.ScripKey, index.IndexName, index.IndexValue, index.ChangePercent)
}
```

The default mode is lite. Lite and full carry the same index fields (open,
high and low included); the mode only chooses the channel.

Only the keys in the SDK's index table
([`feed_index_table.go`](feed_index_table.go)) are accepted. A few index keys
have no live feed and are refused with the reason. `SubscribeQuotes` and
`SubscribeDepth` refuse index keys, and `SubscribeIndices` refuses other keys.

### Data models

The feed sends only what changed. The SDK merges each message into the
instrument's state, so every `Quote`, `Depth` and `Index` you receive is a
complete snapshot of everything received so far.

A field the feed has not sent has its zero value: an empty `Decimal` or
string, a zero `time.Time`, a nil pointer, or 0. Prices are `Decimal`, a
string type holding the exact decimal text; call `Float64()` if an
approximation is acceptable. Times are in IST.

#### Quote

| Field | Type | Meaning |
|---|---|---|
| `ScripKey` | `string` | The key you subscribed with |
| `TradingSymbol` | `string` | The feed's symbol |
| `LastTradedPrice` | `Decimal` | Last traded price |
| `LastTradedQuantity` | `int64` | Quantity of the last trade |
| `LastTradedTime` | `time.Time` | Time of the last trade |
| `Volume` | `int64` | Quantity traded today |
| `Turnover` | `Decimal` | Value traded today |
| `AverageTradePrice` | `Decimal` | Volume-weighted average price today |
| `Open`, `High`, `Low` | `Decimal` | Today's open, high and low |
| `PreviousClose` | `Decimal` | Previous session's close |
| `YearHigh`, `YearLow` | `Decimal` | 52-week high and low |
| `Change` | `Decimal` | Change from the previous close |
| `ChangePercent` | `Decimal` | Percentage change from the previous close |
| `TotalBuyQuantity`, `TotalSellQuantity` | `int64` | Pending quantity on each side |
| `OpenInterest` | `int64` | Open interest |
| `PreviousOpenInterest` | `*int64` | Previous session's open interest |
| `OpenInterestChange` | `*int64` | Change in open interest |
| `OpenInterestChangePercent` | `Decimal` | Percentage change in open interest |
| `LowerCircuitLimit`, `UpperCircuitLimit` | `Decimal` | Circuit limits |
| `BestBidPrice`, `BestAskPrice` | `Decimal` | Best bid and ask prices |
| `BestBidQuantity`, `BestAskQuantity` | `*int64` | Best bid and ask quantities |
| `FeedTime` | `time.Time` | Exchange update time |
| `FeederTime`, `DDSTime` | `time.Time` | Timestamps of the feed's two relay stages |
| `ReceivedTime` | `time.Time` | When your process decoded the update |
| `Multiplier`, `Precision` | `int64` | Price scaling; prices are already scaled |
| `Changed` | `[]string` | Names of the fields this update touched |
| `Extra` | `map[string]string` | Fields the SDK does not recognise, by the feed's name |

#### Depth and DepthLevel

| Field | Type | Meaning |
|---|---|---|
| `ScripKey` | `string` | The key you subscribed with |
| `Levels` | `int` | 1 or 5 |
| `Source` | `DepthSource` | `DepthSourceQuote` or `DepthSourceDepth` |
| `Bids`, `Asks` | `[]DepthLevel` | `Levels` entries each, best first |
| `TradingSymbol` | `string` | The feed's symbol |
| `FeederTime`, `DDSTime`, `ReceivedTime` | `time.Time` | As on `Quote` |
| `Multiplier`, `Precision` | `int64` | As on `Quote` |
| `Changed` | `[]string` | What this update touched |
| `Extra` | `map[string]string` | Unrecognised fields |

| `DepthLevel` field | Type | Meaning |
|---|---|---|
| `Price` | `Decimal` | Price at this level |
| `Quantity` | `int64` | Quantity at this level |
| `Orders` | `int64` | Number of orders (five-level book only) |

`Depths()` carries two kinds of book. A full quote subscription produces a
one-level book (`Levels` 1, `DepthSourceQuote`) that has only `ScripKey`,
`Levels`, `Source`, `Bids`, `Asks` and `Changed`. `SubscribeDepth` produces
the five-level book (`Levels` 5, `DepthSourceDepth`). Check `Source` if you use
both.

#### Index (IndexTick)

`IndexTick` is another name for `Index`.

| Field | Type | Meaning |
|---|---|---|
| `ScripKey` | `string` | The key you subscribed with |
| `IndexName` | `string` | The feed's name, for example `Nifty 50` |
| `TradingSymbol` | `string` | The feed's symbol |
| `IndexValue` | `Decimal` | Current value |
| `PreviousClose` | `Decimal` | Previous session's close |
| `Open`, `High`, `Low` | `Decimal` | Today's open, high and low |
| `YearHigh`, `YearLow` | `Decimal` | 52-week high and low, if the server sends them |
| `Change`, `ChangePercent` | `Decimal` | Change from the previous close |
| `FeedTime`, `FeederTime`, `DDSTime`, `ReceivedTime` | `time.Time` | As on `Quote` |
| `Multiplier`, `Precision` | `int64` | As on `Quote` |
| `Changed` | `[]string` | Names of the fields this update touched |
| `Extra` | `map[string]string` | Unrecognised fields |

#### FeedTick

`Ticks()` delivers every update on a single channel.

| Field | Type | Meaning |
|---|---|---|
| `Kind` | `FeedTickKind` | `FeedTickQuote`, `FeedTickDepth` or `FeedTickIndex` |
| `ScripKey` | `string` | The key you subscribed with |
| `Data` | `FeedData` | A `Quote`, `Depth` or `Index` value, matching `Kind` |
| `ChangedFields` | `[]string` | Same as the model's `Changed` |

```go
ticks := feed.Ticks() // call this before subscribing
if err := feed.SubscribeQuotes(ctx, []string{"NSE@2885"}); err != nil {
	log.Fatal(err)
}
for tick := range ticks {
	switch data := tick.Data.(type) {
	case highopenapi.Quote:
		fmt.Println("quote", tick.ScripKey, data.LastTradedPrice)
	case highopenapi.Depth:
		fmt.Println("depth", tick.ScripKey, data.Bids[0].Price, data.Asks[0].Price)
	case highopenapi.Index:
		fmt.Println("index", tick.ScripKey, data.IndexValue)
	}
}
```

### Events, errors and reconnection

| Channel | Delivers |
|---|---|
| `Quotes()` | `Quote` |
| `Depths()` | `Depth` |
| `Indices()` | `Index` |
| `Ticks()` | `FeedTick`, from the first call of `Ticks()` onwards |
| `Errors()` | `error`, for failures after `Connect` has returned |

Read the channels in their own goroutine, or several in one `select`. The data
channels hold 1024 updates; when one is full, new updates on it are dropped, so
a slow reader never stalls the connection. The next update that gets through
still carries the full merged state. Channels you do not read simply fill up.
All of them are closed when the feed shuts down.

```go
for {
	select {
	case quote, ok := <-feed.Quotes():
		if !ok {
			return
		}
		fmt.Println(quote.ScripKey, quote.LastTradedPrice)
	case err, ok := <-feed.Errors():
		if !ok {
			return
		}
		log.Println("feed:", err)
	}
}
```

**Connect errors.**

```go
if err := feed.Connect(ctx); err != nil {
	var authErr *highopenapi.FeedAuthError
	switch {
	case errors.As(err, &authErr):
		log.Fatal("the server refused the token: ", authErr)
	case errors.Is(err, highopenapi.ErrFeedInUse):
		log.Fatal("another Feed is already connected")
	default:
		log.Fatal(err) // network failure and the like
	}
}
```

A `*FeedAuthError` usually means an invalid or expired token, or no active Data
API subscription. The server's reason does not reach the SDK, so it cannot
tell these apart: `StCode` is 11001 and `Kind` is `FeedAuthErrorUnknown`. A
refused token is never retried. A network failure is returned as a `*APIError` with `Status` 0.

**Method errors.** Subscribe, unsubscribe and snapshot calls return an error
for an invalid key or mode, when the feed is not connected, or when `ctx` is
done. Subscribe and snapshot calls return a `*FeedLimitError` (`Limit`, `Max`,
`Requested`) when they would exceed the connection limit. A nil error means the
request was accepted for sending; the library does not confirm delivery. A
request the server rejects is logged at warn level (logging is off unless you
set `LogLevel`).

**Reconnection.** A lost connection is re-established automatically, starting
after 0.5 seconds and backing off to 30 seconds (the delay starts over once a
connection has lasted 30 seconds). The SDK authenticates again,
restores the channel modes and resends your subscriptions. Subscribe and
unsubscribe calls made meanwhile are recorded and take effect then; snapshot
calls return an error. If the token is refused during a reconnect, the feed
stops, reports the `*FeedAuthError` on `Errors()` and closes its channels;
connect a new `Feed` with a new token and subscribe again.

If nothing has arrived for 30 seconds, the SDK resends the channel-mode
request, and treats the connection as dead if nothing arrives within 10 more
seconds. This check is active only if the server acknowledges that request.

**Closing.** Call `Close`, or cancel the context passed to `Connect`. A closed
`Feed` cannot be reconnected; create a new one.

### Limits and known limitations

- **One live connection per process.** While one `Feed` is connected, `Connect`
  on another returns `ErrFeedInUse`.
- **2000 scrip keys per connection**, or fewer if the server declares a lower
  limit. A key held as a quote, as depth, as an index or in both modes counts
  once. A pending snapshot counts until it is delivered. A call that would
  exceed the limit returns a `*FeedLimitError` and sends nothing. If a
  reconnect declares a lower limit, the keys that sort last are dropped and the
  same error arrives on `Errors()`.
- **100 scrip keys per request.** Larger calls, and the resubscription after a
  reconnect, are split automatically. The batches are not atomic: the library
  reports no outcome, so a batch that is lost or that the server rejects does
  not undo the others. The subscriptions stay recorded and are sent again after
  a reconnect.
- **5 connections per API key**, counted by the server across all your
  processes and hosts. The SDK does not enforce it. The server's way of
  refusing a sixth is not documented: a refused connection request is a
  `*FeedAuthError` and is not retried, and a connection that is merely closed
  is retried with a delay that grows to 30 seconds.
- A snapshot is not repeated after a reconnect.
- A snapshot of an instrument you hold only in lite mode returns the lite
  fields only.
- A subscribe call made during a reconnect returns nil. If the token is then
  refused, it is never sent; the refusal on `Errors()` is the signal.
- A panic in your `LogSink` is swallowed by the feed.
- The network dial cannot be interrupted: cancelling `ctx` makes `Connect`
  return, and a later `Connect` waits for the abandoned dial to end.
- **The race detector reports data races** inside the vendored library: when a
  connection closes, and when you subscribe while ticks are arriving. A
  `go test -race` run that does either fails.

## Regenerating

Types are generated from the canonical spec at the commit pinned in
`spec.lock.json`, using oapi-codegen:

```bash
# From ../spec, at the pinned commit:
git -C ../spec show <commit>:openapi.json > generated/openapi.json
cd generated && go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.0 \
  -config config.yaml openapi.json
```

`generated/` is committed and never hand-edited. To move to a newer
contract, update `spec.lock.json`, regenerate, and commit both. The generated
types are the authority: when a hand-written payload disagrees with them,
the payload is wrong, not the generated type.

## Development

Go is not installed on the reference machine this SDK was built on; every
command below runs in Docker.

```bash
docker run --rm -v "$(pwd):/w" -v go-mod-cache:/go/pkg/mod -w /w golang:1.23 \
  bash -c "go build ./... && go vet ./... && go test ./..."
```

Tests run against a real local server (`net/http/httptest`), never a
fabricated transport, so a change in how the SDK builds requests is caught
rather than asserted around.

## Licence

MIT. See [LICENSE](./LICENSE).
