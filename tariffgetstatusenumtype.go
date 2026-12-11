package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TariffGetStatusEnumType("")

// TariffGetStatusEnumType is the OCPP 2.1 enumeration TariffGetStatusEnumType.
//
// Part 2 says that TariffGetStatusEnumType is used by:
// getTariffs:GetTariffsResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.99
// TariffGetStatusEnumType.
type TariffGetStatusEnumType string

// [TariffGetStatusEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.99.
const (
	// TariffGetStatusEnumTypeAccepted is "Accepted": "Tariff has been
	// accepted."
	TariffGetStatusEnumTypeAccepted TariffGetStatusEnumType = "Accepted"
	// TariffGetStatusEnumTypeRejected is "Rejected": "Tariff has been
	// rejected. More info in statusInfo."
	TariffGetStatusEnumTypeRejected TariffGetStatusEnumType = "Rejected"
	// TariffGetStatusEnumTypeNoTariff is "NoTariff": "No tariff present on
	// Charging Station or EVSE."
	TariffGetStatusEnumTypeNoTariff TariffGetStatusEnumType = "NoTariff"
)

// IsValid reports whether the value is one of the [TariffGetStatusEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.99.
func (t TariffGetStatusEnumType) IsValid() bool {
	switch t {
	case TariffGetStatusEnumTypeAccepted,
		TariffGetStatusEnumTypeRejected,
		TariffGetStatusEnumTypeNoTariff:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TariffGetStatusEnumType) String() string {
	return string(t)
}

// ParseTariffGetStatusEnumType returns the [TariffGetStatusEnumType] whose
// value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.99. The match is case-sensitive and input is not
// trimmed. For example, ParseTariffGetStatusEnumType("Accepted") returns
// TariffGetStatusEnumTypeAccepted, but
// ParseTariffGetStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     TariffGetStatusEnumType values of section 3.99.
func ParseTariffGetStatusEnumType(
	input string,
) (TariffGetStatusEnumType, error) {
	return parseEnum[TariffGetStatusEnumType](
		input,
		"TariffGetStatusEnumType",
		"Enumerations 3.99",
	)
}
