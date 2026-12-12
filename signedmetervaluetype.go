package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*SignedMeterValueType)(nil)

// SignedMeterValueTypeFields holds the validated fields of a
// [SignedMeterValueType] (section 2.92). Build each field with its own
// constructor.
type SignedMeterValueTypeFields struct {
	// SignedMeterData is signedMeterData, string[0..32768], 1..1. Spec:
	// "Required. Base64 encoded, contains the signed data from the meter in
	// the format specified in encodingMethod, which might contain more then
	// just the meter value. It can contain information like timestamps,
	// reference to a customer etc."
	SignedMeterData String32768
	// SigningMethod is signingMethod, string[0..50], 0..1. Spec: "Optional.
	// (2.1) Method used to create the digital signature. Optional, if
	// already included in signedMeterData. Standard values for this are
	// defined in Appendix as SigningMethodEnumStringType." The constants
	// SigningMethodEnumStringType<Value> hold them. Set it to nil to leave
	// the field absent.
	SigningMethod *String50
	// EncodingMethod is encodingMethod, string[0..50], 1..1. Spec:
	// "Required. Format used by the energy meter to encode the meter data.
	// For example: OCMF or EDL."
	EncodingMethod String50
	// PublicKey is publicKey, string[0..2500], 0..1. Spec: "Optional. (2.1)
	// Base64 encoded, sending depends on configuration variable
	// PublicKeyWithSignedMeterValue." Set it to nil to leave the field
	// absent.
	PublicKey *String2500
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SignedMeterValueType is the OCPP 2.1 class SignedMeterValueType:
// "Represent a signed version of the meter value."
//
// Fields: signedMeterData (string[0..32768], 1..1), signingMethod
// (string[0..50], 0..1), encodingMethod (string[0..50], 1..1), publicKey
// (string[0..2500], 0..1) and customData ([CustomDataType], 0..1).
//
// Not checked, because section 2.92 describes the values but states no
// rule for them: the Base64 form of signedMeterData and publicKey, and the
// format named by encodingMethod. signingMethod is not checked against the
// list of Part 2 - Appendices, section 7.4: other values are allowed.
// Every SignedMeterValueType, including the zero value
// SignedMeterValueType{}, is valid.
//
// Do not compare two SignedMeterValueType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.92
// SignedMeterValueType.
type SignedMeterValueType struct {
	signedMeterData String32768
	signingMethod   *String50
	encodingMethod  String50
	publicKey       *String2500
	customData      *CustomDataType
}

// NewSignedMeterValueType creates a new [SignedMeterValueType] from
// validated fields (section 2.92). It cannot fail: section 2.92 states no
// rule beyond the field types, which the field constructors check.
func NewSignedMeterValueType(
	fields SignedMeterValueTypeFields,
) SignedMeterValueType {
	return SignedMeterValueType{
		signedMeterData: fields.SignedMeterData,
		signingMethod:   copyPointer(fields.SigningMethod),
		encodingMethod:  fields.EncodingMethod,
		publicKey:       copyPointer(fields.PublicKey),
		customData:      copyPointer(fields.CustomData),
	}
}

// SignedMeterData returns signedMeterData (section 2.92).
func (s SignedMeterValueType) SignedMeterData() String32768 {
	return s.signedMeterData
}

// SigningMethod returns a copy of signingMethod (section 2.92), or nil if
// the field is absent.
func (s SignedMeterValueType) SigningMethod() *String50 {
	return copyPointer(s.signingMethod)
}

// EncodingMethod returns encodingMethod (section 2.92).
func (s SignedMeterValueType) EncodingMethod() String50 {
	return s.encodingMethod
}

// PublicKey returns a copy of publicKey (section 2.92), or nil if the field
// is absent.
func (s SignedMeterValueType) PublicKey() *String2500 {
	return copyPointer(s.publicKey)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SignedMeterValueType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SignedMeterValueType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name. It writes signedMeterData and publicKey by their length only,
// because they can hold thousands of characters. For example:
//
//	SignedMeterValueType{signedMeterData: [120 bytes],
//		signingMethod: ECDSA-secp256r1-SHA256, encodingMethod: OCMF,
//		publicKey: [88 bytes]}
//
// The format may change between releases; do not parse it.
func (s SignedMeterValueType) String() string {
	text := newClassText("SignedMeterValueType")
	text.size("signedMeterData", s.signedMeterData.Value())
	addOptional(text, "signingMethod", s.signingMethod)
	text.add("encodingMethod", s.encodingMethod.String())

	if s.publicKey != nil {
		text.size("publicKey", s.publicKey.Value())
	}

	addOptional(text, "customData", s.customData)

	return text.String()
}
