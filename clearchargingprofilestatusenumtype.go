package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ClearChargingProfileStatusEnumType("")

// ClearChargingProfileStatusEnumType is the OCPP 2.1 enumeration
// ClearChargingProfileStatusEnumType: "Status returned in response to
// ClearChargingProfileRequest."
//
// Part 2 says that ClearChargingProfileStatusEnumType is used by:
// clearChargingProfile:ClearChargingProfileResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.20
// ClearChargingProfileStatusEnumType.
type ClearChargingProfileStatusEnumType string

// [ClearChargingProfileStatusEnumType] values, as defined in OCPP 2.1 Edition
// 2, Part 2, Enumerations, section 3.20.
const (
	// ClearChargingProfileStatusEnumTypeAccepted is "Accepted": "Request has
	// been accepted."
	ClearChargingProfileStatusEnumTypeAccepted ClearChargingProfileStatusEnumType = "Accepted"
	// ClearChargingProfileStatusEnumTypeUnknown is "Unknown": "No Charging
	// Profile(s) were found matching the request."
	ClearChargingProfileStatusEnumTypeUnknown ClearChargingProfileStatusEnumType = "Unknown"
)

// IsValid reports whether the value is one of the
// [ClearChargingProfileStatusEnumType] values in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.20.
func (c ClearChargingProfileStatusEnumType) IsValid() bool {
	switch c {
	case ClearChargingProfileStatusEnumTypeAccepted,
		ClearChargingProfileStatusEnumTypeUnknown:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ClearChargingProfileStatusEnumType) String() string {
	return string(c)
}

// ParseClearChargingProfileStatusEnumType returns the
// [ClearChargingProfileStatusEnumType] whose value is exactly input, as
// spelled in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.20. The match
// is case-sensitive and input is not trimmed. For example,
// ParseClearChargingProfileStatusEnumType("Accepted") returns
// ClearChargingProfileStatusEnumTypeAccepted, but
// ParseClearChargingProfileStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ClearChargingProfileStatusEnumType values of section 3.20.
func ParseClearChargingProfileStatusEnumType(
	input string,
) (ClearChargingProfileStatusEnumType, error) {
	return parseEnum[ClearChargingProfileStatusEnumType](
		input,
		"ClearChargingProfileStatusEnumType",
		"Enumerations 3.20",
	)
}
