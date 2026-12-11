package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CostDimensionEnumType("")

// CostDimensionEnumType is the OCPP 2.1 enumeration CostDimensionEnumType:
// "Usage dimension for cost in charging period."
//
// Part 2 says that CostDimensionEnumType is used by: Common:CostDimensionType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.26
// CostDimensionEnumType.
type CostDimensionEnumType string

// [CostDimensionEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.26.
const (
	// CostDimensionEnumTypeEnergy is "Energy": "Total amount of energy
	// (dis-)charged during this charging period, defined in Wh
	// (kiloWatt-hours). When negative, more energy was feed into the grid then
	// charged into the EV."
	CostDimensionEnumTypeEnergy CostDimensionEnumType = "Energy"
	// CostDimensionEnumTypeMaxCurrent is "MaxCurrent": "Sum of the maximum
	// current over all phases, reached during this charging period, defined in
	// A (Ampere)."
	CostDimensionEnumTypeMaxCurrent CostDimensionEnumType = "MaxCurrent"
	// CostDimensionEnumTypeMinCurrent is "MinCurrent": "Sum of the minimum
	// current over all phases, reached during this charging period, when
	// negative, current has flowed from the EV to the grid. Defined in A
	// (Ampere)."
	CostDimensionEnumTypeMinCurrent CostDimensionEnumType = "MinCurrent"
	// CostDimensionEnumTypeMaxPower is "MaxPower": "Maximum power reached
	// during this charging period: defined in W (Watt)."
	CostDimensionEnumTypeMaxPower CostDimensionEnumType = "MaxPower"
	// CostDimensionEnumTypeMinPower is "MinPower": "Minimum power reached
	// during this charging period: defined in W (Watt), when negative, the
	// power has flowed from the EV to the grid."
	CostDimensionEnumTypeMinPower CostDimensionEnumType = "MinPower"
	// CostDimensionEnumTypeIdleTIme is "IdleTIme": "Time not charging during
	// this charging period: defined in seconds."
	CostDimensionEnumTypeIdleTIme CostDimensionEnumType = "IdleTIme"
	// CostDimensionEnumTypeChargingTime is "ChargingTime": "Time charging
	// during this charging period: defined in seconds."
	CostDimensionEnumTypeChargingTime CostDimensionEnumType = "ChargingTime"
)

// IsValid reports whether the value is one of the [CostDimensionEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.26.
func (c CostDimensionEnumType) IsValid() bool {
	switch c {
	case CostDimensionEnumTypeEnergy,
		CostDimensionEnumTypeMaxCurrent,
		CostDimensionEnumTypeMinCurrent,
		CostDimensionEnumTypeMaxPower,
		CostDimensionEnumTypeMinPower,
		CostDimensionEnumTypeIdleTIme,
		CostDimensionEnumTypeChargingTime:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CostDimensionEnumType) String() string {
	return string(c)
}

// ParseCostDimensionEnumType returns the [CostDimensionEnumType] whose value
// is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.26. The match is case-sensitive and input is not trimmed. For
// example, ParseCostDimensionEnumType("Energy") returns
// CostDimensionEnumTypeEnergy, but ParseCostDimensionEnumType("energy")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CostDimensionEnumType values of section 3.26.
func ParseCostDimensionEnumType(
	input string,
) (CostDimensionEnumType, error) {
	return parseEnum[CostDimensionEnumType](
		input,
		"CostDimensionEnumType",
		"Enumerations 3.26",
	)
}
