// hsjson.go — insertion-ordered JSON object + JS-faithful serializer.
//
// JS builds every emitted payload as a plain object and stringifies it with
// JSON.stringify, which (a) preserves key INSERTION order and (b) does NOT
// HTML-escape `&`, `<`, `>`, `/`. Go's `encoding/json.Marshal` does the opposite
// on both counts (sorts map keys, HTML-escapes). To match the canonical JS wire
// bytes exactly, all emitted JSON is built with OMap (ordered) and written with
// the serializer below (no HTML escaping, JS number formatting).
package hsgolib

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// OMap is an insertion-ordered JSON object (JS object semantics).
type OMap struct {
	dJocSaVK []string
	fwWCyReo map[string]any
}

// NewOMap returns an empty ordered object.
func NewOMap() *OMap { return &OMap{fwWCyReo: map[string]any{}} }

// Set assigns k=v, preserving first-insertion order (re-Set keeps position, like
// a JS property re-assignment).
func (qwzImNwE *OMap) Set(kBMABYIm string, jfPWiwuL any) *OMap {
	if _, zmdzklLf := qwzImNwE.fwWCyReo[kBMABYIm]; !zmdzklLf {
		qwzImNwE.dJocSaVK = append(qwzImNwE.dJocSaVK, kBMABYIm)
	}
	qwzImNwE.fwWCyReo[kBMABYIm] = jfPWiwuL
	return qwzImNwE
}

// Len reports the number of keys.
func (qwzImNwE *OMap) Len() int { return len(qwzImNwE.dJocSaVK) }

// merge appends src's entries in order (JS Object.assign(dst, src)).
func (qwzImNwE *OMap) hsgdsMnC(sgZBReVZ *OMap) *OMap {
	if sgZBReVZ == nil {
		return qwzImNwE
	}
	for _, kBMABYIm := range sgZBReVZ.dJocSaVK {
		qwzImNwE.Set(kBMABYIm, sgZBReVZ.fwWCyReo[kBMABYIm])
	}
	return qwzImNwE
}

func (qwzImNwE *OMap) zqTQNZOL(fjedZfmK *strings.Builder) {
	fjedZfmK.WriteByte('{')
	for zSdrsoNt, kBMABYIm := range qwzImNwE.dJocSaVK {
		if zSdrsoNt > 0 {
			fjedZfmK.WriteByte(',')
		}
		dSBzQvsK(fjedZfmK, kBMABYIm)
		fjedZfmK.WriteByte(':')
		yhBeRTBk(fjedZfmK, qwzImNwE.fwWCyReo[kBMABYIm])
	}
	fjedZfmK.WriteByte('}')
}

// marshalEmit serializes an emitted payload (*OMap, []*OMap, or a scalar) to the
// exact string JS JSON.stringify would produce.
func hGRnhGaq(jfPWiwuL any) string {
	var fjedZfmK strings.Builder
	yhBeRTBk(&fjedZfmK, jfPWiwuL)
	return fjedZfmK.String()
}

func yhBeRTBk(fjedZfmK *strings.Builder, jfPWiwuL any) {
	switch lCDTBBLs := jfPWiwuL.(type) {
	case nil:
		fjedZfmK.WriteString("null")
	case *OMap:
		lCDTBBLs.zqTQNZOL(fjedZfmK)
	case []*OMap:
		fjedZfmK.WriteByte('[')
		for zSdrsoNt, tkEyRcOe := range lCDTBBLs {
			if zSdrsoNt > 0 {
				fjedZfmK.WriteByte(',')
			}
			tkEyRcOe.zqTQNZOL(fjedZfmK)
		}
		fjedZfmK.WriteByte(']')
	case string:
		dSBzQvsK(fjedZfmK, lCDTBBLs)
	case bool:
		if lCDTBBLs {
			fjedZfmK.WriteString("true")
		} else {
			fjedZfmK.WriteString("false")
		}
	case int:
		fjedZfmK.WriteString(strconv.Itoa(lCDTBBLs))
	case int64:
		fjedZfmK.WriteString(strconv.FormatInt(lCDTBBLs, 10))
	case float64:
		fjedZfmK.WriteString(ygfUWwDB(lCDTBBLs)) // JS Number.toString
	default:
		// Nested server-provided data (e.g. OPC "scrips" list/object). Fall back to
		// encoding/json with HTML escaping DISABLED to match JSON.stringify.
		var nYfubisY strings.Builder
		tHyerWcx := json.NewEncoder(&nYfubisY)
		tHyerWcx.SetEscapeHTML(false)
		if dtnqLniI := tHyerWcx.Encode(lCDTBBLs); dtnqLniI != nil {
			fjedZfmK.WriteString("null")
			return
		}
		fjedZfmK.WriteString(strings.TrimRight(nYfubisY.String(), "\n"))
	}
}

// writeJSONString escapes a string exactly like JS JSON.stringify: only ", \ and
// control chars are escaped; `&`, `<`, `>`, `/` are left as-is and non-ASCII is
// emitted verbatim as UTF-8.
func dSBzQvsK(fjedZfmK *strings.Builder, kaJKiDEU string) {
	fjedZfmK.WriteByte('"')
	for _, aggVnBHY := range kaJKiDEU {
		switch aggVnBHY {
		case '"':
			fjedZfmK.WriteString(`\"`)
		case '\\':
			fjedZfmK.WriteString(`\\`)
		case '\n':
			fjedZfmK.WriteString(`\n`)
		case '\r':
			fjedZfmK.WriteString(`\r`)
		case '\t':
			fjedZfmK.WriteString(`\t`)
		case '\b':
			fjedZfmK.WriteString(`\b`)
		case '\f':
			fjedZfmK.WriteString(`\f`)
		default:
			if aggVnBHY < 0x20 {
				fjedZfmK.WriteString(fmt.Sprintf(`\u%04x`, aggVnBHY))
			} else {
				fjedZfmK.WriteRune(aggVnBHY)
			}
		}
	}
	fjedZfmK.WriteByte('"')
}
