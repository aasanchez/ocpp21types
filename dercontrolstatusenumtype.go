package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DERControlStatusEnumType("")

// DERControlStatusEnumType is the OCPP 2.1 enumeration
// DERControlStatusEnumType.
//
// Part 2 says that DERControlStatusEnumType is used by:
// setDERControl:SetDERControlResponse, getDERControl:GetDERControlResponse,
// clearDERControl:ClearDERControlResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.34
// DERControlStatusEnumType.
type DERControlStatusEnumType string

// [DERControlStatusEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.34.
const (
	// DERControlStatusEnumTypeAccepted is "Accepted": "Operation successful"
	DERControlStatusEnumTypeAccepted DERControlStatusEnumType = "Accepted"
	// DERControlStatusEnumTypeRejected is "Rejected": "Operation failed"
	DERControlStatusEnumTypeRejected DERControlStatusEnumType = "Rejected"
	// DERControlStatusEnumTypeNotSupported is "NotSupported": "Type of DER
	// setting or curve is not supported"
	DERControlStatusEnumTypeNotSupported DERControlStatusEnumType = "NotSupported"
	// DERControlStatusEnumTypeNotFound is "NotFound": "Type or Id in clear/get
	// request was not found"
	DERControlStatusEnumTypeNotFound DERControlStatusEnumType = "NotFound"
)

// IsValid reports whether the value is one of the [DERControlStatusEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.34.
func (d DERControlStatusEnumType) IsValid() bool {
	switch d {
	case DERControlStatusEnumTypeAccepted,
		DERControlStatusEnumTypeRejected,
		DERControlStatusEnumTypeNotSupported,
		DERControlStatusEnumTypeNotFound:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (d DERControlStatusEnumType) String() string {
	return string(d)
}

// ParseDERControlStatusEnumType returns the [DERControlStatusEnumType] whose
// value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.34. The match is case-sensitive and input is not
// trimmed. For example, ParseDERControlStatusEnumType("Accepted") returns
// DERControlStatusEnumTypeAccepted, but
// ParseDERControlStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     DERControlStatusEnumType values of section 3.34.
func ParseDERControlStatusEnumType(
	input string,
) (DERControlStatusEnumType, error) {
	return parseEnum[DERControlStatusEnumType](
		input,
		"DERControlStatusEnumType",
		"Enumerations 3.34",
	)
}
