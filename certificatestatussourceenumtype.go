package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CertificateStatusSourceEnumType("")

// CertificateStatusSourceEnumType is the OCPP 2.1 enumeration
// CertificateStatusSourceEnumType: "Source of certificate status, OCSP or
// CRL."
//
// Part 2 says that CertificateStatusSourceEnumType is used by:
// Common:CertificateStatusRequestInfoType, Common:CertificateStatusType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.12
// CertificateStatusSourceEnumType.
type CertificateStatusSourceEnumType string

// [CertificateStatusSourceEnumType] values, as defined in OCPP 2.1 Edition 2,
// Part 2, Enumerations, section 3.12.
const (
	// CertificateStatusSourceEnumTypeCRL is "CRL": "Checked in a certificate
	// revocation list."
	CertificateStatusSourceEnumTypeCRL CertificateStatusSourceEnumType = "CRL"
	// CertificateStatusSourceEnumTypeOCSP is "OCSP": "Checked via OCSP
	// request."
	CertificateStatusSourceEnumTypeOCSP CertificateStatusSourceEnumType = "OCSP"
)

// IsValid reports whether the value is one of the
// [CertificateStatusSourceEnumType] values in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.12.
func (c CertificateStatusSourceEnumType) IsValid() bool {
	switch c {
	case CertificateStatusSourceEnumTypeCRL,
		CertificateStatusSourceEnumTypeOCSP:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CertificateStatusSourceEnumType) String() string {
	return string(c)
}

// ParseCertificateStatusSourceEnumType returns the
// [CertificateStatusSourceEnumType] whose value is exactly input, as spelled
// in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.12. The match is
// case-sensitive and input is not trimmed. For example,
// ParseCertificateStatusSourceEnumType("CRL") returns
// CertificateStatusSourceEnumTypeCRL, but
// ParseCertificateStatusSourceEnumType("crl") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CertificateStatusSourceEnumType values of section 3.12.
func ParseCertificateStatusSourceEnumType(
	input string,
) (CertificateStatusSourceEnumType, error) {
	return parseEnum[CertificateStatusSourceEnumType](
		input,
		"CertificateStatusSourceEnumType",
		"Enumerations 3.12",
	)
}
