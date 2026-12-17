// hsmapping.go ← hsMapping.ts
//
// Per-feed field dictionary (fId -> *FieldData) plus the named index slots the
// derived-field math reads. Unset index slots default to DirtyValue (TRASH_VAL)
// so v1.0 (which never sets OI indices) skips OI derivation, exactly like JS.
package hsgolib

// DirtyValue marks an unset mapping index (== Cfg.TrashVal).
const DirtyValue = -2147483648

// Mapping is the field layout for one feed type.
type Mapping struct {
	FieldMap map[int]*FieldData

	MultiplierIndex  int
	PrecisionIndex   int
	LTPIndex         int
	CloseIndex       int
	ChangeIndex      int
	NetChangeIndex   int
	VolumeIndex2     int
	VolumeIndex      int
	VWAPIndex        int
	TurnoverIndex    int
	OIIndex          int
	PrevOIIndex      int
	OIChangeIndex    int
	OIChangePctIndex int

	ExchangeIndex int
	TokenIndex    int
	TSymbolIndex  int

	// serverFieldCount: count of wire fields HSM sends BEFORE SDK-appended
	// synthetic fields. The v2.0 parser rejects any wire fId >= this as corrupt.
	// Stays DirtyValue until dynamic loadMappings sets it (parser guards on > 0).
	ServerFieldCount int
	MaxFieldCount    int
}

func pEinoIUh() *Mapping {
	return &Mapping{
		FieldMap:         nil,
		MultiplierIndex:  DirtyValue,
		PrecisionIndex:   DirtyValue,
		LTPIndex:         DirtyValue,
		CloseIndex:       DirtyValue,
		ChangeIndex:      DirtyValue,
		NetChangeIndex:   DirtyValue,
		VolumeIndex2:     DirtyValue,
		VolumeIndex:      DirtyValue,
		VWAPIndex:        DirtyValue,
		TurnoverIndex:    DirtyValue,
		OIIndex:          DirtyValue,
		PrevOIIndex:      DirtyValue,
		OIChangeIndex:    DirtyValue,
		OIChangePctIndex: DirtyValue,
		ExchangeIndex:    53,
		TokenIndex:       52,
		TSymbolIndex:     54,
		ServerFieldCount: DirtyValue,
		MaxFieldCount:    DirtyValue,
	}
}

func (zCUwlrEH *Mapping) nRHDZyGf() {
	zCUwlrEH.FieldMap = make(map[int]*FieldData)
	zCUwlrEH.VolumeIndex = 4
	zCUwlrEH.LTPIndex = 5
	zCUwlrEH.VWAPIndex = 13
	zCUwlrEH.CloseIndex = 21
	zCUwlrEH.MultiplierIndex = 23
	zCUwlrEH.PrecisionIndex = 24
	zCUwlrEH.ChangeIndex = 25
	zCUwlrEH.NetChangeIndex = 26
	zCUwlrEH.TurnoverIndex = 27

	iJvDqrxO := func(zSdrsoNt int, fiPMpLPZ string, kaeNuigT FieldTypes, deDToxtW string) {
		zCUwlrEH.FieldMap[zSdrsoNt] = NewFieldData(zSdrsoNt, fiPMpLPZ, kaeNuigT, deDToxtW, RuleUnmodified)
	}
	iJvDqrxO(0, "ftm0", FieldTypeDate, "Feeder feed time")
	iJvDqrxO(1, "dtm1", FieldTypeDate, "DDS feed time")
	iJvDqrxO(2, "fdtm", FieldTypeDate, "Exchange feed time")
	iJvDqrxO(3, "ltt", FieldTypeDate, "Last Trade Time")
	iJvDqrxO(zCUwlrEH.VolumeIndex, "v", FieldTypeInt, "Trade Volume")
	iJvDqrxO(zCUwlrEH.LTPIndex, "ltp", FieldTypeFloat32, "Last Trade Price")
	iJvDqrxO(6, "ltq", FieldTypeInt, "Last Trade Quantity")
	iJvDqrxO(7, "tbq", FieldTypeInt, "Total Buy Quantity")
	iJvDqrxO(8, "tsq", FieldTypeInt, "Total Sell Quantity")
	iJvDqrxO(9, "bp", FieldTypeFloat32, "Best Bid Price")
	iJvDqrxO(10, "sp", FieldTypeFloat32, "Best Offer Price")
	iJvDqrxO(11, "bq", FieldTypeInt, "Best Bid Size")
	iJvDqrxO(12, "bs", FieldTypeInt, "Best Offer Size")
	iJvDqrxO(zCUwlrEH.VWAPIndex, "ap", FieldTypeFloat32, "VWAP/Average Price")
	iJvDqrxO(14, "lo", FieldTypeFloat32, "Low Price")
	iJvDqrxO(15, "h", FieldTypeFloat32, "High Price")
	iJvDqrxO(16, "lcl", FieldTypeFloat32, "Lower Circuit Limit")
	iJvDqrxO(17, "ucl", FieldTypeFloat32, "Upper Circuit Limit")
	iJvDqrxO(18, "yh", FieldTypeFloat32, "Fifty Two Week High/Yearly High")
	iJvDqrxO(19, "yl", FieldTypeFloat32, "Fifty Two Week Low/Yearly Low")
	iJvDqrxO(20, "op", FieldTypeFloat32, "Open Price")
	iJvDqrxO(zCUwlrEH.CloseIndex, "c", FieldTypeFloat32, "Close Price")
	iJvDqrxO(22, "oi", FieldTypeInt, "Open Interest")
	iJvDqrxO(zCUwlrEH.MultiplierIndex, "mul", FieldTypeInt, "Multiplier")
	iJvDqrxO(zCUwlrEH.PrecisionIndex, "prec", FieldTypeInt, "Precision")
	iJvDqrxO(zCUwlrEH.ChangeIndex, "cng", FieldTypeFloat32, "Change")
	iJvDqrxO(zCUwlrEH.NetChangeIndex, "nc", FieldTypeFloat32, "Percentage Change")
	iJvDqrxO(zCUwlrEH.TurnoverIndex, "to", FieldTypeFloat32, "Turn Over")

	zCUwlrEH.MaxFieldCount = len(zCUwlrEH.FieldMap)
}

func (zCUwlrEH *Mapping) tCOQEHmF() {
	zCUwlrEH.FieldMap = make(map[int]*FieldData)
	zCUwlrEH.LTPIndex = 2
	zCUwlrEH.CloseIndex = 3
	zCUwlrEH.MultiplierIndex = 8
	zCUwlrEH.PrecisionIndex = 9
	zCUwlrEH.ChangeIndex = 10
	zCUwlrEH.NetChangeIndex = 11

	iJvDqrxO := func(zSdrsoNt int, fiPMpLPZ string, kaeNuigT FieldTypes, deDToxtW string) {
		zCUwlrEH.FieldMap[zSdrsoNt] = NewFieldData(zSdrsoNt, fiPMpLPZ, kaeNuigT, deDToxtW, RuleUnmodified)
	}
	iJvDqrxO(0, "ftm0", FieldTypeDate, "Feeder feed time")
	iJvDqrxO(1, "dtm1", FieldTypeDate, "DDS feed time")
	iJvDqrxO(2, "iv", FieldTypeFloat32, "Index Value")
	iJvDqrxO(3, "ic", FieldTypeFloat32, "Index Close Price")
	iJvDqrxO(4, "tvalue", FieldTypeDate, "Exchange feed time")
	iJvDqrxO(5, "highPrice", FieldTypeFloat32, "High Price")
	iJvDqrxO(6, "lowPrice", FieldTypeFloat32, "Low Price")
	iJvDqrxO(7, "openingPrice", FieldTypeFloat32, "Open Price")
	iJvDqrxO(zCUwlrEH.MultiplierIndex, "mul", FieldTypeInt, "Multiplier")
	iJvDqrxO(zCUwlrEH.PrecisionIndex, "prec", FieldTypeInt, "Precision")
	iJvDqrxO(zCUwlrEH.ChangeIndex, "cng", FieldTypeFloat32, "Change")
	iJvDqrxO(zCUwlrEH.NetChangeIndex, "nc", FieldTypeFloat32, "Percentage Change")

	zCUwlrEH.MaxFieldCount = len(zCUwlrEH.FieldMap)
}

func (zCUwlrEH *Mapping) ouRIITZv() {
	zCUwlrEH.FieldMap = make(map[int]*FieldData)
	zCUwlrEH.MultiplierIndex = 32
	zCUwlrEH.PrecisionIndex = 33

	iJvDqrxO := func(zSdrsoNt int, fiPMpLPZ string, kaeNuigT FieldTypes, deDToxtW string) {
		zCUwlrEH.FieldMap[zSdrsoNt] = NewFieldData(zSdrsoNt, fiPMpLPZ, kaeNuigT, deDToxtW, RuleUnmodified)
	}
	iJvDqrxO(0, "ftm0", FieldTypeDate, "Feeder feed time")
	iJvDqrxO(1, "dtm1", FieldTypeDate, "DDS feed time")
	iJvDqrxO(2, "bp", FieldTypeFloat32, "Bid Price 1 [Best Bid Price]")
	iJvDqrxO(3, "bp1", FieldTypeFloat32, "Bid Price 2")
	iJvDqrxO(4, "bp2", FieldTypeFloat32, "Bid Price 3")
	iJvDqrxO(5, "bp3", FieldTypeFloat32, "Bid Price 4")
	iJvDqrxO(6, "bp4", FieldTypeFloat32, "Bid Price 5")
	iJvDqrxO(7, "sp", FieldTypeFloat32, "Offer Price 1 (Best Offer Price)")
	iJvDqrxO(8, "sp1", FieldTypeFloat32, "Offer Price 2")
	iJvDqrxO(9, "sp2", FieldTypeFloat32, "Offer Price 3")
	iJvDqrxO(10, "sp3", FieldTypeFloat32, "Offer Price 4")
	iJvDqrxO(11, "sp4", FieldTypeFloat32, "Offer Price 5")
	iJvDqrxO(12, "bq", FieldTypeInt, "Bid Size 1 (Best Bid Size)")
	iJvDqrxO(13, "bq1", FieldTypeInt, "Bid Size 2")
	iJvDqrxO(14, "bq2", FieldTypeInt, "Bid Size 3")
	iJvDqrxO(15, "bq3", FieldTypeInt, "Bid Size 4")
	iJvDqrxO(16, "bq4", FieldTypeInt, "Bid Size 5")
	iJvDqrxO(17, "bs", FieldTypeInt, "Offer Size 1 (Best Offer Size)")
	iJvDqrxO(18, "bs1", FieldTypeInt, "Offer Size 2")
	iJvDqrxO(19, "bs2", FieldTypeInt, "Offer Size 3")
	iJvDqrxO(20, "bs3", FieldTypeInt, "Offer Size 4")
	iJvDqrxO(21, "bs4", FieldTypeInt, "Offer Size 5")
	iJvDqrxO(22, "bno1", FieldTypeInt, "Bid Order 1")
	iJvDqrxO(23, "bno2", FieldTypeInt, "Bid Order 2")
	iJvDqrxO(24, "bno3", FieldTypeInt, "Bid Order 3")
	iJvDqrxO(25, "bno4", FieldTypeInt, "Bid Order 4")
	iJvDqrxO(26, "bno5", FieldTypeInt, "Bid Order 5")
	iJvDqrxO(27, "sno1", FieldTypeInt, "Offer Order 1")
	iJvDqrxO(28, "sno2", FieldTypeInt, "Offer Order 2")
	iJvDqrxO(29, "sno3", FieldTypeInt, "Offer Order 3")
	iJvDqrxO(30, "sno4", FieldTypeInt, "Offer Order 4")
	iJvDqrxO(31, "sno5", FieldTypeInt, "Offer Order 5")
	iJvDqrxO(zCUwlrEH.MultiplierIndex, "mul", FieldTypeInt, "Multiplier")
	iJvDqrxO(zCUwlrEH.PrecisionIndex, "prec", FieldTypeInt, "Precision")

	zCUwlrEH.MaxFieldCount = len(zCUwlrEH.FieldMap)
}
