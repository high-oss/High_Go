// fielddata.go ← hsFieldData.ts (+ hsFieldDetails.dart) : per-field descriptor.
package hsgolib

// FieldData describes one field within a feed's mapping.
//
//	ServerIndex — slot in the topic's value array (the user-facing index)
//	JKey        — JSON output key
//	Type        — value type (drives JSON formatting)
//	Desc        — human description
//	Rule        — v2.0 delta transform selector (PRICE/QUANTITY/DATE/...)
type FieldData struct {
	ServerIndex int
	JKey        string
	Type        FieldTypes
	Desc        string
	Rule        FieldRules
}

// NewFieldData mirrors the HSFieldData constructor (rule defaults UNMODIFIED).
func NewFieldData(prNPWMhN int, fiPMpLPZ string, kaeNuigT FieldTypes, deDToxtW string, xVsLlaIU FieldRules) *FieldData {
	return &FieldData{ServerIndex: prNPWMhN, JKey: fiPMpLPZ, Type: kaeNuigT, Desc: deDToxtW, Rule: xVsLlaIU}
}
