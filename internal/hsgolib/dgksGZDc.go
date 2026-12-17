// logger.go ← hsLogger.ts + hslog.dart (merged).
//
// Combines the JS HSLogger API (singleton, levels, OnLog hook, SetDebugLevel)
// with the Dart HSLog philosophy: every dispatch is self-guarding (a panicking
// host handler can never crash the SDK), and every catch-site in the SDK routes
// through here so failures are visible without ever propagating to the caller.
package hsgolib

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// LogLevel mirrors hsConstants.ts HSLogLevel — DO NOT change the order.
type LogLevel int

const (
	LogAll LogLevel = iota
	LogTrace
	LogDebug
	LogInfo
	LogWarn
	LogError
	LogFatal
	LogOff
)

func (miHlGXiP LogLevel) gxSJGkQQ() string {
	switch miHlGXiP {
	case LogAll:
		return "ALL"
	case LogTrace:
		return "TRACE"
	case LogDebug:
		return "DEBUG"
	case LogInfo:
		return "INFO"
	case LogWarn:
		return "WARN"
	case LogError:
		return "ERROR"
	case LogFatal:
		return "FATAL"
	default:
		return "OFF"
	}
}

// HSLogger is the singleton logger.
type HSLogger struct {
	gZyteglR    sync.Mutex
	veSyGJOt LogLevel
	// OnLog, when set, receives each formatted line instead of stdout.
	OnLog func(string)
}

var (
	oZeSpkgz = &HSLogger{veSyGJOt: LogOff}
	xyomqPsk     sync.Once
)

// GetLogger returns the singleton logger (mirrors HSLogger.getLogger).
func GetLogger() *HSLogger { return oZeSpkgz }

// SetLevel sets the active level.
func (zYzHZQzU *HSLogger) SetLevel(veSyGJOt LogLevel) {
	zYzHZQzU.gZyteglR.Lock()
	zYzHZQzU.veSyGJOt = veSyGJOt
	zYzHZQzU.gZyteglR.Unlock()
}

// SetLogLevel sets the level by case-insensitive name (mirrors HSLogger.setLogLevel).
func SetLogLevel(gxSJGkQQ string) {
	switch strings.ToUpper(gxSJGkQQ) {
	case "ALL":
		oZeSpkgz.SetLevel(LogAll)
	case "TRACE":
		oZeSpkgz.SetLevel(LogTrace)
	case "DEBUG":
		oZeSpkgz.SetLevel(LogDebug)
	case "INFO":
		oZeSpkgz.SetLevel(LogInfo)
	case "WARN":
		oZeSpkgz.SetLevel(LogWarn)
	case "ERROR":
		oZeSpkgz.SetLevel(LogError)
	case "FATAL":
		oZeSpkgz.SetLevel(LogFatal)
	case "OFF":
		oZeSpkgz.SetLevel(LogOff)
	default:
		fmt.Printf("HSLogger.SetLogLevel: unknown level %q. Valid: ALL, TRACE, DEBUG, INFO, WARN, ERROR, FATAL, OFF\n", gxSJGkQQ)
	}
}

// SetDebugLevel sets the coarse 0..3 debug level (mirrors HSLogger.setDebugLevel):
// also flips Cfg.DebugLevel and raises the internal level to DEBUG at >=1.
func SetDebugLevel(zAdDRFpX int) {
	if zAdDRFpX < 0 || zAdDRFpX > 3 {
		fmt.Printf("HSLogger.SetDebugLevel: invalid level %d. Valid: 0,1,2,3\n", zAdDRFpX)
		return
	}
	Cfg.DebugLevel = zAdDRFpX
	if zAdDRFpX >= DebugLvl1 {
		oZeSpkgz.SetLevel(LogDebug)
	} else {
		oZeSpkgz.SetLevel(LogOff)
	}
}

// emit performs the level-gated, self-guarded write.
func (zYzHZQzU *HSLogger) fLTCxNQJ(veSyGJOt LogLevel, gDpGgscB, xvXqOsMy, vWIYhvqp string) {
	zYzHZQzU.gZyteglR.Lock()
	jkgmtDUP := zYzHZQzU.veSyGJOt
	voyLqxPh := zYzHZQzU.OnLog
	zYzHZQzU.gZyteglR.Unlock()

	if jkgmtDUP == LogOff || veSyGJOt < jkgmtDUP {
		return
	}
	if xvXqOsMy != "" {
		gDpGgscB += " #" + xvXqOsMy
	}
	if vWIYhvqp == "" {
		vWIYhvqp = "hsgolib"
	}
	mcuywuLv := fmt.Sprintf("[%d] [%s] [%s] - %s", time.Now().UnixMilli(), veSyGJOt.gxSJGkQQ(), vWIYhvqp, gDpGgscB)

	// Self-guard: a misbehaving host handler (or even a broken stdout) must never
	// crash the SDK. Mirrors hslog.dart's try/catch around dispatch.
	defer func() { _ = recover() }()
	if voyLqxPh != nil {
		voyLqxPh(mcuywuLv)
	} else {
		fmt.Println(mcuywuLv)
	}
}

func (zYzHZQzU *HSLogger) Trace(lDedaFCq string, gxSJGkQQ ...string) { zYzHZQzU.fLTCxNQJ(LogTrace, lDedaFCq, "", oZLtINjn(gxSJGkQQ)) }
func (zYzHZQzU *HSLogger) Debug(lDedaFCq string, gxSJGkQQ ...string) { zYzHZQzU.fLTCxNQJ(LogDebug, lDedaFCq, "", oZLtINjn(gxSJGkQQ)) }
func (zYzHZQzU *HSLogger) Info(lDedaFCq string, gxSJGkQQ ...string)  { zYzHZQzU.fLTCxNQJ(LogInfo, lDedaFCq, "", oZLtINjn(gxSJGkQQ)) }
func (zYzHZQzU *HSLogger) Warn(lDedaFCq string, gxSJGkQQ ...string)  { zYzHZQzU.fLTCxNQJ(LogWarn, lDedaFCq, "", oZLtINjn(gxSJGkQQ)) }
func (zYzHZQzU *HSLogger) Error(lDedaFCq string, gxSJGkQQ ...string) { zYzHZQzU.fLTCxNQJ(LogError, lDedaFCq, "", oZLtINjn(gxSJGkQQ)) }
func (zYzHZQzU *HSLogger) Fatal(lDedaFCq string, gxSJGkQQ ...string) { zYzHZQzU.fLTCxNQJ(LogFatal, lDedaFCq, "", oZLtINjn(gxSJGkQQ)) }

func (zYzHZQzU *HSLogger) TraceWithHashCode(lDedaFCq, xvXqOsMy string, gxSJGkQQ ...string) {
	zYzHZQzU.fLTCxNQJ(LogTrace, lDedaFCq, xvXqOsMy, oZLtINjn(gxSJGkQQ))
}
func (zYzHZQzU *HSLogger) DebugWithHashCode(lDedaFCq, xvXqOsMy string, gxSJGkQQ ...string) {
	zYzHZQzU.fLTCxNQJ(LogDebug, lDedaFCq, xvXqOsMy, oZLtINjn(gxSJGkQQ))
}
func (zYzHZQzU *HSLogger) InfoWithHashCode(lDedaFCq, xvXqOsMy string, gxSJGkQQ ...string) {
	zYzHZQzU.fLTCxNQJ(LogInfo, lDedaFCq, xvXqOsMy, oZLtINjn(gxSJGkQQ))
}
func (zYzHZQzU *HSLogger) WarnWithHashCode(lDedaFCq, xvXqOsMy string, gxSJGkQQ ...string) {
	zYzHZQzU.fLTCxNQJ(LogWarn, lDedaFCq, xvXqOsMy, oZLtINjn(gxSJGkQQ))
}
func (zYzHZQzU *HSLogger) ErrorWithHashCode(lDedaFCq, xvXqOsMy string, gxSJGkQQ ...string) {
	zYzHZQzU.fLTCxNQJ(LogError, lDedaFCq, xvXqOsMy, oZLtINjn(gxSJGkQQ))
}
func (zYzHZQzU *HSLogger) FatalWithHashCode(lDedaFCq, xvXqOsMy string, gxSJGkQQ ...string) {
	zYzHZQzU.fLTCxNQJ(LogFatal, lDedaFCq, xvXqOsMy, oZLtINjn(gxSJGkQQ))
}

func oZLtINjn(kaJKiDEU []string) string {
	if len(kaJKiDEU) > 0 {
		return kaJKiDEU[0]
	}
	return ""
}
