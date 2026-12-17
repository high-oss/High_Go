// Copyright (c) 2026 Truestock
// SPDX-License-Identifier: MIT

package highopenapi

import (
	"context"
	"encoding/json"

	"github.com/high-oss/High_Go/generated"
)

// TechnicalsRequest asks for indicator values for up to 5 NSE/BSE equity or
// index instruments at one timeframe, with 1 to 30 indicators.
type TechnicalsRequest = generated.TechnicalsJSONRequestBody

// TechnicalsScrip names one instrument in a TechnicalsRequest, by
// TradingSymbol, or by ExchangeSegment and ScripCode. The generated type is
// an anonymous struct; this alias repeats it so that a slice literal is
// writable, and a spec change to it breaks the build.
type TechnicalsScrip = struct {
	ExchangeSegment *generated.TechnicalsJSONBodyScripsExchangeSegment `json:"exchangeSegment,omitempty"`
	ScripCode       *string                                            `json:"scripCode,omitempty"`
	TradingSymbol   *string                                            `json:"tradingSymbol,omitempty"`
}

// Technicals returns technical indicator values, computed from closed candles
// only. Results come back in request order, with repeated scrips collapsed. It
// needs a Data API subscription.
//
// A scrip that cannot be processed does not fail the call: its result carries
// TradingSymbol and Error, so check Error before reading Data. An indicator
// without enough history is missing from Data. Read the values with
// IndicatorNumber and IndicatorFields.
func (r *ScripsResource) Technicals(ctx context.Context, body TechnicalsRequest) (generated.Technicals, error) {
	return doRequest[generated.Technicals](ctx, r.config, requestOptions{
		method: "POST", path: "/scrips/technicals", auth: authBearer, body: body,
	})
}

// IndicatorNumber returns the value of a single-number indicator, such as an
// SMA, EMA or RSI. ok is false when v holds no number: a missing indicator, or
// one with several named values (see IndicatorFields).
//
//	rsi, ok := highopenapi.IndicatorNumber((*result.Data)["RSI_14"])
func IndicatorNumber(v generated.IndicatorValue) (value float32, ok bool) {
	// Decoding JSON null into a number succeeds and leaves it at zero, so the
	// pointer is what tells null apart from a real 0.
	raw, err := v.MarshalJSON()
	if err != nil {
		return 0, false
	}
	var number *float32
	if json.Unmarshal(raw, &number) != nil || number == nil {
		return 0, false
	}
	return *number, true
}

// IndicatorFields returns the named values of an indicator that has several:
// STOCH (k, d), MACD (macd, signal, hist), DMI_14 (adx, plusDi, minusDi) and
// the pivots (pivot, r1 to r3, s1 to s3; PIVOT_CAMARILLA also r4 and s4). ok
// is false when v holds no such set.
//
//	macd, ok := highopenapi.IndicatorFields((*result.Data)["MACD"])
func IndicatorFields(v generated.IndicatorValue) (fields map[string]float32, ok bool) {
	named, err := v.AsIndicatorValue1()
	if err != nil || named == nil {
		return nil, false
	}
	return named, true
}
