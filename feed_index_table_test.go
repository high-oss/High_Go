// Copyright (c) 2026 Truestock
// SPDX-License-Identifier: MIT

package highopenapi

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// sourceIndexFile mirrors the "indices" array of index-feed-map.json.
type sourceIndexFile struct {
	Indices []struct {
		ScripKey    string `json:"scripKey"`
		FeedSegment string `json:"feedSegment"`
		FeedSymbol  string `json:"feedSymbol"`
		Name        string `json:"name"`
	} `json:"indices"`
}

// deliberatelyAbsentIndexKeys are the four index rows with no feed
// counterpart at all (datafeed plan, Phase 1 table) -- present in neither of
// index-feed-map.json's arrays, so they cannot be rebuilt from it; this test
// only checks that feed_index_table.go's indexFeedAbsent still carries all
// four.
var deliberatelyAbsentIndexKeys = []string{"NSE@26016", "BSE@19058", "BSE@19081", "BSE@19018"}

// TestIndexTableMatchesSource rebuilds indexFeedMap from the committed copy of index-feed-map.json -- independently of
// feed_index_table.go, which was generated from the same source once and
// committed (datafeed plan, Phase 1: "each SDK ships a test that rebuilds
// the join from the committed source and asserts the generated table still
// matches"). A new, changed, or newly-ambiguous index upstream then shows up
// here as a failing test rather than a silent gap between the source and
// the shipped table.
func TestIndexTableMatchesSource(t *testing.T) {
	data, err := os.ReadFile("feed_index_table_source.json")
	if err != nil {
		t.Fatal(err)
	}
	var src sourceIndexFile
	if err := json.Unmarshal(data, &src); err != nil {
		t.Fatal(err)
	}
	if len(src.Indices) != 88 {
		t.Fatalf("source has %d indices, want 88", len(src.Indices))
	}
	wantMap := map[string]indexFeedEntry{}
	for _, r := range src.Indices {
		wantMap[r.ScripKey] = indexFeedEntry{feedSegment: r.FeedSegment, feedSymbol: r.FeedSymbol, name: r.Name}
	}
	if !reflect.DeepEqual(indexFeedMap, wantMap) {
		t.Errorf("indexFeedMap does not match a fresh rebuild from feed_index_table_source.json's \"indices\" array — "+
			"regenerate feed_index_table.go from index-feed-map.json (got %d entries, want %d)",
			len(indexFeedMap), len(wantMap))
	}

	for key := range indexFeedMap {
		if _, ok := indexFeedAbsent[key]; ok {
			t.Errorf("%q is in both indexFeedMap and indexFeedAbsent", key)
		}
	}

	for _, key := range deliberatelyAbsentIndexKeys {
		if _, ok := indexFeedAbsent[key]; !ok {
			t.Errorf("indexFeedAbsent is missing the deliberately-absent key %q", key)
		}
		if _, ok := wantMap[key]; ok {
			t.Errorf("%q was expected to be absent from the source's \"indices\" array but is present", key)
		}
	}
	if len(indexFeedAbsent) != len(deliberatelyAbsentIndexKeys) {
		t.Errorf("indexFeedAbsent has %d entries, want exactly the %d deliberately-absent ones", len(indexFeedAbsent), len(deliberatelyAbsentIndexKeys))
	}
}
