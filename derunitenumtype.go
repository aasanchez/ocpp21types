package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DERUnitEnumType("")

// DERUnitEnumType is the OCPP 2.1 enumeration DERUnitEnumType.
//
// Part 2 says that DERUnitEnumType is used by: Common:DERCurveType,
// Common:FixedVarType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.35
// DERUnitEnumType.
type DERUnitEnumType string

// [DERUnitEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.35.
const (
	// DERUnitEnumTypeNotApplicable is "Not_Applicable": "No unit applicable
	// (e.g. for ride-through curves)"
	DERUnitEnumTypeNotApplicable DERUnitEnumType = "Not_Applicable"
	// DERUnitEnumTypePctMaxW is "PctMaxW": "Percentage of configured active
	// power"
	DERUnitEnumTypePctMaxW DERUnitEnumType = "PctMaxW"
	// DERUnitEnumTypePctMaxVar is "PctMaxVar": "Percentage of configured
	// reactive power"
	DERUnitEnumTypePctMaxVar DERUnitEnumType = "PctMaxVar"
	// DERUnitEnumTypePctWAvail is "PctWAvail": "Percentage of available
	// reserve active power"
	DERUnitEnumTypePctWAvail DERUnitEnumType = "PctWAvail"
	// DERUnitEnumTypePctVarAvail is "PctVarAvail": "Percentage of available
	// reserve reactive power"
	DERUnitEnumTypePctVarAvail DERUnitEnumType = "PctVarAvail"
	// DERUnitEnumTypePctEffectiveV is "PctEffectiveV": "Percentage of
	// effective voltage"
	DERUnitEnumTypePctEffectiveV DERUnitEnumType = "PctEffectiveV"
)

// IsValid reports whether the value is one of the [DERUnitEnumType] values in
// OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.35.
func (d DERUnitEnumType) IsValid() bool {
	switch d {
	case DERUnitEnumTypeNotApplicable,
		DERUnitEnumTypePctMaxW,
		DERUnitEnumTypePctMaxVar,
		DERUnitEnumTypePctWAvail,
		DERUnitEnumTypePctVarAvail,
		DERUnitEnumTypePctEffectiveV:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (d DERUnitEnumType) String() string {
	return string(d)
}

// ParseDERUnitEnumType returns the [DERUnitEnumType] whose value is exactly
// input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.35.
// The match is case-sensitive and input is not trimmed. For example,
// ParseDERUnitEnumType("Not_Applicable") returns DERUnitEnumTypeNotApplicable,
// but ParseDERUnitEnumType("not_applicable") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     DERUnitEnumType values of section 3.35.
func ParseDERUnitEnumType(
	input string,
) (DERUnitEnumType, error) {
	return parseEnum[DERUnitEnumType](
		input,
		"DERUnitEnumType",
		"Enumerations 3.35",
	)
}
