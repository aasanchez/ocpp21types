//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*RationalNumberType)(nil)

// RationalNumberTypeFields holds the validated fields of a
// [RationalNumberType] (section 2.81). Build each field with its own
// constructor.
type RationalNumberTypeFields struct {
	// Exponent is exponent, integer, 1..1. Spec: "Required. The exponent to
	// base 10 (dec)"
	Exponent Integer
	// Value is value, integer, 1..1. Spec: "Required. Value which shall be
	// multiplied."
	Value Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// RationalNumberType is the OCPP 2.1 class RationalNumberType: "Part of ISO
// 15118-20 price schedule. Common:OverstayRuleListType ,
// Common:OverstayRuleType , Common:PriceRuleType , Common:TaxRuleType"
//
// Fields: exponent (integer, 1..1), value (integer, 1..1) and customData
// ([CustomDataType], 0..1).
//
// Section 2.81 states no rule beyond the field types, so every
// RationalNumberType, including the zero value RationalNumberType{}, is valid.
//
// Do not compare two RationalNumberType values with ==: each optional field is
// a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.81
// RationalNumberType.
type RationalNumberType struct {
	exponent   Integer
	value      Integer
	customData *CustomDataType
}

// NewRationalNumberType creates a new [RationalNumberType] from validated
// fields (section 2.81). It cannot fail: section 2.81 states no rule beyond
// the field types, which the field constructors check.
func NewRationalNumberType(fields RationalNumberTypeFields) RationalNumberType {
	return RationalNumberType{
		exponent:   fields.Exponent,
		value:      fields.Value,
		customData: copyPointer(fields.CustomData),
	}
}

// Exponent returns exponent (section 2.81).
func (r RationalNumberType) Exponent() Integer {
	return r.exponent
}

// Value returns value (section 2.81).
func (r RationalNumberType) Value() Integer {
	return r.value
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (r RationalNumberType) CustomData() *CustomDataType {
	return copyPointer(r.customData)
}

// String returns a text form of the [RationalNumberType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	RationalNumberType{exponent: -2, value: 2500}
//
// The format may change between releases; do not parse it.
func (r RationalNumberType) String() string {
	text := newClassText("RationalNumberType")
	text.add("exponent", r.exponent.String())
	text.add("value", r.value.String())
	addOptional(text, "customData", r.customData)

	return text.String()
}
