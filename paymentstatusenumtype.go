package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = PaymentStatusEnumType("")

// PaymentStatusEnumType is the OCPP 2.1 enumeration PaymentStatusEnumType:
// "(2.1) Status of the settlement of an ad hoc payment."
//
// Part 2 says that PaymentStatusEnumType is used by:
// notifySettlement:NotifySettlementRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.76
// PaymentStatusEnumType.
type PaymentStatusEnumType string

// [PaymentStatusEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.76.
const (
	// PaymentStatusEnumTypeSettled is "Settled": "Settled successfully by the
	// PSP."
	PaymentStatusEnumTypeSettled PaymentStatusEnumType = "Settled"
	// PaymentStatusEnumTypeCanceled is "Canceled": "No billable part of the
	// OCPP transaction, cancelation sent to the PSP."
	PaymentStatusEnumTypeCanceled PaymentStatusEnumType = "Canceled"
	// PaymentStatusEnumTypeRejected is "Rejected": "Rejected by the PSP."
	PaymentStatusEnumTypeRejected PaymentStatusEnumType = "Rejected"
	// PaymentStatusEnumTypeFailed is "Failed": "Sent after the final attempt
	// that fails due to communication problems."
	PaymentStatusEnumTypeFailed PaymentStatusEnumType = "Failed"
)

// IsValid reports whether the value is one of the [PaymentStatusEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.76.
func (p PaymentStatusEnumType) IsValid() bool {
	switch p {
	case PaymentStatusEnumTypeSettled,
		PaymentStatusEnumTypeCanceled,
		PaymentStatusEnumTypeRejected,
		PaymentStatusEnumTypeFailed:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (p PaymentStatusEnumType) String() string {
	return string(p)
}

// ParsePaymentStatusEnumType returns the [PaymentStatusEnumType] whose value
// is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.76. The match is case-sensitive and input is not trimmed. For
// example, ParsePaymentStatusEnumType("Settled") returns
// PaymentStatusEnumTypeSettled, but ParsePaymentStatusEnumType("settled")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     PaymentStatusEnumType values of section 3.76.
func ParsePaymentStatusEnumType(
	input string,
) (PaymentStatusEnumType, error) {
	return parseEnum[PaymentStatusEnumType](
		input,
		"PaymentStatusEnumType",
		"Enumerations 3.76",
	)
}
