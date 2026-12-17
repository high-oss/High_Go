// Copyright (c) 2026 Truestock
// SPDX-License-Identifier: MIT

package highopenapi

import (
	"fmt"
	"strings"
)

// The argument models of the Feed's methods.

// FeedExchange is an exchange segment the datafeed covers: the part of a HIGH
// scrip key before the "@". MCX spot (MCX@) has no live feed and is therefore
// not one of them.
type FeedExchange string

const (
	FeedExchangeNSE   FeedExchange = "NSE"
	FeedExchangeNSEFO FeedExchange = "NSEFO"
	FeedExchangeBSE   FeedExchange = "BSE"
	FeedExchangeBSEFO FeedExchange = "BSEFO"
	FeedExchangeMCXFO FeedExchange = "MCXFO"
)

func (e FeedExchange) valid() bool {
	_, ok := feedSegmentByPrefix[string(e)+"@"]
	return ok
}

// ScripKey is a HIGH scrip key, "<Exchange>@<Token>", for example NSE@2885.
type ScripKey struct {
	Exchange FeedExchange
	// Token is the instrument's numeric token, digits only.
	Token string
}

// ParseScripKey parses "<Exchange>@<Token>". Anything else is an error: an
// exchange that is not a FeedExchange, a missing or non-numeric token, or
// surrounding text of any kind.
func ParseScripKey(s string) (ScripKey, error) {
	exchange, token, found := strings.Cut(s, "@")
	if found && exchange == "MCX" {
		return ScripKey{}, fmt.Errorf(
			"datafeed: %q is an MCX spot scrip; the feed has no known code for MCX spot (supported prefixes: %s)", s, supportedPrefixes)
	}
	if !found || !FeedExchange(exchange).valid() || !allDigits(token) {
		return ScripKey{}, fmt.Errorf(
			"datafeed: %q is not a HIGH scrip key (<Exchange>@<Token>; supported prefixes: %s)", s, supportedPrefixes)
	}
	return ScripKey{Exchange: FeedExchange(exchange), Token: token}, nil
}

// String formats the key as "<Exchange>@<Token>".
func (k ScripKey) String() string { return string(k.Exchange) + "@" + k.Token }

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// FeedMode selects how much of an instrument's data a quote or index
// subscription asks for.
type FeedMode string

const (
	// FeedModeLite, for a quote, carries only the last traded price, the
	// previous close, the change, the change percentage and the scaling
	// fields. Every other field stays at its zero value unless a full
	// subscription of the same instrument is held. An index carries the same
	// fields in both modes.
	FeedModeLite FeedMode = "lite"
	// FeedModeFull carries every field.
	FeedModeFull FeedMode = "full"
)

// FeedRequest is the argument of the Subscribe..Request, Unsubscribe..Request
// and Snapshot..Request methods.
type FeedRequest struct {
	ScripKeys []ScripKey
	// Mode applies to quotes and indices. Empty means the default: full for
	// quotes, lite for indices. The depth methods ignore it -- depth always
	// uses FeedChannelDepth.
	Mode FeedMode
}

// FeedChannel is one of the numbered channels the datafeed multiplexes. The
// Feed picks the channel from the method and the FeedMode; no method takes a
// channel, and the constants exist to document what goes where.
type FeedChannel int

const (
	// FeedChannelLite carries quotes subscribed with FeedModeLite.
	FeedChannelLite FeedChannel = 1
	// FeedChannelFull carries quotes subscribed with FeedModeFull.
	FeedChannelFull FeedChannel = 2
	// FeedChannelDepth carries the five-level order book.
	FeedChannelDepth FeedChannel = 3
	// FeedChannelIndex carries indices subscribed with FeedModeLite.
	FeedChannelIndex FeedChannel = 4
	// FeedChannelIndexFull carries indices subscribed with FeedModeFull.
	FeedChannelIndexFull FeedChannel = 5
)

// fullModeChannels are switched to full mode after every connect and
// reconnect; the server's default for a channel is lite.
var fullModeChannels = []FeedChannel{FeedChannelFull, FeedChannelIndexFull}

// channelFor is the channel a kind of data uses in a mode. mode is empty when
// the caller gave none.
func channelFor(kind feedKind, mode FeedMode) (FeedChannel, error) {
	if kind == feedKindDepth {
		return FeedChannelDepth, nil
	}
	if mode == "" {
		if kind == feedKindIndex {
			mode = FeedModeLite
		} else {
			mode = FeedModeFull
		}
	}
	switch {
	case mode == FeedModeLite && kind == feedKindIndex:
		return FeedChannelIndex, nil
	case mode == FeedModeFull && kind == feedKindIndex:
		return FeedChannelIndexFull, nil
	case mode == FeedModeLite:
		return FeedChannelLite, nil
	case mode == FeedModeFull:
		return FeedChannelFull, nil
	}
	return 0, fmt.Errorf("datafeed: unknown feed mode %q (lite or full)", mode)
}

// optionalMode reads the variadic mode argument of the string-key methods.
func optionalMode(modes []FeedMode) (FeedMode, error) {
	switch len(modes) {
	case 0:
		return "", nil
	case 1:
		return modes[0], nil
	default:
		return "", fmt.Errorf("datafeed: pass at most one feed mode, got %d", len(modes))
	}
}

func scripKeyStrings(keys []ScripKey) ([]string, error) {
	out := make([]string, len(keys))
	for i, k := range keys {
		parsed, err := ParseScripKey(k.String())
		if err != nil {
			return nil, err
		}
		out[i] = parsed.String()
	}
	return out, nil
}
