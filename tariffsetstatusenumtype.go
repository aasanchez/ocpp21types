package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TariffSetStatusEnumType("")

// TariffSetStatusEnumType is the OCPP 2.1 enumeration TariffSetStatusEnumType.
//
// Part 2 says that TariffSetStatusEnumType is used by:
// setDefaultTariff:SetDefaultTariffResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.101
// TariffSetStatusEnumType.
type TariffSetStatusEnumType string

// [TariffSetStatusEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.101.
const (
	// TariffSetStatusEnumTypeAccepted is "Accepted": "Tariff has been
	// accepted."
	TariffSetStatusEnumTypeAccepted TariffSetStatusEnumType = "Accepted"
	// TariffSetStatusEnumTypeRejected is "Rejected": "Tariff has been
	// rejected. More info in statusInfo."
	TariffSetStatusEnumTypeRejected TariffSetStatusEnumType = "Rejected"
	// TariffSetStatusEnumTypeTooManyElements is "TooManyElements": "Tariff has
	// too many elements and cannot be processed."
	TariffSetStatusEnumTypeTooManyElements TariffSetStatusEnumType = "TooManyElements"
	// TariffSetStatusEnumTypeConditionNotSupported is "ConditionNotSupported":
	// "A condition is not supported, or conditions are not supported at all."
	TariffSetStatusEnumTypeConditionNotSupported TariffSetStatusEnumType = "ConditionNotSupported"
	// TariffSetStatusEnumTypeDuplicateTariffId is "DuplicateTariffId":
	// "TariffId already exists in Charging Station."
	TariffSetStatusEnumTypeDuplicateTariffId TariffSetStatusEnumType = "DuplicateTariffId"
)

// IsValid reports whether the value is one of the [TariffSetStatusEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.101.
func (t TariffSetStatusEnumType) IsValid() bool {
	switch t {
	case TariffSetStatusEnumTypeAccepted,
		TariffSetStatusEnumTypeRejected,
		TariffSetStatusEnumTypeTooManyElements,
		TariffSetStatusEnumTypeConditionNotSupported,
		TariffSetStatusEnumTypeDuplicateTariffId:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TariffSetStatusEnumType) String() string {
	return string(t)
}

// ParseTariffSetStatusEnumType returns the [TariffSetStatusEnumType] whose
// value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.101. The match is case-sensitive and input is not
// trimmed. For example, ParseTariffSetStatusEnumType("Accepted") returns
// TariffSetStatusEnumTypeAccepted, but
// ParseTariffSetStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     TariffSetStatusEnumType values of section 3.101.
func ParseTariffSetStatusEnumType(
	input string,
) (TariffSetStatusEnumType, error) {
	return parseEnum[TariffSetStatusEnumType](
		input,
		"TariffSetStatusEnumType",
		"Enumerations 3.101",
	)
}
