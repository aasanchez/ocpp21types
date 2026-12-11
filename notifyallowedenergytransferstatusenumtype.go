package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = NotifyAllowedEnergyTransferStatusEnumType("")

// NotifyAllowedEnergyTransferStatusEnumType is the OCPP 2.1 enumeration
// NotifyAllowedEnergyTransferStatusEnumType: "(2.1) Status result of a
// NotifyAllowedEnergyTransferRequest"
//
// Part 2 says that NotifyAllowedEnergyTransferStatusEnumType is used by:
// notifyAllowedEnergyTransfer:NotifyAllowedEnergyTransferResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.69
// NotifyAllowedEnergyTransferStatusEnumType.
type NotifyAllowedEnergyTransferStatusEnumType string

// [NotifyAllowedEnergyTransferStatusEnumType] values, as defined in OCPP 2.1
// Edition 2, Part 2, Enumerations, section 3.69.
const (
	// NotifyAllowedEnergyTransferStatusEnumTypeAccepted is "Accepted":
	// "Request has been accepted."
	NotifyAllowedEnergyTransferStatusEnumTypeAccepted NotifyAllowedEnergyTransferStatusEnumType = "Accepted"
	// NotifyAllowedEnergyTransferStatusEnumTypeRejected is "Rejected":
	// "Request has been rejected. Should not occur, unless there are some
	// technical problems."
	NotifyAllowedEnergyTransferStatusEnumTypeRejected NotifyAllowedEnergyTransferStatusEnumType = "Rejected"
)

// IsValid reports whether the value is one of the
// [NotifyAllowedEnergyTransferStatusEnumType] values in OCPP 2.1 Edition 2,
// Part 2, Enumerations, section 3.69.
func (n NotifyAllowedEnergyTransferStatusEnumType) IsValid() bool {
	switch n {
	case NotifyAllowedEnergyTransferStatusEnumTypeAccepted,
		NotifyAllowedEnergyTransferStatusEnumTypeRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (n NotifyAllowedEnergyTransferStatusEnumType) String() string {
	return string(n)
}

// ParseNotifyAllowedEnergyTransferStatusEnumType returns the
// [NotifyAllowedEnergyTransferStatusEnumType] whose value is exactly input, as
// spelled in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.69. The match
// is case-sensitive and input is not trimmed. For example,
// ParseNotifyAllowedEnergyTransferStatusEnumType("Accepted") returns
// NotifyAllowedEnergyTransferStatusEnumTypeAccepted, but
// ParseNotifyAllowedEnergyTransferStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     NotifyAllowedEnergyTransferStatusEnumType values of section 3.69.
func ParseNotifyAllowedEnergyTransferStatusEnumType(
	input string,
) (NotifyAllowedEnergyTransferStatusEnumType, error) {
	return parseEnum[NotifyAllowedEnergyTransferStatusEnumType](
		input,
		"NotifyAllowedEnergyTransferStatusEnumType",
		"Enumerations 3.69",
	)
}
