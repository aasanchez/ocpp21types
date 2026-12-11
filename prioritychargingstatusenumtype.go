package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = PriorityChargingStatusEnumType("")

// PriorityChargingStatusEnumType is the OCPP 2.1 enumeration
// PriorityChargingStatusEnumType: "(2.1) Status of a
// UsePriorityChargingRequest"
//
// Part 2 says that PriorityChargingStatusEnumType is used by:
// usePriorityCharging:UsePriorityChargingResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.80
// PriorityChargingStatusEnumType.
type PriorityChargingStatusEnumType string

// [PriorityChargingStatusEnumType] values, as defined in OCPP 2.1 Edition 2,
// Part 2, Enumerations, section 3.80.
const (
	// PriorityChargingStatusEnumTypeAccepted is "Accepted": "Request has been
	// accepted."
	PriorityChargingStatusEnumTypeAccepted PriorityChargingStatusEnumType = "Accepted"
	// PriorityChargingStatusEnumTypeRejected is "Rejected": "Request has been
	// rejected."
	PriorityChargingStatusEnumTypeRejected PriorityChargingStatusEnumType = "Rejected"
	// PriorityChargingStatusEnumTypeNoProfile is "NoProfile": "No priority
	// charging profile present."
	PriorityChargingStatusEnumTypeNoProfile PriorityChargingStatusEnumType = "NoProfile"
)

// IsValid reports whether the value is one of the
// [PriorityChargingStatusEnumType] values in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.80.
func (p PriorityChargingStatusEnumType) IsValid() bool {
	switch p {
	case PriorityChargingStatusEnumTypeAccepted,
		PriorityChargingStatusEnumTypeRejected,
		PriorityChargingStatusEnumTypeNoProfile:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (p PriorityChargingStatusEnumType) String() string {
	return string(p)
}

// ParsePriorityChargingStatusEnumType returns the
// [PriorityChargingStatusEnumType] whose value is exactly input, as spelled in
// OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.80. The match is
// case-sensitive and input is not trimmed. For example,
// ParsePriorityChargingStatusEnumType("Accepted") returns
// PriorityChargingStatusEnumTypeAccepted, but
// ParsePriorityChargingStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     PriorityChargingStatusEnumType values of section 3.80.
func ParsePriorityChargingStatusEnumType(
	input string,
) (PriorityChargingStatusEnumType, error) {
	return parseEnum[PriorityChargingStatusEnumType](
		input,
		"PriorityChargingStatusEnumType",
		"Enumerations 3.80",
	)
}
