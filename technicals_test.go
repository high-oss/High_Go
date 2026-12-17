// Copyright (c) 2026 Truestock
// SPDX-License-Identifier: MIT

package highopenapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	highopenapi "github.com/high-oss/High_Go"
	"github.com/high-oss/High_Go/generated"
)

func TestScripsTechnicalsSendsTheRequestAndDecodesMixedResults(t *testing.T) {
	ts := highopenapi.StartTestServer(func(w http.ResponseWriter, r *http.Request, _ int) {
		highopenapi.WriteJSON(w, 200, highopenapi.Envelope("r", map[string]any{
			"timeframe": "D",
			"results": []any{
				map[string]any{
					"tradingSymbol": "RELIANCE-EQ", "exchange": "NSE", "segment": "ES",
					"asOf": 1790274600, "candles": 150, "close": 1412.3,
					"data": map[string]any{"RSI_14": 58.2143, "MACD": map[string]any{"macd": 6.4125, "signal": 4.9875, "hist": 1.425}},
				},
				map[string]any{
					"tradingSymbol": "NSE@0",
					"error":         map[string]any{"code": "SCRIP_NOT_FOUND", "message": "No stock found."},
				},
			},
		}))
	})
	defer ts.Close()

	technicals, err := clientFor(t, ts, nil).Scrips.Technicals(context.Background(), highopenapi.TechnicalsRequest{
		Scrips: []highopenapi.TechnicalsScrip{
			{TradingSymbol: highopenapi.Ptr("RELIANCE-EQ")},
			{ExchangeSegment: highopenapi.Ptr(generated.TechnicalsJSONBodyScripsExchangeSegmentNSE), ScripCode: highopenapi.Ptr("0")},
		},
		Timeframe:  generated.TechnicalsJSONBodyTimeframeD,
		Indicators: []generated.TechnicalsJSONBodyIndicators{generated.RSI14, generated.MACD, generated.SMA200},
	})
	if err != nil {
		t.Fatal(err)
	}

	req := ts.Req(0)
	if req.Method != "POST" || req.URL != "/v1/scrips/technicals" {
		t.Fatalf("method/URL = %s %s", req.Method, req.URL)
	}
	const wantBody = `{"indicators":["RSI_14","MACD","SMA_200"],"scrips":[{"tradingSymbol":"RELIANCE-EQ"},{"exchangeSegment":"NSE","scripCode":"0"}],"timeframe":"D"}`
	if req.Body != wantBody {
		t.Errorf("body = %s", req.Body)
	}

	if len(technicals.Results) != 2 {
		t.Fatalf("results = %+v", technicals.Results)
	}
	ok, failed := technicals.Results[0], technicals.Results[1]
	if ok.Error != nil || ok.Data == nil || ok.Close == nil || *ok.Close != 1412.3 {
		t.Fatalf("first result = %+v", ok)
	}
	data := *ok.Data
	if rsi, found := highopenapi.IndicatorNumber(data["RSI_14"]); !found || rsi != 58.2143 {
		t.Errorf("RSI_14 = %v, %v", rsi, found)
	}
	if macd, found := highopenapi.IndicatorFields(data["MACD"]); !found || macd["signal"] != 4.9875 {
		t.Errorf("MACD = %v, %v", macd, found)
	}
	// Not enough history: the id is absent.
	if v, found := highopenapi.IndicatorNumber(data["SMA_200"]); found {
		t.Errorf("SMA_200 = %v, want none", v)
	}
	if failed.Error == nil || failed.Error.Code != "SCRIP_NOT_FOUND" || failed.Data != nil {
		t.Errorf("second result = %+v", failed)
	}
}

func TestIndicatorHelpersRejectTheOtherShapeAndNull(t *testing.T) {
	cases := map[string]struct {
		json           string
		number, fields bool
	}{
		"number": {`58.2`, true, false},
		"zero":   {`0`, true, false},
		"object": {`{"k":80,"d":75}`, false, true},
		"null":   {`null`, false, false},
	}
	for name, c := range cases {
		var v generated.IndicatorValue
		if err := json.Unmarshal([]byte(c.json), &v); err != nil {
			t.Fatal(err)
		}
		if _, ok := highopenapi.IndicatorNumber(v); ok != c.number {
			t.Errorf("%s: IndicatorNumber ok = %v", name, ok)
		}
		if _, ok := highopenapi.IndicatorFields(v); ok != c.fields {
			t.Errorf("%s: IndicatorFields ok = %v", name, ok)
		}
	}
}
