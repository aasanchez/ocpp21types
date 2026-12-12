package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CertificateStatusRequestInfoType)(nil)

const (
	// certificateStatusRequestInfoSection is the section of Part 2 that
	// defines CertificateStatusRequestInfoType.
	certificateStatusRequestInfoSection = "Datatypes 2.11"
	// certificateStatusSourceSection is the section of
	// CertificateStatusSourceEnumType.
	certificateStatusSourceSection = "Enumerations 3.12"
	// certificateStatusSourceType is the spec name of
	// CertificateStatusSourceEnumType.
	certificateStatusSourceType = "CertificateStatusSourceEnumType"
	// certificateStatusSourceRule is the description of source in sections
	// 2.11 and 2.12.
	certificateStatusSourceRule = "Required. Source of status: OCSP, CRL"
	// urlsField is the spec name of the field urls.
	urlsField = "urls"
	// urlsType is the field type of urls.
	urlsType = "string[0..2000]"
	// urlsRule is the description of urls in section 2.11, with its
	// cardinality.
	urlsRule = "Required. URL(s) of source. [cardinality 1..5]"
	// maxURLs is the most items urls can hold (cardinality 1..5).
	maxURLs = 5
)

// CertificateStatusRequestInfoTypeFields holds the validated fields of a
// [CertificateStatusRequestInfoType] (section 2.11). Build each field with
// its own constructor; [NewCertificateStatusRequestInfoType] checks them.
type CertificateStatusRequestInfoTypeFields struct {
	// Source is source, [CertificateStatusSourceEnumType], 1..1 (section
	// 3.12). Spec: "Required. Source of status: OCSP, CRL"
	Source CertificateStatusSourceEnumType
	// Urls is urls, string[0..2000], 1..5. Spec: "Required. URL(s) of
	// source."
	Urls []String2000
	// CertificateHashData is certificateHashData,
	// [CertificateHashDataType], 1..1 (section 2.10). Spec: "Required. Hash
	// data of certificate."
	CertificateHashData CertificateHashDataType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// CertificateStatusRequestInfoType is the OCPP 2.1 class
// CertificateStatusRequestInfoType: "Data necessary to request the
// revocation status of a certificate."
//
// Fields: source ([CertificateStatusSourceEnumType], 1..1), urls
// (string[0..2000], 1..5), certificateHashData ([CertificateHashDataType],
// 1..1) and customData ([CustomDataType], 0..1).
//
// The zero value CertificateStatusRequestInfoType{} is not valid: it has no
// source and no urls, and its certificateHashData has no hashAlgorithm.
//
// Not checked, because section 2.11 states no rule for it: the form of
// each URL.
//
// CertificateStatusRequestInfoType holds a list (urls), so == does not
// compile for it. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.11
// CertificateStatusRequestInfoType.
type CertificateStatusRequestInfoType struct {
	source              CertificateStatusSourceEnumType
	urls                []String2000
	certificateHashData CertificateHashDataType
	customData          *CustomDataType
}

// NewCertificateStatusRequestInfoType creates a new
// [CertificateStatusRequestInfoType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Source is "Required" and is a [CertificateStatusSourceEnumType] value
//     (sections 2.11 and 3.12). An empty value wraps [ErrEmptyValue]; any
//     other value wraps [ErrInvalidValue].
//   - Urls has 1 to 5 items (section 2.11, cardinality 1..5). An empty list
//     wraps ErrEmptyValue; more than 5 items wrap ErrInvalidValue.
//   - CertificateHashData meets the rules of [CertificateHashDataType].
//     The zero value CertificateHashDataType{} does not. The Field of the
//     error is "certificateHashData.hashAlgorithm".
func NewCertificateStatusRequestInfoType(
	fields CertificateStatusRequestInfoTypeFields,
) (CertificateStatusRequestInfoType, error) {
	info := CertificateStatusRequestInfoType{
		source:              fields.Source,
		urls:                cloneList(fields.Urls),
		certificateHashData: fields.CertificateHashData,
		customData:          copyPointer(fields.CustomData),
	}

	err := info.validate()
	if err != nil {
		return CertificateStatusRequestInfoType{}, err
	}

	return info, nil
}

// Source returns source (section 2.11).
func (c CertificateStatusRequestInfoType) Source() CertificateStatusSourceEnumType {
	return c.source
}

// Urls returns a copy of urls (section 2.11). A change to the returned
// slice does not change the [CertificateStatusRequestInfoType].
func (c CertificateStatusRequestInfoType) Urls() []String2000 {
	return slices.Clone(c.urls)
}

// CertificateHashData returns certificateHashData (section 2.11).
func (c CertificateStatusRequestInfoType) CertificateHashData() CertificateHashDataType {
	return c.certificateHashData
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c CertificateStatusRequestInfoType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [CertificateStatusRequestInfoType] for
// debugging. It lists each field that is set, in spec order, under its
// spec field name, and a list only by its length. For example:
//
//	CertificateStatusRequestInfoType{source: OCSP, urls: [1 item],
//		certificateHashData: CertificateHashDataType{hashAlgorithm: SHA256,
//		issuerNameHash: 9f86d0, issuerKeyHash: 60303a, serialNumber: 1A2B}}
//
// The format may change between releases; do not parse it.
func (c CertificateStatusRequestInfoType) String() string {
	text := newClassText("CertificateStatusRequestInfoType")
	text.add("source", c.source.String())
	text.list(urlsField, len(c.urls))
	text.add("certificateHashData", c.certificateHashData.String())
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [CertificateStatusRequestInfoType] meets
// the rules of section 2.11 and of the sections of its fields. It returns
// nil for every value from [NewCertificateStatusRequestInfoType]. validate
// never panics.
func (c CertificateStatusRequestInfoType) validate() error {
	return errors.Join(
		requiredEnum(
			"source",
			certificateStatusSourceType,
			c.source,
			certificateStatusSourceRule,
			certificateStatusRequestInfoSection,
			certificateStatusSourceSection,
		),
		c.checkURLCount(),
		inField("certificateHashData", c.certificateHashData.validate()),
	)
}

// checkURLCount reports whether urls has 1 to 5 items (cardinality 1..5).
func (c CertificateStatusRequestInfoType) checkURLCount() error {
	count := len(c.urls)
	if count == noLength {
		return emptyValue(
			urlsField,
			urlsType,
			urlsRule,
			certificateStatusRequestInfoSection,
		)
	}

	return maxItems(
		urlsField,
		urlsType,
		urlsRule,
		certificateStatusRequestInfoSection,
		count,
		maxURLs,
	)
}
