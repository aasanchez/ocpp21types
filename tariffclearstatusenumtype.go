package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TariffClearStatusEnumType("")

// TariffClearStatusEnumType is the OCPP 2.1 enumeration
// TariffClearStatusEnumType.
//
// Part 2 says that TariffClearStatusEnumType is used by:
// Common:ClearTariffsResultType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.97
// TariffClearStatusEnumType.
type TariffClearStatusEnumType string

// [TariffClearStatusEnumType] values, as defined in OCPP 2.1 Edition 2, Part
// 2, Enumerations, section 3.97.
const (
	// TariffClearStatusEnumTypeAccepted is "Accepted": "Clearing tariff has
	// been accepted."
	TariffClearStatusEnumTypeAccepted TariffClearStatusEnumType = "Accepted"
	// TariffClearStatusEnumTypeRejected is "Rejected": "Clearing tariff has
	// been rejected. More info in statusInfo."
	TariffClearStatusEnumTypeRejected TariffClearStatusEnumType = "Rejected"
	// TariffClearStatusEnumTypeNoTariff is "NoTariff": "No tariff for EVSE of
	// IdToken"
	TariffClearStatusEnumTypeNoTariff TariffClearStatusEnumType = "NoTariff"
)

// IsValid reports whether the value is one of the [TariffClearStatusEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.97.
func (t TariffClearStatusEnumType) IsValid() bool {
	switch t {
	case TariffClearStatusEnumTypeAccepted,
		TariffClearStatusEnumTypeRejected,
		TariffClearStatusEnumTypeNoTariff:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TariffClearStatusEnumType) String() string {
	return string(t)
}

// ParseTariffClearStatusEnumType returns the [TariffClearStatusEnumType] whose
// value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.97. The match is case-sensitive and input is not
// trimmed. For example, ParseTariffClearStatusEnumType("Accepted") returns
// TariffClearStatusEnumTypeAccepted, but
// ParseTariffClearStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     TariffClearStatusEnumType values of section 3.97.
func ParseTariffClearStatusEnumType(
	input string,
) (TariffClearStatusEnumType, error) {
	return parseEnum[TariffClearStatusEnumType](
		input,
		"TariffClearStatusEnumType",
		"Enumerations 3.97",
	)
}
