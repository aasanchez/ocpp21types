package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = CertificateSigningUseEnumType("")

// CertificateSigningUseEnumType is the OCPP 2.1 enumeration
// CertificateSigningUseEnumType.
//
// Part 2 says that CertificateSigningUseEnumType is used by:
// signCertificate:SignCertificateRequest,
// certificateSigned:CertificateSignedRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.10
// CertificateSigningUseEnumType.
type CertificateSigningUseEnumType string

// [CertificateSigningUseEnumType] values, as defined in OCPP 2.1 Edition 2,
// Part 2, Enumerations, section 3.10.
const (
	// CertificateSigningUseEnumTypeChargingStationCertificate is
	// "ChargingStationCertificate": "Client side certificate used by the
	// Charging Station to connect the the CSMS."
	CertificateSigningUseEnumTypeChargingStationCertificate CertificateSigningUseEnumType = "ChargingStationCertificate"
	// CertificateSigningUseEnumTypeV2GCertificate is "V2GCertificate": "Use
	// for certificate for ISO 15118-2 connections. This means that the
	// certificate should be derived from the V2G root."
	CertificateSigningUseEnumTypeV2GCertificate CertificateSigningUseEnumType = "V2GCertificate"
	// CertificateSigningUseEnumTypeV2G20Certificate is "V2G20Certificate":
	// "(2.1) Use for certificate for ISO 15118-20 connections. This means that
	// the certificate should be derived from the V2G root."
	CertificateSigningUseEnumTypeV2G20Certificate CertificateSigningUseEnumType = "V2G20Certificate"
)

// IsValid reports whether the value is one of the
// [CertificateSigningUseEnumType] values in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.10.
func (c CertificateSigningUseEnumType) IsValid() bool {
	switch c {
	case CertificateSigningUseEnumTypeChargingStationCertificate,
		CertificateSigningUseEnumTypeV2GCertificate,
		CertificateSigningUseEnumTypeV2G20Certificate:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c CertificateSigningUseEnumType) String() string {
	return string(c)
}

// ParseCertificateSigningUseEnumType returns the
// [CertificateSigningUseEnumType] whose value is exactly input, as spelled in
// OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.10. The match is
// case-sensitive and input is not trimmed. For example,
// ParseCertificateSigningUseEnumType("ChargingStationCertificate") returns
// CertificateSigningUseEnumTypeChargingStationCertificate, but
// ParseCertificateSigningUseEnumType("chargingstationcertificate") returns an
// error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     CertificateSigningUseEnumType values of section 3.10.
func ParseCertificateSigningUseEnumType(
	input string,
) (CertificateSigningUseEnumType, error) {
	return parseEnum[CertificateSigningUseEnumType](
		input,
		"CertificateSigningUseEnumType",
		"Enumerations 3.10",
	)
}
