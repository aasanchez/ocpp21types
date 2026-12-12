//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*StreamDataElementType)(nil)

// StreamDataElementTypeFields holds the validated fields of a
// [StreamDataElementType] (section 2.94). Build each field with its own
// constructor.
type StreamDataElementTypeFields struct {
	// T is t, decimal, 1..1. Spec (errata 2026-09, item 2.29): "Required.
	// Offset in seconds relative to basetime of this message. basetime + t
	// is timestamp of recorded value."
	T Decimal
	// V is v, string[0..2500], 1..1. Spec: "Required."
	V String2500
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// StreamDataElementType is the OCPP 2.1 class StreamDataElementType.
// Section 2.94 gives it no description; it holds one recorded value of a
// periodic event stream.
//
// Fields: t (decimal, 1..1), v (string[0..2500], 1..1) and customData
// ([CustomDataType], 0..1).
//
// Section 2.94 states no rule beyond the field types, so every
// StreamDataElementType, including the zero value StreamDataElementType{},
// is valid.
//
// Do not compare two StreamDataElementType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.94
// StreamDataElementType, with errata 2026-09, item 2.29.
type StreamDataElementType struct {
	t          Decimal
	v          String2500
	customData *CustomDataType
}

// NewStreamDataElementType creates a new [StreamDataElementType] from
// validated fields (section 2.94). It cannot fail: section 2.94 states no
// rule beyond the field types, which the field constructors check.
func NewStreamDataElementType(
	fields StreamDataElementTypeFields,
) StreamDataElementType {
	return StreamDataElementType{
		t:          fields.T,
		v:          fields.V,
		customData: copyPointer(fields.CustomData),
	}
}

// T returns t (section 2.94).
func (s StreamDataElementType) T() Decimal {
	return s.t
}

// V returns v (section 2.94).
func (s StreamDataElementType) V() String2500 {
	return s.v
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s StreamDataElementType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [StreamDataElementType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name. For example:
//
//	StreamDataElementType{t: 1.5, v: 230.1}
//
// The format may change between releases; do not parse it.
func (s StreamDataElementType) String() string {
	text := newClassText("StreamDataElementType")
	text.add("t", s.t.String())
	text.add("v", s.v.String())
	addOptional(text, "customData", s.customData)

	return text.String()
}
