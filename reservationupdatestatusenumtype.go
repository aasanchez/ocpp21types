package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ReservationUpdateStatusEnumType("")

// ReservationUpdateStatusEnumType is the OCPP 2.1 enumeration
// ReservationUpdateStatusEnumType.
//
// Part 2 says that ReservationUpdateStatusEnumType is used by:
// reservationStatusUpdate:ReservationStatusUpdateRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.88
// ReservationUpdateStatusEnumType.
type ReservationUpdateStatusEnumType string

// [ReservationUpdateStatusEnumType] values, as defined in OCPP 2.1 Edition 2,
// Part 2, Enumerations, section 3.88.
const (
	// ReservationUpdateStatusEnumTypeExpired is "Expired": "The reservation is
	// expired."
	ReservationUpdateStatusEnumTypeExpired ReservationUpdateStatusEnumType = "Expired"
	// ReservationUpdateStatusEnumTypeRemoved is "Removed": "The reservation is
	// removed."
	ReservationUpdateStatusEnumTypeRemoved ReservationUpdateStatusEnumType = "Removed"
	// ReservationUpdateStatusEnumTypeNoTransaction is "NoTransaction": "(2.1)
	// The reservation was used, but no transaction was started."
	ReservationUpdateStatusEnumTypeNoTransaction ReservationUpdateStatusEnumType = "NoTransaction"
)

// IsValid reports whether the value is one of the
// [ReservationUpdateStatusEnumType] values in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.88.
func (r ReservationUpdateStatusEnumType) IsValid() bool {
	switch r {
	case ReservationUpdateStatusEnumTypeExpired,
		ReservationUpdateStatusEnumTypeRemoved,
		ReservationUpdateStatusEnumTypeNoTransaction:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r ReservationUpdateStatusEnumType) String() string {
	return string(r)
}

// ParseReservationUpdateStatusEnumType returns the
// [ReservationUpdateStatusEnumType] whose value is exactly input, as spelled
// in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.88. The match is
// case-sensitive and input is not trimmed. For example,
// ParseReservationUpdateStatusEnumType("Expired") returns
// ReservationUpdateStatusEnumTypeExpired, but
// ParseReservationUpdateStatusEnumType("expired") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ReservationUpdateStatusEnumType values of section 3.88.
func ParseReservationUpdateStatusEnumType(
	input string,
) (ReservationUpdateStatusEnumType, error) {
	return parseEnum[ReservationUpdateStatusEnumType](
		input,
		"ReservationUpdateStatusEnumType",
		"Enumerations 3.88",
	)
}
