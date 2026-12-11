package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GetInstalledCertificateStatusEnumType("")

// GetInstalledCertificateStatusEnumType is the OCPP 2.1 enumeration
// GetInstalledCertificateStatusEnumType.
//
// Part 2 says that GetInstalledCertificateStatusEnumType is used by:
// getInstalledCertificateIds:GetInstalledCertificateIdsResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.48
// GetInstalledCertificateStatusEnumType.
type GetInstalledCertificateStatusEnumType string

// [GetInstalledCertificateStatusEnumType] values, as defined in OCPP 2.1
// Edition 2, Part 2, Enumerations, section 3.48.
const (
	// GetInstalledCertificateStatusEnumTypeAccepted is "Accepted": "Normal
	// successful completion (no errors)."
	GetInstalledCertificateStatusEnumTypeAccepted GetInstalledCertificateStatusEnumType = "Accepted"
	// GetInstalledCertificateStatusEnumTypeNotFound is "NotFound": "Requested
	// resource not found."
	GetInstalledCertificateStatusEnumTypeNotFound GetInstalledCertificateStatusEnumType = "NotFound"
)

// IsValid reports whether the value is one of the
// [GetInstalledCertificateStatusEnumType] values in OCPP 2.1 Edition 2, Part
// 2, Enumerations, section 3.48.
func (g GetInstalledCertificateStatusEnumType) IsValid() bool {
	switch g {
	case GetInstalledCertificateStatusEnumTypeAccepted,
		GetInstalledCertificateStatusEnumTypeNotFound:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (g GetInstalledCertificateStatusEnumType) String() string {
	return string(g)
}

// ParseGetInstalledCertificateStatusEnumType returns the
// [GetInstalledCertificateStatusEnumType] whose value is exactly input, as
// spelled in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.48. The match
// is case-sensitive and input is not trimmed. For example,
// ParseGetInstalledCertificateStatusEnumType("Accepted") returns
// GetInstalledCertificateStatusEnumTypeAccepted, but
// ParseGetInstalledCertificateStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     GetInstalledCertificateStatusEnumType values of section 3.48.
func ParseGetInstalledCertificateStatusEnumType(
	input string,
) (GetInstalledCertificateStatusEnumType, error) {
	return parseEnum[GetInstalledCertificateStatusEnumType](
		input,
		"GetInstalledCertificateStatusEnumType",
		"Enumerations 3.48",
	)
}
