package ocpp21types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CertificateStatusType)(nil)

const (
	// certificateStatusSection is the section of Part 2 that defines
	// CertificateStatusType.
	certificateStatusSection = "Datatypes 2.12"
	// certificateStatusEnumSection is the section of
	// CertificateStatusEnumType.
	certificateStatusEnumSection = "Enumerations 3.11"
	// certificateStatusEnumType is the spec name of
	// CertificateStatusEnumType.
	certificateStatusEnumType = "CertificateStatusEnumType"
	// certificateStatusRule is the description of status in section 2.12.
	certificateStatusRule = "Required. Status of certificate: good, " +
		"revoked or unknown."
)

// CertificateStatusTypeFields holds the validated fields of a
// [CertificateStatusType] (section 2.12). Build each field with its own
// constructor; [NewCertificateStatusType] checks them.
type CertificateStatusTypeFields struct {
	// Source is source, [CertificateStatusSourceEnumType], 1..1 (section
	// 3.12). Spec: "Required. Source of status: OCSP, CRL"
	Source CertificateStatusSourceEnumType
	// Status is status, [CertificateStatusEnumType], 1..1 (section 3.11).
	// Spec: "Required. Status of certificate: good, revoked or unknown."
	Status CertificateStatusEnumType
	// NextUpdate is nextUpdate, dateTime, 1..1. Spec: "Required."
	NextUpdate DateTime
	// CertificateHashData is certificateHashData,
	// [CertificateHashDataType], 1..1 (section 2.10). Spec: "Required. Hash
	// data of the certificate."
	CertificateHashData CertificateHashDataType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// CertificateStatusType is the OCPP 2.1 class CertificateStatusType:
// "Revocation status of certificate"
//
// Fields: source ([CertificateStatusSourceEnumType], 1..1), status
// ([CertificateStatusEnumType], 1..1), nextUpdate (dateTime, 1..1),
// certificateHashData ([CertificateHashDataType], 1..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value CertificateStatusType{} is not valid: it has no source
// and no status, and its certificateHashData has no hashAlgorithm.
//
// Do not compare two CertificateStatusType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.12
// CertificateStatusType.
type CertificateStatusType struct {
	source              CertificateStatusSourceEnumType
	status              CertificateStatusEnumType
	nextUpdate          DateTime
	certificateHashData CertificateHashDataType
	customData          *CustomDataType
}

// NewCertificateStatusType creates a new [CertificateStatusType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Source is "Required" and is a [CertificateStatusSourceEnumType] value
//     (sections 2.12 and 3.12). An empty value wraps [ErrEmptyValue]; any
//     other value wraps [ErrInvalidValue].
//   - Status is "Required" and is a [CertificateStatusEnumType] value
//     (sections 2.12 and 3.11), with the same errors.
//   - CertificateHashData meets the rules of [CertificateHashDataType].
//     The zero value CertificateHashDataType{} does not. The Field of the
//     error is "certificateHashData.hashAlgorithm".
func NewCertificateStatusType(
	fields CertificateStatusTypeFields,
) (CertificateStatusType, error) {
	status := CertificateStatusType{
		source:              fields.Source,
		status:              fields.Status,
		nextUpdate:          fields.NextUpdate,
		certificateHashData: fields.CertificateHashData,
		customData:          copyPointer(fields.CustomData),
	}

	err := status.validate()
	if err != nil {
		return CertificateStatusType{}, err
	}

	return status, nil
}

// Source returns source (section 2.12).
func (c CertificateStatusType) Source() CertificateStatusSourceEnumType {
	return c.source
}

// Status returns status (section 2.12).
func (c CertificateStatusType) Status() CertificateStatusEnumType {
	return c.status
}

// NextUpdate returns nextUpdate (section 2.12).
func (c CertificateStatusType) NextUpdate() DateTime {
	return c.nextUpdate
}

// CertificateHashData returns certificateHashData (section 2.12).
func (c CertificateStatusType) CertificateHashData() CertificateHashDataType {
	return c.certificateHashData
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c CertificateStatusType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [CertificateStatusType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name. For example:
//
//	CertificateStatusType{source: OCSP, status: Good,
//		nextUpdate: 2026-12-12T00:00:00Z,
//		certificateHashData: CertificateHashDataType{hashAlgorithm: SHA256,
//		issuerNameHash: 9f86d0, issuerKeyHash: 60303a, serialNumber: 1A2B}}
//
// The format may change between releases; do not parse it.
func (c CertificateStatusType) String() string {
	text := newClassText("CertificateStatusType")
	text.add("source", c.source.String())
	text.add("status", c.status.String())
	text.add("nextUpdate", c.nextUpdate.String())
	text.add("certificateHashData", c.certificateHashData.String())
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [CertificateStatusType] meets the rules of
// section 2.12 and of the sections of its fields. It returns nil for every
// value from [NewCertificateStatusType]. validate never panics.
func (c CertificateStatusType) validate() error {
	return errors.Join(
		requiredEnum(
			"source",
			certificateStatusSourceType,
			c.source,
			certificateStatusSourceRule,
			certificateStatusSection,
			certificateStatusSourceSection,
		),
		requiredEnum(
			"status",
			certificateStatusEnumType,
			c.status,
			certificateStatusRule,
			certificateStatusSection,
			certificateStatusEnumSection,
		),
		inField("certificateHashData", c.certificateHashData.validate()),
	)
}
