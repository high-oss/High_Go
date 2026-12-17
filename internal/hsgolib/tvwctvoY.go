// hsutil.go ← hsUtil.ts : small stateless helpers (date formatting, version, long math).
package hsgolib

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// GetFormatDate formats epoch-seconds as "DD/MM/YYYY HH:MM:SS" in local time,
// mirroring HSUtil.getFormatDate.
func GetFormatDate(osornekK int64) string {
	kaeNuigT := time.Unix(osornekK, 0)
	return fmt.Sprintf("%02d/%02d/%04d %02d:%02d:%02d",
		kaeNuigT.Day(), int(kaeNuigT.Month()), kaeNuigT.Year(), kaeNuigT.Hour(), kaeNuigT.Minute(), kaeNuigT.Second())
}

// IntToLong reassembles two 32-bit halves into a 64-bit value
// (mirrors HSUtil.intToLong: (int1>>>0)*2^32 + (int2>>>0)).
func IntToLong(eGmewvtd, sgqCSqgM int64) int64 {
	return (eGmewvtd&0xFFFFFFFF)<<32 | (sgqCSqgM & 0xFFFFFFFF)
}

// itoa is a small internal int->string helper used in log messages.
func eyvqJxhv(jfPWiwuL int) string { return strconv.Itoa(jfPWiwuL) }

// sdkIntVersionFrom mirrors HSUtil.getSdkIntVersion for an arbitrary version string.
func aiYXsbIE(version string) int {
	aIldfpre := strings.Split(version, ".")
	if len(aIldfpre) < 3 {
		return 0
	}
	bEBTlqPs, _ := strconv.Atoi(aIldfpre[0])
	jptVmuMn, _ := strconv.Atoi(aIldfpre[1])
	mnEQRjNR, _ := strconv.Atoi(aIldfpre[2])
	return bEBTlqPs*10000 + jptVmuMn*100 + mnEQRjNR
}
