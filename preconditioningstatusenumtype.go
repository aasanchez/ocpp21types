package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = PreconditioningStatusEnumType("")

// PreconditioningStatusEnumType is the OCPP 2.1 enumeration
// PreconditioningStatusEnumType: "(2.1) Preconditioning status of the battery"
//
// Part 2 says that PreconditioningStatusEnumType is used by:
// transactionEvent:TransactionEventRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.79
// PreconditioningStatusEnumType.
type PreconditioningStatusEnumType string

// [PreconditioningStatusEnumType] values, as defined in OCPP 2.1 Edition 2,
// Part 2, Enumerations, section 3.79.
const (
	// PreconditioningStatusEnumTypeUnknown is "Unknown": "No information
	// available on the status of preconditioning"
	PreconditioningStatusEnumTypeUnknown PreconditioningStatusEnumType = "Unknown"
	// PreconditioningStatusEnumTypeReady is "Ready": "The battery is
	// preconditioned and ready to react directly on a given setpoint for
	// charging (and discharging when available)."
	PreconditioningStatusEnumTypeReady PreconditioningStatusEnumType = "Ready"
	// PreconditioningStatusEnumTypeNotReady is "NotReady": "Busy with
	// preconditioning the BMS. When done will move to status Ready."
	PreconditioningStatusEnumTypeNotReady PreconditioningStatusEnumType = "NotReady"
	// PreconditioningStatusEnumTypePreconditioning is "Preconditioning": "The
	// battery is not preconditioned and not able to directly react to given
	// setpoint."
	PreconditioningStatusEnumTypePreconditioning PreconditioningStatusEnumType = "Preconditioning"
)

// IsValid reports whether the value is one of the
// [PreconditioningStatusEnumType] values in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.79.
func (p PreconditioningStatusEnumType) IsValid() bool {
	switch p {
	case PreconditioningStatusEnumTypeUnknown,
		PreconditioningStatusEnumTypeReady,
		PreconditioningStatusEnumTypeNotReady,
		PreconditioningStatusEnumTypePreconditioning:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (p PreconditioningStatusEnumType) String() string {
	return string(p)
}

// ParsePreconditioningStatusEnumType returns the
// [PreconditioningStatusEnumType] whose value is exactly input, as spelled in
// OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.79. The match is
// case-sensitive and input is not trimmed. For example,
// ParsePreconditioningStatusEnumType("Unknown") returns
// PreconditioningStatusEnumTypeUnknown, but
// ParsePreconditioningStatusEnumType("unknown") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     PreconditioningStatusEnumType values of section 3.79.
func ParsePreconditioningStatusEnumType(
	input string,
) (PreconditioningStatusEnumType, error) {
	return parseEnum[PreconditioningStatusEnumType](
		input,
		"PreconditioningStatusEnumType",
		"Enumerations 3.79",
	)
}
