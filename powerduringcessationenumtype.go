package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = PowerDuringCessationEnumType("")

// PowerDuringCessationEnumType is the OCPP 2.1 enumeration
// PowerDuringCessationEnumType.
//
// Part 2 says that PowerDuringCessationEnumType is used by:
// Common:VoltageParamsType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.78
// PowerDuringCessationEnumType.
type PowerDuringCessationEnumType string

// [PowerDuringCessationEnumType] values, as defined in OCPP 2.1 Edition 2,
// Part 2, Enumerations, section 3.78.
const (
	// PowerDuringCessationEnumTypeActive is "Active": "Active power"
	PowerDuringCessationEnumTypeActive PowerDuringCessationEnumType = "Active"
	// PowerDuringCessationEnumTypeReactive is "Reactive": "Reactive power"
	PowerDuringCessationEnumTypeReactive PowerDuringCessationEnumType = "Reactive"
)

// IsValid reports whether the value is one of the
// [PowerDuringCessationEnumType] values in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.78.
func (p PowerDuringCessationEnumType) IsValid() bool {
	switch p {
	case PowerDuringCessationEnumTypeActive,
		PowerDuringCessationEnumTypeReactive:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (p PowerDuringCessationEnumType) String() string {
	return string(p)
}

// ParsePowerDuringCessationEnumType returns the [PowerDuringCessationEnumType]
// whose value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.78. The match is case-sensitive and input is not
// trimmed. For example, ParsePowerDuringCessationEnumType("Active") returns
// PowerDuringCessationEnumTypeActive, but
// ParsePowerDuringCessationEnumType("active") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     PowerDuringCessationEnumType values of section 3.78.
func ParsePowerDuringCessationEnumType(
	input string,
) (PowerDuringCessationEnumType, error) {
	return parseEnum[PowerDuringCessationEnumType](
		input,
		"PowerDuringCessationEnumType",
		"Enumerations 3.78",
	)
}
