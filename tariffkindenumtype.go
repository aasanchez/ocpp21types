package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TariffKindEnumType("")

// TariffKindEnumType is the OCPP 2.1 enumeration TariffKindEnumType.
//
// Part 2 says that TariffKindEnumType is used by: Common:TariffAssignmentType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.100
// TariffKindEnumType.
type TariffKindEnumType string

// [TariffKindEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.100.
const (
	// TariffKindEnumTypeDefaultTariff is "DefaultTariff": "Default tariff"
	TariffKindEnumTypeDefaultTariff TariffKindEnumType = "DefaultTariff"
	// TariffKindEnumTypeDriverTariff is "DriverTariff": "Driver-specific
	// tariff"
	TariffKindEnumTypeDriverTariff TariffKindEnumType = "DriverTariff"
)

// IsValid reports whether the value is one of the [TariffKindEnumType] values
// in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.100.
func (t TariffKindEnumType) IsValid() bool {
	switch t {
	case TariffKindEnumTypeDefaultTariff,
		TariffKindEnumTypeDriverTariff:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TariffKindEnumType) String() string {
	return string(t)
}

// ParseTariffKindEnumType returns the [TariffKindEnumType] whose value is
// exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.100. The match is case-sensitive and input is not trimmed. For
// example, ParseTariffKindEnumType("DefaultTariff") returns
// TariffKindEnumTypeDefaultTariff, but
// ParseTariffKindEnumType("defaulttariff") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     TariffKindEnumType values of section 3.100.
func ParseTariffKindEnumType(
	input string,
) (TariffKindEnumType, error) {
	return parseEnum[TariffKindEnumType](
		input,
		"TariffKindEnumType",
		"Enumerations 3.100",
	)
}
