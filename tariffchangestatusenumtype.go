package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TariffChangeStatusEnumType("")

// TariffChangeStatusEnumType is the OCPP 2.1 enumeration
// TariffChangeStatusEnumType.
//
// Part 2 says that TariffChangeStatusEnumType is used by:
// changeTransactionTariff:ChangeTransactionTariffResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.96
// TariffChangeStatusEnumType.
type TariffChangeStatusEnumType string

// [TariffChangeStatusEnumType] values, as defined in OCPP 2.1 Edition 2, Part
// 2, Enumerations, section 3.96.
const (
	// TariffChangeStatusEnumTypeAccepted is "Accepted": "Tariff has been
	// accepted."
	TariffChangeStatusEnumTypeAccepted TariffChangeStatusEnumType = "Accepted"
	// TariffChangeStatusEnumTypeRejected is "Rejected": "Tariff has been
	// rejected. More info in statusInfo."
	TariffChangeStatusEnumTypeRejected TariffChangeStatusEnumType = "Rejected"
	// TariffChangeStatusEnumTypeTooManyElements is "TooManyElements": "Tariff
	// has too many elements and cannot be processed."
	TariffChangeStatusEnumTypeTooManyElements TariffChangeStatusEnumType = "TooManyElements"
	// TariffChangeStatusEnumTypeConditionNotSupported is
	// "ConditionNotSupported": "A condition is not supported, or conditions
	// are not supported at all."
	TariffChangeStatusEnumTypeConditionNotSupported TariffChangeStatusEnumType = "ConditionNotSupported"
	// TariffChangeStatusEnumTypeTxNotFound is "TxNotFound": "Transaction does
	// not exist or has already ended"
	TariffChangeStatusEnumTypeTxNotFound TariffChangeStatusEnumType = "TxNotFound"
	// TariffChangeStatusEnumTypeNoCurrencyChange is "NoCurrencyChange":
	// "Cannot change currency during a transaction"
	TariffChangeStatusEnumTypeNoCurrencyChange TariffChangeStatusEnumType = "NoCurrencyChange"
)

// IsValid reports whether the value is one of the [TariffChangeStatusEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.96.
func (t TariffChangeStatusEnumType) IsValid() bool {
	switch t {
	case TariffChangeStatusEnumTypeAccepted,
		TariffChangeStatusEnumTypeRejected,
		TariffChangeStatusEnumTypeTooManyElements,
		TariffChangeStatusEnumTypeConditionNotSupported,
		TariffChangeStatusEnumTypeTxNotFound,
		TariffChangeStatusEnumTypeNoCurrencyChange:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TariffChangeStatusEnumType) String() string {
	return string(t)
}

// ParseTariffChangeStatusEnumType returns the [TariffChangeStatusEnumType]
// whose value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.96. The match is case-sensitive and input is not
// trimmed. For example, ParseTariffChangeStatusEnumType("Accepted") returns
// TariffChangeStatusEnumTypeAccepted, but
// ParseTariffChangeStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     TariffChangeStatusEnumType values of section 3.96.
func ParseTariffChangeStatusEnumType(
	input string,
) (TariffChangeStatusEnumType, error) {
	return parseEnum[TariffChangeStatusEnumType](
		input,
		"TariffChangeStatusEnumType",
		"Enumerations 3.96",
	)
}
