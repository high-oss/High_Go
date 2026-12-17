// Copyright (c) 2026 Truestock
// SPDX-License-Identifier: MIT

package highopenapi_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"

	highopenapi "github.com/high-oss/High_Go"
	"github.com/high-oss/High_Go/generated"
)

// Example is the quickstart from the README, made runnable and verified by
// `go test` (Go's convention for a documented, checked example) against a
// local server standing in for the real HIGH Open API host. Point BaseURL at
// nothing and set Environment instead to talk to the real API.
func Example() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"r1","data":{"availableBalance":125000.5,"ledgerBalance":150000,"todaysBalance":155000.5,"marginUtilized":30000,"marginAgainstAssets":50000,"todaysPayIn":10000,"todaysPayout":5000,"mtfFunds":{"mtfCash":0,"mtfFunded":0,"totalMTFFunding":0},"charges":{"delayedPaymentCharges":0,"dpCharges":0,"totalCharges":0},"unsettledFutureAmount":0}}`)
	}))
	defer server.Close()

	high, err := highopenapi.New(highopenapi.Options{
		BaseURL:     server.URL, // in a real program: Environment: highopenapi.EnvironmentSandbox
		APIKey:      "your-api-key",
		AccessToken: "your-access-token",
	})
	if err != nil {
		panic(err)
	}

	funds, err := high.Portfolio.Funds(context.Background())
	if err != nil {
		panic(err)
	}
	fmt.Println(funds.AvailableBalance)
	// Output: 125000.5
}

// Example_errors shows the one error type every failing call returns, and
// how to recover its fields with errors.As.
func Example_errors() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"requestId":"r2","code":"ORDER_REJECTED","message":"Insufficient funds"}`)
	}))
	defer server.Close()

	high, err := highopenapi.New(highopenapi.Options{BaseURL: server.URL, AccessToken: "your-access-token"})
	if err != nil {
		panic(err)
	}

	_, err = high.Orders.Place(context.Background(), highopenapi.PlaceOrderRequest{})

	var apiErr *highopenapi.APIError
	if errors.As(err, &apiErr) {
		fmt.Println(apiErr.Status, apiErr.Code)
	}
	// Output: 400 ORDER_REJECTED
}

// Example_instruments streams the equity instrument list and prints the
// first row. It needs no credentials — Instruments is the one resource that
// does not. Two local servers stand in for the real HIGH API and the file's
// real host; a real program only ever talks to the former.
func Example_instruments() {
	const csv = "exchange,segment,instrument,high_trading_symbol,scrip_key,isin,scrip_code,symbol,name,group_series,has_fno,underlying_symbol,expiry,option_type,strike_price,price_tick,lot_size\n" +
		"NSE,ES,EQUITY,RELIANCE-EQ,NSE@2885,INE002A01018,2885,RELIANCE,Reliance Industries,EQ,1,RELIANCE,,,,5,1\n"

	files := highopenapi.StartTLSTestServer(func(w http.ResponseWriter, r *http.Request, _ int) {
		w.Header().Set("Content-Type", "text/csv")
		fmt.Fprint(w, csv)
	})
	defer files.Close()

	api := highopenapi.StartTestServer(func(w http.ResponseWriter, r *http.Request, _ int) {
		highopenapi.WriteJSON(w, 200, highopenapi.Envelope("r", map[string]any{
			"generatedAt": "2026-09-29T02:53:10.000Z",
			"columns": []string{
				"exchange", "segment", "instrument", "high_trading_symbol", "scrip_key", "isin",
				"scrip_code", "symbol", "name", "group_series", "has_fno", "underlying_symbol",
				"expiry", "option_type", "strike_price", "price_tick", "lot_size",
			},
			"files": []map[string]any{
				{"instrument": "equity", "url": files.URL + "/equity.csv", "bytes": len(csv), "rows": 1,
					"checksum": "d41d8cd98f00b204e9800998ecf8427e", "updatedAt": "2026-09-29T02:53:09.000Z"},
			},
		}))
	})
	defer api.Close()

	filesHost, err := url.Parse(files.URL)
	if err != nil {
		panic(err)
	}

	high, err := highopenapi.New(highopenapi.Options{
		BaseURL:                 api.URL,
		HTTPClient:              files.Client(), // trusts the local files server's certificate
		InstrumentsAllowedHosts: []string{filesHost.Hostname()},
	})
	if err != nil {
		panic(err)
	}

	for instrument, err := range high.Instruments.Stream(context.Background(), highopenapi.InstrumentEquity) {
		if err != nil {
			panic(err)
		}
		fmt.Println(instrument.TradingSymbol, instrument.ScripCode)
		break
	}
	// Output: RELIANCE-EQ 2885
}

// Example_feed subscribes to live quotes for one scrip and prints the first
// tick. A local server speaking the datafeed's binary protocol stands in for
// the real host -- open-feed.high.live is production-only and is never dialled
// by this suite (there is no sandbox feed; see Feed's own doc comment and
// NewFeed). A real program passes Environment:
// highopenapi.EnvironmentProduction (or leaves Environment unset) instead of
// WSBaseURL.
func Example_feed() {
	srv := highopenapi.StartFakeDatafeed(func(c *highopenapi.FakeFeedConn) {
		// Acknowledge the authentication with the limits Feed must honour,
		// read the channel modes and the subscription, then send one tick.
		if _, err := c.Auth(); err != nil {
			return
		}
		if err := c.Accept(1000, 200); err != nil {
			return
		}
		for i := 0; i < 2; i++ {
			if _, err := c.Next(); err != nil {
				return
			}
		}
		_ = c.Snapshot("sf|nse_cm|2885", "RELIANCE-EQ", highopenapi.FakeValues{"ltp": 190565, "op": 190000})
		c.Drain()
	})
	defer srv.Close()

	feed, err := highopenapi.NewFeed(highopenapi.Options{
		WSBaseURL:   srv.WSURL(), // in a real program: Environment: highopenapi.EnvironmentProduction
		AccessToken: "your-access-token",
	})
	if err != nil {
		panic(err)
	}
	defer feed.Close()

	ctx := context.Background()
	if err := feed.Connect(ctx); err != nil {
		panic(err)
	}
	if err := feed.SubscribeQuotes(ctx, []string{"NSE@2885"}); err != nil {
		panic(err)
	}

	quote := <-feed.Quotes()
	fmt.Println(quote.ScripKey, quote.LastTradedPrice)
	// Output: NSE@2885 1905.65
}

// ExampleScripsResource_Intraday fetches the most recent trading session's
// 5-minute candles for one instrument, named by trading symbol. The result is
// columnar: index i across Timestamp, Close and the other arrays is one candle.
func ExampleScripsResource_Intraday() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"r3","data":{"close":[2401.5,2403.25],"high":[2402,2404],"interval":"5m","low":[2399,2401],"open":[2400,2401.5],"timestamp":[1789929000,1789929300],"tradingSymbol":"RELIANCE-EQ","volume":[10250,8120]}}`)
	}))
	defer server.Close()

	high, err := highopenapi.New(highopenapi.Options{
		BaseURL:     server.URL, // in a real program: Environment: highopenapi.EnvironmentProduction
		APIKey:      "your-api-key",
		AccessToken: "your-access-token",
	})
	if err != nil {
		panic(err)
	}

	candles, err := high.Scrips.Intraday(context.Background(), highopenapi.IntradayRequest{
		TradingSymbol: highopenapi.Ptr("RELIANCE-EQ"),
		Interval:      "5m",
	})
	if err != nil {
		panic(err)
	}
	last := len(candles.Close) - 1
	fmt.Println(candles.TradingSymbol, candles.Timestamp[last], candles.Close[last])
	// Output: RELIANCE-EQ 1789929300 2403.25
}

// ExampleScripsResource_Intraday_scripCode is the same call, naming the
// instrument by ExchangeSegment and ScripCode instead of TradingSymbol. Use
// this form when you already hold the broker's scrip code.
func ExampleScripsResource_Intraday_scripCode() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"r4","data":{"close":[2401.5,2403.25],"high":[2402,2404],"interval":"5m","low":[2399,2401],"open":[2400,2401.5],"timestamp":[1789929000,1789929300],"tradingSymbol":"RELIANCE-EQ","volume":[10250,8120]}}`)
	}))
	defer server.Close()

	high, err := highopenapi.New(highopenapi.Options{
		BaseURL:     server.URL,
		APIKey:      "your-api-key",
		AccessToken: "your-access-token",
	})
	if err != nil {
		panic(err)
	}

	candles, err := high.Scrips.Intraday(context.Background(), highopenapi.IntradayRequest{
		ExchangeSegment: highopenapi.Ptr(generated.IntradayJSONBodyExchangeSegmentNSE),
		ScripCode:       highopenapi.Ptr("2885"),
		Interval:        "5m",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(candles.TradingSymbol, len(candles.Close))
	// Output: RELIANCE-EQ 2
}

// ExamplePortfolioResource_SetStoploss places a stop-loss exit order for an
// open intraday position and prints the result. The quantity comes from the
// live position, so the caller sends only the trigger price.
//
// Against the real API this places a live order, and the call must come from
// a static IP registered with HIGH. Confirm the symbol, trigger and flavor
// with the user before running it against production. The SDK never retries
// this call, so after a timeout check the position's orders before resending.
func ExamplePortfolioResource_SetStoploss() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"r5","data":{"tradingSymbol":"RELIANCE-EQ","exchangeSegment":"NSE","scripCode":"2885","leg":"STOPLOSS","action":"PLACED","flavor":"REGULAR","orderId":"250512000012345","quantity":50,"price":2400,"limitPrice":2399.95,"isSubmitted":true}}`)
	}))
	defer server.Close()

	high, err := highopenapi.New(highopenapi.Options{
		BaseURL:     server.URL, // in a real program: Environment: highopenapi.EnvironmentProduction
		APIKey:      "your-api-key",
		AccessToken: "your-access-token",
	})
	if err != nil {
		panic(err)
	}

	result, err := high.Portfolio.SetStoploss(context.Background(), highopenapi.SetStoplossRequest{
		TradingSymbol: highopenapi.Ptr("RELIANCE-EQ"),
		ProductType:   generated.SetPositionStoplossJSONBodyProductTypeINTRADAY,
		Flavor:        generated.SetPositionStoplossJSONBodyFlavorREGULAR,
		TriggerPrice:  2400,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Action, result.OrderId)
	if result.LimitPrice != nil {
		fmt.Println(*result.LimitPrice)
	}
	// Output:
	// PLACED 250512000012345
	// 2399.95
}

// ExamplePortfolioResource_SetTarget places a target (limit) exit order for
// an open intraday position and prints the result. As with SetStoploss, the
// quantity comes from the live position.
//
// Against the real API this places a live order, and the call must come from
// a static IP registered with HIGH. Confirm the symbol, target and flavor
// with the user before running it against production. The SDK never retries
// this call, so after a timeout check the position's orders before resending.
func ExamplePortfolioResource_SetTarget() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"r6","data":{"tradingSymbol":"RELIANCE-EQ","exchangeSegment":"NSE","scripCode":"2885","leg":"TARGET","action":"PLACED","flavor":"REGULAR","orderId":"250512000012346","quantity":50,"price":2450,"limitPrice":2450,"isSubmitted":true}}`)
	}))
	defer server.Close()

	high, err := highopenapi.New(highopenapi.Options{
		BaseURL:     server.URL, // in a real program: Environment: highopenapi.EnvironmentProduction
		APIKey:      "your-api-key",
		AccessToken: "your-access-token",
	})
	if err != nil {
		panic(err)
	}

	result, err := high.Portfolio.SetTarget(context.Background(), highopenapi.SetTargetRequest{
		TradingSymbol: highopenapi.Ptr("RELIANCE-EQ"),
		ProductType:   generated.SetPositionTargetJSONBodyProductTypeINTRADAY,
		Flavor:        generated.SetPositionTargetJSONBodyFlavorREGULAR,
		TargetPrice:   2450,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Action, result.OrderId)
	if result.LimitPrice != nil {
		fmt.Println(*result.LimitPrice)
	}
	// Output:
	// PLACED 250512000012346
	// 2450
}

// ExampleScripsResource_Technicals reads daily indicators for two
// instruments. A scrip that fails carries Error while the call succeeds, and
// an indicator is either one number or a set of named values.
func ExampleScripsResource_Technicals() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"requestId":"r7","data":{"timeframe":"D","results":[{"tradingSymbol":"RELIANCE-EQ","exchange":"NSE","segment":"ES","asOf":1790274600,"candles":150,"close":1412.3,"data":{"RSI_14":58.2143,"MACD":{"macd":6.4125,"signal":4.9875,"hist":1.425}}},{"tradingSymbol":"NOPE-EQ","error":{"code":"SCRIP_NOT_FOUND","message":"No stock found for NOPE-EQ."}}]}}`)
	}))
	defer server.Close()

	high, err := highopenapi.New(highopenapi.Options{
		BaseURL:     server.URL, // in a real program: Environment: highopenapi.EnvironmentProduction
		APIKey:      "your-api-key",
		AccessToken: "your-access-token",
	})
	if err != nil {
		panic(err)
	}

	technicals, err := high.Scrips.Technicals(context.Background(), highopenapi.TechnicalsRequest{
		Scrips: []highopenapi.TechnicalsScrip{
			{TradingSymbol: highopenapi.Ptr("RELIANCE-EQ")},
			{TradingSymbol: highopenapi.Ptr("NOPE-EQ")},
		},
		Timeframe:  generated.TechnicalsJSONBodyTimeframeD,
		Indicators: []generated.TechnicalsJSONBodyIndicators{generated.RSI14, generated.MACD},
	})
	if err != nil {
		panic(err)
	}

	for _, result := range technicals.Results {
		if result.Error != nil {
			fmt.Println(result.TradingSymbol, result.Error.Code)
			continue
		}
		if result.Data == nil {
			continue
		}
		data := *result.Data
		if rsi, ok := highopenapi.IndicatorNumber(data["RSI_14"]); ok {
			fmt.Println(result.TradingSymbol, "RSI", rsi)
		}
		if macd, ok := highopenapi.IndicatorFields(data["MACD"]); ok {
			fmt.Println(result.TradingSymbol, "MACD histogram", macd["hist"])
		}
	}
	// Output:
	// RELIANCE-EQ RSI 58.2143
	// RELIANCE-EQ MACD histogram 1.425
	// NOPE-EQ SCRIP_NOT_FOUND
}
