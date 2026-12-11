package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = EvseKindEnumType("")

// EvseKindEnumType is the OCPP 2.1 enumeration EvseKindEnumType.
//
// Part 2 says that EvseKindEnumType is used by:
// Common:TariffConditionsFixedType, Common:TariffConditionsType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.40
// EvseKindEnumType.
type EvseKindEnumType string

// [EvseKindEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.40.
const (
	// EvseKindEnumTypeAC is "AC": "AC current EVSE"
	EvseKindEnumTypeAC EvseKindEnumType = "AC"
	// EvseKindEnumTypeDC is "DC": "DC current EVSE"
	EvseKindEnumTypeDC EvseKindEnumType = "DC"
)

// IsValid reports whether the value is one of the [EvseKindEnumType] values in
// OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.40.
func (e EvseKindEnumType) IsValid() bool {
	switch e {
	case EvseKindEnumTypeAC,
		EvseKindEnumTypeDC:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (e EvseKindEnumType) String() string {
	return string(e)
}

// ParseEvseKindEnumType returns the [EvseKindEnumType] whose value is exactly
// input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.40.
// The match is case-sensitive and input is not trimmed. For example,
// ParseEvseKindEnumType("AC") returns EvseKindEnumTypeAC, but
// ParseEvseKindEnumType("ac") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     EvseKindEnumType values of section 3.40.
func ParseEvseKindEnumType(
	input string,
) (EvseKindEnumType, error) {
	return parseEnum[EvseKindEnumType](
		input,
		"EvseKindEnumType",
		"Enumerations 3.40",
	)
}
