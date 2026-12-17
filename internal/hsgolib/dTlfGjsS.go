// Package hsgolib is a Go port of the HyperSync market-data (HSM) and
// interactive (HSI) WebSocket SDKs. It mirrors the file structure and behavior
// of the TypeScript (hypersyncjslib) and Dart (hsdartlib) SDKs; on any conflict
// the JS behavior is preferred.
//
// constants.go ← hsConstants.ts : all protocol enums, message-type codes,
// JSON key strings, field-id maps, and the request maps.
package hsgolib

// FieldTypes mirrors hsConstants.ts FieldTypes (iota order preserved).
type FieldTypes int

const (
	FieldTypeFloat32 FieldTypes = iota // 0
	FieldTypeInt                       // 1
	FieldTypeLong                      // 2
	FieldTypeDate                      // 3
	FieldTypeString                    // 4
)

// FieldRules mirrors hsConstants.ts FieldRules (iota order preserved).
//
//	UNMODIFIED      = no change
//	PRICE           = recVal * tickSize +/- basePrice
//	QUANTITY        = recVal * lotSize
//	DATE            = recVal +/- baseTime
//	BASE_PRICE_ONLY = recVal +/- basePrice
type FieldRules int

const (
	RuleUnmodified    FieldRules = iota // 0
	RulePrice                           // 1
	RuleQuantity                        // 2
	RuleDate                            // 3
	RuleBasePriceOnly                   // 4
)

// Scrip / Index / Depth field-id positional enums (hsConstants.ts).
const (
	SfLTP   = 0
	SfVOL   = 1
	SfLTT   = 2
	SfFDTM  = 3
	SfBQ    = 4
	SfBS    = 5
	SfBP    = 6
	SfSP    = 7
	SfLTQ   = 8
	SfTBQ   = 9
	SfTSQ   = 10
	SfAP    = 11
	SfOI    = 12
	SfLO    = 13
	SfHI    = 14
	SfYH    = 15
	SfYL    = 16
	SfLCL   = 17
	SfUCL   = 18
	SfOP    = 19
	SfCLOSE = 20
)

// Response JSON keys (RESPONSE_KEYS).
const (
	KeyStatus           = "stat"
	KeyType             = "type"
	KeyMsg              = "msg"
	KeyStatCode         = "stCode"
	KeyServerType       = "sType"
	KeyStreamDataConfig = "streamDataConfig"
	KeySessionID        = "sessionid"
	KeyMaxScripsPerReq  = "maxScripPerReq"
	KeyMaxScripsPerConn = "maxScripPerConn"
)

const StatusOK = 75

// RESPONSE_VALUES
const (
	RVSuccessful   = "successful"
	RVFailed       = "failed"
	RVInvdFldCount = "invalid field count"
	RVNotAvl       = "--"
)

// CHANNEL_DATA_MODE
const (
	ChannelModeLite = 76
	ChannelModeFull = 70
)

// ResponseTypes — per-record discriminator inside v1.0/1.5 data frames.
const (
	RespTypeSnap   = 83
	RespTypeUpdate = 85
	RespTypeLite   = 76
)

// BinRespStat — 1-char wire status.
const (
	BinRespStatOK    = "K"
	BinRespStatNotOK = "N"
)

// STAT — client-facing status strings.
const (
	StatOK    = "Ok"
	StatNotOK = "NotOk"
)

// TopicTypes / PREFIX feed prefixes.
const (
	TopicScrip = "sf"
	TopicIndex = "if"
	TopicDepth = "dp"
)

// Request JSON keys (Keys).
const (
	JKType          = "type"
	JKSessionID     = "sessionid"
	JKScrips        = "scrips"
	JKChannelNum    = "channelnum"
	JKChannelNums   = "channelnums"
	JKJwt           = "jwt"
	JKRedisKey      = "redis"
	JKStkPrc        = "stkprc"
	JKHighStk       = "highstk"
	JKLowStk        = "lowstk"
	JKOpcKey        = "key"
	JKAuthorization = "Authorization"
	JKSid           = "Sid"
	JKXAccessToken  = "x-access-token"
	JKSource        = "source"
	JKMode          = "mode"
)

// ReqTypeValues — inbound request "type" verbs.
const (
	ReqConnection      = "cn"
	ReqReConnection    = "recn"
	ReqScripSubs       = "mws"
	ReqScripUnsubs     = "mwu"
	ReqIndexSubs       = "ifs"
	ReqIndexUnsubs     = "ifu"
	ReqDepthSubs       = "dps"
	ReqDepthUnsubs     = "dpu"
	ReqChannelResume   = "cr"
	ReqChannelPause    = "cp"
	ReqSnapMW          = "mwsp"
	ReqSnapDP          = "dpsp"
	ReqSnapIF          = "ifsp"
	ReqOpcSubs         = "opc"
	ReqLite            = "lit"
	ReqFull            = "ful"
	ReqChannelUnsubs   = "cu"
	ReqThrottling      = "ti"
	ReqStr             = "str"
	ReqForceConnection = "fcn"
	ReqLog             = "log"
	ReqPong            = "pong"
	ReqAddBatchScrip   = "abs"
	ReqAddBatchIndex   = "abi"
	ReqAddBatchDepth   = "abd"
	ReqClearBatch      = "cb"
	ReqBatchSubs       = "bs"
	ReqBatchUnsubs     = "bu"
)

// RespTypeValues — outbound response "type" verbs.
const (
	RespConn        = "cn"
	RespReConn      = "recn"
	RespSubs        = "sub"
	RespUnsubs      = "unsub"
	RespSnap        = "snap"
	RespChannelR    = "cr"
	RespChannelP    = "cp"
	RespOpc         = "opc"
	RespLite        = "lit"
	RespFull        = "ful"
	RespBatchSubs   = "bs"
	RespBatchUnsubs = "bu"
	RespClientMsgs  = "client msg"
)

// BinRespTypes — v1.0/1.5 binary message-type codes.
const (
	BinConnectionGbl   = 1
	BinThrottlingType  = 2
	BinAckType         = 3
	BinSubscribeType   = 4
	BinUnsubscribeType = 5
	BinDataType        = 6
	BinChPauseType     = 7
	BinChResumeType    = 8
	BinSnapshot        = 9
	BinOpcSubscribe    = 10
	BinLiteFull        = 12
	BinBatchSubs       = 15
	BinBatchUnsubs     = 16
	BinChUnsubs        = 17
	BinPong            = 13
	BinLog             = 14
	BinReConnectionGbl = 18
	BinServerMsgs      = 50
	BinClientMsgs      = 20
)

// BinRespTypesV20 — v2.0 binary message-type codes (note mixed signs, mirrors JS).
const (
	BinV20ConnectionNew   = 32501
	BinV20ThrottlingType  = 32502
	BinV20AckType         = -32503
	BinV20SubscribeType   = -32504
	BinV20UnsubscribeType = -32505
	BinV20AckNumber       = -32506
	BinV20ChPauseType     = -32507
	BinV20ChResumeType    = -32508
	BinV20Snapshot        = -32509
	BinV20OpcSubscribe    = -32510
	BinV20Ping            = -32511
	BinV20LiteFull        = -32512
	BinV20Pong            = -32513
	BinV20Log             = -32514
	BinV20BatchSubs       = -32515
	BinV20BatchUnsubs     = -32516
	BinV20ChUnsubs        = -32517
	BinV20ReConnectionNew = -32518
	BinV20ServerMsgs      = -32550
	BinV20ClientMsgs      = -32520
)

// SessionStatus
const (
	SessionNew           = 0
	SessionJoin          = 1
	SessionUninitialized = -1
)

// RespCodes — client-facing status codes.
const (
	CodeSuccess               = 200
	CodeConnectionFailed      = 11001
	CodeConnectionInvalid     = 11002
	CodeSubscriptionFailed    = 11011
	CodeUnsubscriptionFailed  = 11012
	CodeSnapshotFailed        = 11013
	CodeChannelPFailed        = 11031
	CodeChannelRFailed        = 11032
	CodeChannelLiteFullFailed = 12001
	CodeChannelUnsubFailed    = 12002
	CodeBatchSubsFailed       = 12003
	CodeBatchUnsubsFailed     = 12004
	CodeReConnectionFailed    = 12005
)

// SCRIPFID_MAP — server field-id strings.
const (
	SfidChange      = "f101"
	SfidNetChange   = "f102"
	SfidTurnover    = "f103"
	SfidVolume      = "s104"
	SfidVolume2     = "L104"
	SfidLTP         = "s105"
	SfidClose       = "s121"
	SfidVWAP        = "s113"
	SfidOI          = "s122"
	SfidPrevOI      = "s123"
	SfidOIChange    = "f112"
	SfidOIChangePct = "f113"
	SfidMulti       = "f106"
	SfidPrec        = "f107"
)

// INDEXFID_MAP
const (
	IfidLTP       = "i102"
	IfidClose     = "i103"
	IfidChange    = "f104"
	IfidNetChange = "f105"
	IfidMulti     = "f108"
	IfidPrec      = "f109"
)

// DEPTHFID_MAP
const (
	DfidMulti = "f110"
	DfidPrec  = "f111"
)

// HSMVersions
const (
	HSMV10 = "v1.0"
	HSMV15 = "v1.5"
	HSMV20 = "v2.0"
)

// reqMapEntry models the JS requestMap tuple [type, prefix|mode|null].
// Prefix holds the scrip prefix ("sf"/"if"/"dp"); Mode holds the channel mode
// byte for LITE/FULL. Only one is meaningful per entry.
type swQVRLyH struct {
	Type   int
	Prefix string
	Mode   int
}

// requestMap — v1.0/1.5 request type -> [binary type, prefix/mode].
var jXaByppN = map[string]swQVRLyH{
	ReqScripSubs:     {BinSubscribeType, TopicScrip, 0},
	ReqScripUnsubs:   {BinUnsubscribeType, TopicScrip, 0},
	ReqIndexSubs:     {BinSubscribeType, TopicIndex, 0},
	ReqIndexUnsubs:   {BinUnsubscribeType, TopicIndex, 0},
	ReqDepthSubs:     {BinSubscribeType, TopicDepth, 0},
	ReqDepthUnsubs:   {BinUnsubscribeType, TopicDepth, 0},
	ReqChannelPause:  {BinChPauseType, "", 0},
	ReqChannelResume: {BinChResumeType, "", 0},
	ReqSnapMW:        {BinSnapshot, TopicScrip, 0},
	ReqSnapIF:        {BinSnapshot, TopicIndex, 0},
	ReqSnapDP:        {BinSnapshot, TopicDepth, 0},
	ReqFull:          {BinLiteFull, "", ChannelModeFull},
	ReqLite:          {BinLiteFull, "", ChannelModeLite},
	ReqChannelUnsubs: {BinChUnsubs, "", 0},
	ReqBatchSubs:     {BinBatchSubs, "", 0},
	ReqBatchUnsubs:   {BinBatchUnsubs, "", 0},
	ReqOpcSubs:       {BinOpcSubscribe, "", 0},
}

// requestMapV20 — v2.0 request type -> [binary type, prefix/mode].
var yEJZeUFe = map[string]swQVRLyH{
	ReqScripSubs:     {BinV20SubscribeType, TopicScrip, 0},
	ReqScripUnsubs:   {BinV20UnsubscribeType, TopicScrip, 0},
	ReqIndexSubs:     {BinV20SubscribeType, TopicIndex, 0},
	ReqIndexUnsubs:   {BinV20UnsubscribeType, TopicIndex, 0},
	ReqDepthSubs:     {BinV20SubscribeType, TopicDepth, 0},
	ReqDepthUnsubs:   {BinV20UnsubscribeType, TopicDepth, 0},
	ReqChannelPause:  {BinV20ChPauseType, "", 0},
	ReqChannelResume: {BinV20ChResumeType, "", 0},
	ReqSnapMW:        {BinV20Snapshot, TopicScrip, 0},
	ReqSnapIF:        {BinV20Snapshot, TopicIndex, 0},
	ReqSnapDP:        {BinV20Snapshot, TopicDepth, 0},
	ReqFull:          {BinV20LiteFull, "", ChannelModeFull},
	ReqLite:          {BinV20LiteFull, "", ChannelModeLite},
	ReqChannelUnsubs: {BinV20ChUnsubs, "", 0},
	ReqBatchSubs:     {BinV20BatchSubs, "", 0},
	ReqBatchUnsubs:   {BinV20BatchUnsubs, "", 0},
	ReqOpcSubs:       {BinV20OpcSubscribe, "", 0},
}
