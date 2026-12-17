// Package hsgolib is a Go port of the HyperSync market-data (HSM) and interactive
// (HSI) WebSocket SDKs, mirroring the TypeScript (hypersyncjslib) and Dart
// (hsdartlib) implementations. Each file maps 1:1 to a JS source file (hs*.go ←
// hs*.ts). On any behavioural conflict between the JS and Dart references, the JS
// behaviour is preferred; Dart's stricter bounds checks are adopted where they
// are a safe superset.
//
// # Public API (JS-style: JSON strings in/out)
//
//	ws := hsgolib.GetInstance()
//	ws.OnMessage = func(jsonStr string) { /* parsed market data */ }
//	// Connect AND authenticate in one call (ConnectWithJwt for JWT auth):
//	ws.ConnectWithXAccessToken("ws-host:port", "<x-access-token>", "N", "app")
//	ws.Send(`{"type":"mws","scrips":"nse_cm|11536&nse_cm|22","channelnum":1}`)
//
// The interactive feed mirrors this via GetHSIInstance().
//
// # Protocol versions
//
// The server handshake (CONNECTION_GBL) selects the parser: v1.0 (fixed
// positional, big-endian, absolute values), v1.5 (dynamic field map, big-endian),
// or v2.0 (bit-packed, little-endian, delta-vs-base). Snapshots seed each topic's
// state; deltas mutate the dirty slots; only changed fields are emitted.
//
// # v2.0 decoders
//
// Two equivalent decode paths are shipped, selected by parsingMode (default 0):
// mode 0 is the hardcoded decoder (hsupdatesparser20.go, ← hsUpdatesParser_20.ts)
// with the serverFieldCount 4003 guard, mode 1 is the rule-driven dynamic decoder
// (hsparser20.go, ← getUpdates_dynamic). They are fuzz-parity-tested to produce
// identical output.
//
// # Disconnect codes (preserved from the JS SDK)
//
//	4000 invalid topicId · 4001 delta-before-snapshot · 4002 mapping load failure
//	4003 batch/fId-range corruption · 4099 uncaught read-loop error
//
// # Deliberate divergences from JS (documented for parity testers)
//
//   - int64: the byte buffer reads 5..8-byte values losslessly (no JS
//     MAX_SAFE_INTEGER throw, no JS 32-bit `|` truncation in the >4-byte readers).
//     Field values are then stored as float64 to match JS `number` semantics
//     exactly — including the fractional NET_CHANGE/OI_CHANGE_PCT intermediates.
//   - Bounds: Go adopts Dart's Remaining() pre-read checks where applicable while
//     keeping JS disconnect-on-corruption semantics.
//   - JSON key order: Go's encoding/json marshals map keys alphabetically vs JS
//     insertion order — semantically identical.
//   - The anomaly detector (checkAndLogAnomaly) is dormant in JS (call site
//     commented out) and is therefore not ported.
package hsgolib
