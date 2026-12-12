//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*AdditionalInfoType)(nil)

// AdditionalInfoTypeFields holds the validated fields of an
// [AdditionalInfoType] (section 2.3). Build each field with its own
// constructor; [NewAdditionalInfoType] copies them.
type AdditionalInfoTypeFields struct {
	// AdditionalIdToken is additionalIdToken, identifierString[0..255],
	// 1..1. Spec: "Required. (2.1) This field specifies the additional
	// IdToken."
	AdditionalIdToken IdentifierString255
	// Type is type, string[0..50], 1..1. Spec: "Required. additionalInfo
	// can be used to send extra information to CSMS in addition to the
	// regular authorization with IdToken. AdditionalInfo contains one or
	// more custom types, which need to be agreed upon by all parties
	// involved. When the type is not supported, the CSMS/Charging Station
	// MAY ignore the additionalInfo."
	Type String50
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// AdditionalInfoType is the OCPP 2.1 class AdditionalInfoType: "Contains a
// case insensitive identifier to use for the authorization and the type of
// authorization to support multiple forms of identifiers."
//
// Fields: additionalIdToken (identifierString[0..255], 1..1), type
// (string[0..50], 1..1) and customData ([CustomDataType], 0..1).
//
// Do not compare two AdditionalInfoType values with ==: customData is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.3
// AdditionalInfoType.
type AdditionalInfoType struct {
	additionalIdToken IdentifierString255
	typ               String50
	customData        *CustomDataType
}

// NewAdditionalInfoType creates a new [AdditionalInfoType] from validated
// fields. It cannot fail: section 2.3 states no rule beyond the types of
// the fields, which their constructors check.
func NewAdditionalInfoType(fields AdditionalInfoTypeFields) AdditionalInfoType {
	return AdditionalInfoType{
		additionalIdToken: fields.AdditionalIdToken,
		typ:               fields.Type,
		customData:        copyPointer(fields.CustomData),
	}
}

// AdditionalIdToken returns additionalIdToken (section 2.3).
func (a AdditionalInfoType) AdditionalIdToken() IdentifierString255 {
	return a.additionalIdToken
}

// Type returns type (section 2.3).
func (a AdditionalInfoType) Type() String50 {
	return a.typ
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (a AdditionalInfoType) CustomData() *CustomDataType {
	return copyPointer(a.customData)
}

// String returns a text form of the [AdditionalInfoType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	AdditionalInfoType{additionalIdToken: 1234, type: DriverCard}
//
// The format may change between releases; do not parse it.
func (a AdditionalInfoType) String() string {
	text := newClassText("AdditionalInfoType")
	text.add("additionalIdToken", a.additionalIdToken.String())
	text.add("type", a.typ.String())
	addOptional(text, "customData", a.customData)

	return text.String()
}
