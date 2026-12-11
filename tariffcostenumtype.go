package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TariffCostEnumType("")

// TariffCostEnumType is the OCPP 2.1 enumeration TariffCostEnumType: "Type of
// cost: normal cost calculation, or limited to a min or max value."
//
// Part 2 says that TariffCostEnumType is used by: Common:TotalCostType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.98
// TariffCostEnumType.
type TariffCostEnumType string

// [TariffCostEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.98.
const (
	// TariffCostEnumTypeNormalCost is "NormalCost": "Cost is result of normal
	// cost calculation."
	TariffCostEnumTypeNormalCost TariffCostEnumType = "NormalCost"
	// TariffCostEnumTypeMinCost is "MinCost": "Cost is the minimum cost for
	// this tariff."
	TariffCostEnumTypeMinCost TariffCostEnumType = "MinCost"
	// TariffCostEnumTypeMaxCost is "MaxCost": "Cost is the maximum cost for
	// this tariff."
	TariffCostEnumTypeMaxCost TariffCostEnumType = "MaxCost"
)

// IsValid reports whether the value is one of the [TariffCostEnumType] values
// in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.98.
func (t TariffCostEnumType) IsValid() bool {
	switch t {
	case TariffCostEnumTypeNormalCost,
		TariffCostEnumTypeMinCost,
		TariffCostEnumTypeMaxCost:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TariffCostEnumType) String() string {
	return string(t)
}

// ParseTariffCostEnumType returns the [TariffCostEnumType] whose value is
// exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.98. The match is case-sensitive and input is not trimmed. For
// example, ParseTariffCostEnumType("NormalCost") returns
// TariffCostEnumTypeNormalCost, but ParseTariffCostEnumType("normalcost")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     TariffCostEnumType values of section 3.98.
func ParseTariffCostEnumType(
	input string,
) (TariffCostEnumType, error) {
	return parseEnum[TariffCostEnumType](
		input,
		"TariffCostEnumType",
		"Enumerations 3.98",
	)
}
