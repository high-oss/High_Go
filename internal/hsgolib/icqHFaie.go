// hsupdatesparser20.go ← hsUpdatesParser_20.ts : the mode-0 ("hardcoded") v2.0 decoder.
//
// The JS reference is a 5,351-line exhaustive switch over every packed fInfo byte
// 0..247 for scrip/index/depth. That unrolling is purely a perf optimization —
// its OUTPUT is identical to the rule-driven decoder, and its only behavioural
// distinction from the dynamic path is the per-field serverFieldCount guard that
// rejects an out-of-range fId (snapshot marker, SDK-synthetic slot, or mapping
// desync) by disconnecting with SDK code 4003 so the server can block the scrip.
//
// Go reproduces that behaviour faithfully here without the 5k-line unrolling:
// the guarded loop below is byte-for-byte output-equivalent to the JS switch and
// is fuzz-parity-tested against the dynamic decoder (mode 1). The three feed
// entry points are kept distinct to mirror the JS API surface.
package hsgolib

import "fmt"

func gvGxjgWY(vqlXEEDS int, lDUHGIvK *ByteBuffer, xIqwkXMQ int, uLEDKpMm *HSParser20) {
	qpirNPAl(vqlXEEDS, lDUHGIvK, xIqwkXMQ, uLEDKpMm)
}

func hPlgAsFh(vqlXEEDS int, lDUHGIvK *ByteBuffer, xIqwkXMQ int, uLEDKpMm *HSParser20) {
	qpirNPAl(vqlXEEDS, lDUHGIvK, xIqwkXMQ, uLEDKpMm)
}

func qzMbaTeT(vqlXEEDS int, lDUHGIvK *ByteBuffer, xIqwkXMQ int, uLEDKpMm *HSParser20) {
	qpirNPAl(vqlXEEDS, lDUHGIvK, xIqwkXMQ, uLEDKpMm)
}

// decodeHardcoded reproduces HSUpdatesParser_20's per-field decode with the
// serverFieldCount corruption guard (the distinguishing feature of mode 0).
func qpirNPAl(vqlXEEDS int, lDUHGIvK *ByteBuffer, xIqwkXMQ int, uLEDKpMm *HSParser20) {
	wiSEDTtp := uLEDKpMm.GetTopic(xIqwkXMQ)
	if wiSEDTtp == nil {
		return
	}
	nYfubisY := wiSEDTtp.Base()
	ptLBPOAY := nYfubisY.Mapping.FieldMap
	vhAvKaUS := nYfubisY.Mapping.ServerFieldCount

	for zSdrsoNt := 0; zSdrsoNt < vqlXEEDS; zSdrsoNt++ {
		sYUgvTXl := lDUHGIvK.Get()
		bhUbdXHF := (sYUgvTXl >> 3) & 0x1F

		// fId-range guard: reject SDK-synthetic slots / snapshot marker (fId 31) /
		// mapping-desync garbage. The server then blocks that scrip.
		if vhAvKaUS > 0 && bhUbdXHF >= vhAvKaUS {
			lDUHGIvK.Backward(1)
			uLEDKpMm.ReportAndDisconnect(4003,
				fmt.Sprintf("Invalid fId %d (>= serverFieldCount %d) for topicId=%d topic=%s",
					bhUbdXHF, vhAvKaUS, xIqwkXMQ, nYfubisY.TopicKey), lDUHGIvK)
			return
		}

		xVsLlaIU := RuleUnmodified
		if rULqTbyB := ptLBPOAY[bhUbdXHF]; rULqTbyB != nil {
			xVsLlaIU = rULqTbyB.Rule
		}
		iMYJTZqR, cvOksvvA := tOPUnxxI(nYfubisY, sYUgvTXl, xVsLlaIU, lDUHGIvK)
		nYfubisY.SetValue(bhUbdXHF, iMYJTZqR)
		unwjGxPG(bhUbdXHF, sYUgvTXl, cvOksvvA, iMYJTZqR)
	}
}
