# Changelog

All notable changes to this project are documented in this file.

## Unreleased

`generated/` was built from `High/sdk/spec` at commit `d0bd62e`.

### Added

- Live datafeed: `Feed` now runs on the vendored HyperSync library
  (`internal/hsgolib`, third-party, see `THIRD-PARTY-NOTICES.md`).
- `FeedMode` (lite or full) on the quote and index methods, `FeedRequest`,
  `ScripKey`, `ParseScripKey`, `FeedExchange`, `FeedChannel`, and a
  `...Request` form of every subscribe, unsubscribe and snapshot method.
- `Feed.Ticks`, `FeedTick`, `FeedData`, `IndexTick` and `ErrFeedInUse`.
- `Quote`: best bid and ask, previous open interest and its change, feeder,
  DDS and received times, multiplier and precision. `Depth` and `Index`:
  the matching fields, trading symbol, and `Index.YearHigh` / `YearLow`.
- Seven index keys: `NSE@26002`, `26020`, `26034`, `26040`, `26044`,
  `26046` and `26144`.

- `Scrips.Technicals` (`POST /scrips/technicals`), indicator values for up to
  5 NSE/BSE equity or index instruments. Takes `TechnicalsRequest` and returns
  `generated.Technicals`. Needs a Data API subscription.
- `IndicatorNumber` and `IndicatorFields` read a `generated.IndicatorValue`.
- Option-chain Greeks: `IncludeGreeks` and `Rate` on `OptionChainRequest`;
  `Analytics` on each leg, plus `Summary` and `Pricing`.
- `APIError.OrderID`, the order number on `ORDER_REJECTED` when the broker
  registered the order first.
- Response fields: `AccessToken.DataPlan`, `Funds.NormalMarginUtilised`,
  `Funds.MtfMarginUtilised`, `OrderCharges.Funding`, `MarketStatus.Ocassion`
  and `Touchline.Volume`.
- `NSECDS` and `MCX` exchange segments for `Historical` and `Intraday`.
- Error codes `BRACKET_LEG_NOT_FOUND`, `DATA_PLAN_REQUIRED`, `FNO_LOCKED`,
  `INSTRUMENTS_UNAVAILABLE`, `POSITION_NOT_FOUND`,
  `POSITION_RISK_ORDER_AMBIGUOUS`, `POSITION_RISK_ORDER_FAILED`,
  `POSITION_RISK_ORDER_UNSUPPORTED` and `USER_NOT_FOUND`.
- `Profile.Get` (`GET /profile`) returns the account holder's identity, demat and
  bank details as `generated.Profile`. PAN, Aadhaar and bank account numbers are
  masked to their last four characters.

### Changed

- The datafeed host is `wss://open-feed.high.live`; the previous default did
  not exist in DNS.
- One live `Feed` connection per process; a closed `Feed` cannot be
  reconnected.
- The quote and index methods gained an optional trailing `FeedMode`. Calls
  compile unchanged; code assigning them to a function type or interface with
  the old signature does not.
- Index subscriptions use the lite channel by default. Lite and full carry the
  same index fields.
- A refused token is reported without the server's code or message, and is
  never retried.
- A silent (half-open) connection is detected and reconnected.
- When the last full subscription of a quote is removed, the fields only full
  mode carries are cleared, and a lite-only quote subscription never merges
  them.
- A panicking `LogSink` cannot wedge or crash the feed.
- A connection holds 2000 scrip keys (less if the server says so) and a request
  100; larger calls and reconnect replays are split, and a call over the
  connection limit sends nothing. The server allows 5 connections per API key;
  the SDK does not enforce that.
- Connections that are closed soon after opening are retried with a growing
  delay.
- MCX spot keys and malformed tokens are refused.
- **MCX quantities are now in units** (lots × lot size), like every other
  exchange, for orders, the order and trade books, positions and exits. A
  quantity that is not a whole number of lots is rejected with
  `QUANTITY_NOT_IN_LOTS`. This is an API behaviour change: code that sends MCX
  quantities in lots must multiply by the lot size.

## 0.1.0 — 2026-10-24

Types regenerated from `High/sdk/spec` at commit `c1f37de4ec27245288ef9c9f83699c51f29b3b50`.

### Added

- `Scrips.Intraday`, the most recent trading session's candles, columnar and in
  the same shape as `Historical`. Takes `IntradayRequest`: name the instrument
  by `TradingSymbol`, or by `ExchangeSegment` + `ScripCode`.
- `Portfolio.SetStoploss` (`PATCH /portfolio/positions/stoploss`) places or
  amends a stop-loss exit order for an open position. Takes `SetStoplossRequest`
  and returns `generated.PositionRiskOrderResult`.
- `Portfolio.SetTarget` (`PATCH /portfolio/positions/target`) does the same for
  a target (limit) exit, with `SetTargetRequest` taking `TargetPrice`.

### Changed

- `Scrips.Historical` accepts the instrument as `TradingSymbol` or as
  `ExchangeSegment` + `ScripCode`. `TradingSymbol` is no longer required, so it
  is now a `*string` in `HistoricalRequest`: wrap existing values with `Ptr`.
- The generated `HistoricalJSONBodyInterval` constants are renamed with a
  `HistoricalJSONBodyInterval` prefix (for example `N1D` is now
  `HistoricalJSONBodyIntervalN1D`). Code that imports `generated` directly
  must update; the SDK's own API does not expose these constants.

### Removed

- `Logo` is removed from `generated.ScripInfo`. The API no longer returns it.


## 0.0.1 — 2026-09-28

Initial release. Covers 24 of the 27 HIGH Open API operations (`auth`,
`orders`, `portfolio`, `scrips`, `market`) per the SDK shared contract. Types
generated from `High/sdk/spec` at commit `339cdc084dd75a952d9d5cc11636c49dd98d00cf`.

Added `Instruments`, a sixth resource covering the instrument list (the scrip
master) across its five categories — a streaming `Stream` iterator and an
eager `List`, both needing no credentials. Types regenerated from `High/sdk/spec`
at commit `97cc3af3df39c0252b55306d9ce56accdad65c02`.

Added `Feed`, a second, production-only client for the live datafeed socket,
built from the same `Options` and credentials as `Client`. Subscribe by HIGH
scrip key across `SubscribeQuotes`/`SubscribeDepth`/`SubscribeIndices` (and
their `Unsubscribe`/`Snapshot` counterparts); receive merged, typed
`Quote`/`Depth`/`Index` snapshots over `Quotes()`/`Depths()`/`Indices()`.
Reconnects with backoff on a transport failure, re-authenticating and
re-subscribing before resuming delivery; never retries a refused
authentication. Adds this SDK's one other permitted runtime dependency,
[`github.com/coder/websocket`](https://github.com/coder/websocket).
