//go:build !functional && !integration

package ocpp21types

import "testing"

const (
	// testURL is a URL of a certificate status source.
	testURL = "http://ocsp.example"
	// sourceField is the spec name of the field source.
	sourceField = "source"
)

// statusRequestFields returns the fields of a
// CertificateStatusRequestInfoType with urls.
func statusRequestFields(
	t *testing.T,
	urls []String2000,
) CertificateStatusRequestInfoTypeFields {
	t.Helper()

	return CertificateStatusRequestInfoTypeFields{
		Source: CertificateStatusSourceEnumTypeOCSP,
		Urls:   urls,
		CertificateHashData: must[CertificateHashDataType](t)(
			NewCertificateHashDataType(
				testHashData(t, HashAlgorithmEnumTypeSHA256),
			),
		),
		CustomData: nil,
	}
}

func TestNewCertificateStatusRequestInfoType(t *testing.T) {
	t.Parallel()

	url := must[String2000](t)(NewString2000(testURL))
	urls := []String2000{url}

	info := must[CertificateStatusRequestInfoType](t)(
		NewCertificateStatusRequestInfoType(statusRequestFields(t, urls)),
	)

	urls[firstIndex] = String2000{}
	returned := info.Urls()
	returned[firstIndex] = String2000{}

	if info.Source() != CertificateStatusSourceEnumTypeOCSP ||
		len(info.Urls()) != oneItem || info.Urls()[firstIndex] != url ||
		info.CertificateHashData().String() != testHashDataText ||
		info.CustomData() != nil {
		t.Errorf(errAccessorsFmt, info)
	}

	wantString(t, info.String(),
		"CertificateStatusRequestInfoType{source: OCSP, urls: [1 item], "+
			"certificateHashData: "+testHashDataText+"}")
}

func TestNewCertificateStatusRequestInfoType_Empty(t *testing.T) {
	t.Parallel()

	_, err := NewCertificateStatusRequestInfoType(
		CertificateStatusRequestInfoTypeFields{
			Source:              "",
			Urls:                nil,
			CertificateHashData: CertificateHashDataType{},
			CustomData:          nil,
		},
	)
	requireFieldErrors(t, err, ErrEmptyValue,
		sourceField, urlsField, "certificateHashData.hashAlgorithm")
}

func TestNewCertificateStatusRequestInfoType_Invalid(t *testing.T) {
	t.Parallel()

	url := must[String2000](t)(NewString2000(testURL))
	fields := statusRequestFields(t,
		[]String2000{url, url, url, url, url, url})
	fields.Source = testUnknownValue

	_, err := NewCertificateStatusRequestInfoType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, sourceField, urlsField)

	fields.Source = CertificateStatusSourceEnumTypeCRL
	_, err = NewCertificateStatusRequestInfoType(fields)
	requireValidationError(t, err, ValidationError{
		Field:   urlsField,
		Type:    "string[0..2000]",
		Value:   "6 items",
		Rule:    urlsRule,
		Section: "Datatypes 2.11",
		Err:     ErrInvalidValue,
	})
}

// certificateStatusFields returns the fields of a CertificateStatusType
// with status.
func certificateStatusFields(
	t *testing.T,
	status CertificateStatusEnumType,
) CertificateStatusTypeFields {
	t.Helper()

	return CertificateStatusTypeFields{
		Source:     CertificateStatusSourceEnumTypeCRL,
		Status:     status,
		NextUpdate: must[DateTime](t)(NewDateTime("2026-12-12T00:00:00Z")),
		CertificateHashData: must[CertificateHashDataType](t)(
			NewCertificateHashDataType(
				testHashData(t, HashAlgorithmEnumTypeSHA256),
			),
		),
		CustomData: nil,
	}
}

func TestNewCertificateStatusType(t *testing.T) {
	t.Parallel()

	fields := certificateStatusFields(t, CertificateStatusEnumTypeGood)
	status := must[CertificateStatusType](t)(NewCertificateStatusType(fields))

	if status.Source() != CertificateStatusSourceEnumTypeCRL ||
		status.Status() != CertificateStatusEnumTypeGood ||
		status.NextUpdate() != fields.NextUpdate ||
		status.CertificateHashData().String() != testHashDataText ||
		status.CustomData() != nil {
		t.Errorf(errAccessorsFmt, status)
	}

	wantString(t, status.String(),
		"CertificateStatusType{source: CRL, status: Good, "+
			"nextUpdate: 2026-12-12T00:00:00Z, certificateHashData: "+
			testHashDataText+"}")
}

func TestNewCertificateStatusType_Errors(t *testing.T) {
	t.Parallel()

	_, err := NewCertificateStatusType(CertificateStatusTypeFields{
		Source:              "",
		Status:              "",
		NextUpdate:          DateTime{},
		CertificateHashData: CertificateHashDataType{},
		CustomData:          nil,
	})
	requireFieldErrors(t, err, ErrEmptyValue,
		sourceField, "status", "certificateHashData.hashAlgorithm")

	fields := certificateStatusFields(t, testUnknownValue)
	fields.Source = testUnknownValue

	_, err = NewCertificateStatusType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, sourceField, "status")
}
