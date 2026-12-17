// config.go ← hsConfig.ts : static/mutable SDK configuration.
//
// JS exposes these as static fields on an abstract HSConfig class. Go uses a
// single package-level value `Cfg`; immutable values are documented as such,
// mutable ones (DebugLevel, MaxScrips*, Send* flags) are changed at runtime
// exactly like the JS statics.
package hsgolib

// HSDebugLevel — coarse 3-level debug control (mirrors hsConstants.ts HSDebugLevel).
const (
	DebugOff  = 0
	DebugLvl1 = 1
	DebugLvl2 = 2
	DebugLvl3 = 3
)

// config holds the SDK-wide settings ported from hsConfig.ts.
type iTjfirIK struct {
	LibVersion string
	Source     string
	SDKType    int

	LogData             bool
	WasmEnabled         bool
	DefaultHeartbeatSec int

	// Coarse debug level (0..3). Drives gated debug emits.
	DebugLevel int

	// Anomaly detector threshold (fraction). 0.05 = 5%.
	AnomalyPctThreshold float64

	// Skip/no-value sentinel coming from UDP.
	TrashVal int64

	StreamDataEnabled bool
	DefaultUserMode   string

	SendTradingSymbolAlways          bool
	SendMultiplierAndPrecisionAlways bool

	MaxScripsPerReq  int
	MaxScripsPerConn int
}

// Cfg is the single, mutable configuration instance (the JS HSConfig statics).
// libVersion is the single source of truth for the SDK version. Source is
// derived from it below via compile-time string concatenation — Go supports
// `+` on string constants, so there is no need to hardcode the version twice.
const yTGKohSZ = "7.0.0"

var Cfg = iTjfirIK{
	LibVersion:                       yTGKohSZ,
	Source:                           "GoSDK-v" + yTGKohSZ,
	SDKType:                          8,
	LogData:                          false,
	WasmEnabled:                      false,
	DefaultHeartbeatSec:              12,
	DebugLevel:                       DebugOff,
	AnomalyPctThreshold:              0.05,
	TrashVal:                         -2147483648,
	StreamDataEnabled:                true,
	DefaultUserMode:                  "N",
	SendTradingSymbolAlways:          false,
	SendMultiplierAndPrecisionAlways: false,
	MaxScripsPerReq:                  100,
	MaxScripsPerConn:                 500,
}

// SdkIntVersion encodes LibVersion as major*10000 + minor*100 + bugfix
// (mirrors HSUtil.getSdkIntVersion).
func SdkIntVersion() int {
	return aiYXsbIE(Cfg.LibVersion)
}
