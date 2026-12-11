package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CertificateStatusEnumType("")

// CertificateStatusEnumType is the OCPP 2.1 enumeration
// CertificateStatusEnumType: "OCSP or CRL status of certificate."
//
// Part 2 says that CertificateStatusEnumType is used by:
// Common:CertificateStatusType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.11
// CertificateStatusEnumType.
type CertificateStatusEnumType string

// [CertificateStatusEnumType] values, as defined in OCPP 2.1 Edition 2, Part
// 2, Enumerations, section 3.11.
const (
	// CertificateStatusEnumTypeGood is "Good": "Certificate has not been
	// revoked."
	CertificateStatusEnumTypeGood CertificateStatusEnumType = "Good"
	// CertificateStatusEnumTypeRevoked is "Revoked": "Certificate has been
	// revoked."
	CertificateStatusEnumTypeRevoked CertificateStatusEnumType = "Revoked"
	// CertificateStatusEnumTypeUnknown is "Unknown": "Certificate is unknown."
	CertificateStatusEnumTypeUnknown CertificateStatusEnumType = "Unknown"
	// CertificateStatusEnumTypeFailed is "Failed": "The request to OCSP
	// responder or CRL distribution point failed."
	CertificateStatusEnumTypeFailed CertificateStatusEnumType = "Failed"
)

// IsValid reports whether the value is one of the [CertificateStatusEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.11.
func (c CertificateStatusEnumType) IsValid() bool {
	switch c {
	case CertificateStatusEnumTypeGood,
		CertificateStatusEnumTypeRevoked,
		CertificateStatusEnumTypeUnknown,
		CertificateStatusEnumTypeFailed:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CertificateStatusEnumType) String() string {
	return string(c)
}

// ParseCertificateStatusEnumType returns the [CertificateStatusEnumType] whose
// value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.11. The match is case-sensitive and input is not
// trimmed. For example, ParseCertificateStatusEnumType("Good") returns
// CertificateStatusEnumTypeGood, but ParseCertificateStatusEnumType("good")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CertificateStatusEnumType values of section 3.11.
func ParseCertificateStatusEnumType(
	input string,
) (CertificateStatusEnumType, error) {
	return parseEnum[CertificateStatusEnumType](
		input,
		"CertificateStatusEnumType",
		"Enumerations 3.11",
	)
}
