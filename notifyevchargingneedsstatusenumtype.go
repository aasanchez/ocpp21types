package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = NotifyEVChargingNeedsStatusEnumType("")

// NotifyEVChargingNeedsStatusEnumType is the OCPP 2.1 enumeration
// NotifyEVChargingNeedsStatusEnumType.
//
// Part 2 says that NotifyEVChargingNeedsStatusEnumType is used by:
// notifyEVChargingNeeds:NotifyEVChargingNeedsResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.70
// NotifyEVChargingNeedsStatusEnumType.
type NotifyEVChargingNeedsStatusEnumType string

// [NotifyEVChargingNeedsStatusEnumType] values, as defined in OCPP 2.1 Edition
// 2, Part 2, Enumerations, section 3.70.
const (
	// NotifyEVChargingNeedsStatusEnumTypeAccepted is "Accepted": "A schedule
	// will be provided momentarily."
	NotifyEVChargingNeedsStatusEnumTypeAccepted NotifyEVChargingNeedsStatusEnumType = "Accepted"
	// NotifyEVChargingNeedsStatusEnumTypeRejected is "Rejected": "(2.1)
	// Service not available. No charging profile can be provided. For an ISO
	// 15118-20 session this is used to convey that the requested energy
	// transfer type is not possible."
	NotifyEVChargingNeedsStatusEnumTypeRejected NotifyEVChargingNeedsStatusEnumType = "Rejected"
	// NotifyEVChargingNeedsStatusEnumTypeProcessing is "Processing": "The CSMS
	// is gathering information to provide a schedule."
	NotifyEVChargingNeedsStatusEnumTypeProcessing NotifyEVChargingNeedsStatusEnumType = "Processing"
	// NotifyEVChargingNeedsStatusEnumTypeNoChargingProfile is
	// "NoChargingProfile": "(2.1) CSMS will not provide a charging profile at
	// this time. CS should not wait for it. For an ISO 15118-20 session this
	// value is used instead of Rejected to differentiate between the situation
	// where no charging profile is available (NoChargingProfile) and requested
	// energy transfer type is not available (Rejected)."
	NotifyEVChargingNeedsStatusEnumTypeNoChargingProfile NotifyEVChargingNeedsStatusEnumType = "NoChargingProfile"
)

// IsValid reports whether the value is one of the
// [NotifyEVChargingNeedsStatusEnumType] values in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.70.
func (n NotifyEVChargingNeedsStatusEnumType) IsValid() bool {
	switch n {
	case NotifyEVChargingNeedsStatusEnumTypeAccepted,
		NotifyEVChargingNeedsStatusEnumTypeRejected,
		NotifyEVChargingNeedsStatusEnumTypeProcessing,
		NotifyEVChargingNeedsStatusEnumTypeNoChargingProfile:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (n NotifyEVChargingNeedsStatusEnumType) String() string {
	return string(n)
}

// ParseNotifyEVChargingNeedsStatusEnumType returns the
// [NotifyEVChargingNeedsStatusEnumType] whose value is exactly input, as
// spelled in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.70. The match
// is case-sensitive and input is not trimmed. For example,
// ParseNotifyEVChargingNeedsStatusEnumType("Accepted") returns
// NotifyEVChargingNeedsStatusEnumTypeAccepted, but
// ParseNotifyEVChargingNeedsStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     NotifyEVChargingNeedsStatusEnumType values of section 3.70.
func ParseNotifyEVChargingNeedsStatusEnumType(
	input string,
) (NotifyEVChargingNeedsStatusEnumType, error) {
	return parseEnum[NotifyEVChargingNeedsStatusEnumType](
		input,
		"NotifyEVChargingNeedsStatusEnumType",
		"Enumerations 3.70",
	)
}
