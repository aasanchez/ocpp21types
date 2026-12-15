package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*FirmwareType)(nil)

// FirmwareTypeFields holds the validated fields of a [FirmwareType] (section
// 2.48). Build each field with its own constructor.
type FirmwareTypeFields struct {
	// Location is location, string[0..2000], 1..1. Spec: "Required. URI
	// defining the origin of the firmware."
	Location String2000
	// RetrieveDateTime is retrieveDateTime, dateTime, 1..1. Spec: "Required.
	// Date and time at which the firmware shall be retrieved."
	RetrieveDateTime DateTime
	// InstallDateTime is installDateTime, dateTime, 0..1. Spec: "Optional. Date
	// and time at which the firmware shall be installed." Set it to nil to
	// leave the field absent.
	InstallDateTime *DateTime
	// SigningCertificate is signingCertificate, string[0..5500], 0..1. Spec:
	// "Optional. Certificate with which the firmware was signed. PEM encoded
	// X.509 certificate." Set it to nil to leave the field absent.
	SigningCertificate *String5500
	// Signature is signature, string[0..800], 0..1. Spec: "Optional. Base64
	// encoded firmware signature." Set it to nil to leave the field absent.
	Signature *String800
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// FirmwareType is the OCPP 2.1 class FirmwareType: "Represents a copy of the
// firmware that can be loaded/updated on the Charging Station."
//
// Fields: location (string[0..2000], 1..1), retrieveDateTime (dateTime, 1..1),
// installDateTime (dateTime, 0..1), signingCertificate (string[0..5500],
// 0..1), signature (string[0..800], 0..1) and customData ([CustomDataType],
// 0..1).
//
// Section 2.48 states no rule beyond the field types, so every FirmwareType,
// including the zero value FirmwareType{}, is valid.
//
// Do not compare two FirmwareType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.48 FirmwareType.
type FirmwareType struct {
	location           String2000
	retrieveDateTime   DateTime
	installDateTime    *DateTime
	signingCertificate *String5500
	signature          *String800
	customData         *CustomDataType
}

// NewFirmwareType creates a new [FirmwareType] from validated fields (section
// 2.48). It cannot fail: section 2.48 states no rule beyond the field types,
// which the field constructors check.
func NewFirmwareType(fields FirmwareTypeFields) FirmwareType {
	return FirmwareType{
		location:           fields.Location,
		retrieveDateTime:   fields.RetrieveDateTime,
		installDateTime:    copyPointer(fields.InstallDateTime),
		signingCertificate: copyPointer(fields.SigningCertificate),
		signature:          copyPointer(fields.Signature),
		customData:         copyPointer(fields.CustomData),
	}
}

// Location returns location (section 2.48).
func (f FirmwareType) Location() String2000 {
	return f.location
}

// RetrieveDateTime returns retrieveDateTime (section 2.48).
func (f FirmwareType) RetrieveDateTime() DateTime {
	return f.retrieveDateTime
}

// InstallDateTime returns a copy of installDateTime (section 2.48), or nil if
// the field is absent.
func (f FirmwareType) InstallDateTime() *DateTime {
	return copyPointer(f.installDateTime)
}

// SigningCertificate returns a copy of signingCertificate (section 2.48), or
// nil if the field is absent.
func (f FirmwareType) SigningCertificate() *String5500 {
	return copyPointer(f.signingCertificate)
}

// Signature returns a copy of signature (section 2.48), or nil if the field is
// absent.
func (f FirmwareType) Signature() *String800 {
	return copyPointer(f.signature)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (f FirmwareType) CustomData() *CustomDataType {
	return copyPointer(f.customData)
}

// String returns a text form of the [FirmwareType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	FirmwareType{location: https://example.com/fw.bin,
//		retrieveDateTime: 2026-12-14T02:00:00Z}
//
// The format may change between releases; do not parse it.
func (f FirmwareType) String() string {
	text := newClassText("FirmwareType")
	text.add("location", f.location.String())
	text.add("retrieveDateTime", f.retrieveDateTime.String())
	addOptional(text, "installDateTime", f.installDateTime)
	addOptional(text, "signingCertificate", f.signingCertificate)
	addOptional(text, "signature", f.signature)
	addOptional(text, "customData", f.customData)

	return text.String()
}
