package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CostKindEnumType("")

// CostKindEnumType is the OCPP 2.1 enumeration CostKindEnumType.
//
// Part 2 says that CostKindEnumType is used by: Common:CostType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.27
// CostKindEnumType.
type CostKindEnumType string

// [CostKindEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.27.
const (
	// CostKindEnumTypeCarbonDioxideEmission is "CarbonDioxideEmission":
	// "Absolute value. Carbon Dioxide emissions, in grams per kWh"
	CostKindEnumTypeCarbonDioxideEmission CostKindEnumType = "CarbonDioxideEmission"
	// CostKindEnumTypeRelativePricePercentage is "RelativePricePercentage":
	// "Relative value. Percentage of renewable generation within total
	// generation."
	CostKindEnumTypeRelativePricePercentage CostKindEnumType = "RelativePricePercentage"
	// CostKindEnumTypeRenewableGenerationPercentage is
	// "RenewableGenerationPercentage": "Relative value. Price per kWh, as
	// percentage relative to the maximum price stated in any of all tariffs
	// indicated to the EV."
	CostKindEnumTypeRenewableGenerationPercentage CostKindEnumType = "RenewableGenerationPercentage"
)

// IsValid reports whether the value is one of the [CostKindEnumType] values in
// OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.27.
func (c CostKindEnumType) IsValid() bool {
	switch c {
	case CostKindEnumTypeCarbonDioxideEmission,
		CostKindEnumTypeRelativePricePercentage,
		CostKindEnumTypeRenewableGenerationPercentage:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CostKindEnumType) String() string {
	return string(c)
}

// ParseCostKindEnumType returns the [CostKindEnumType] whose value is exactly
// input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.27.
// The match is case-sensitive and input is not trimmed. For example,
// ParseCostKindEnumType("CarbonDioxideEmission") returns
// CostKindEnumTypeCarbonDioxideEmission, but
// ParseCostKindEnumType("carbondioxideemission") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CostKindEnumType values of section 3.27.
func ParseCostKindEnumType(
	input string,
) (CostKindEnumType, error) {
	return parseEnum[CostKindEnumType](
		input,
		"CostKindEnumType",
		"Enumerations 3.27",
	)
}
