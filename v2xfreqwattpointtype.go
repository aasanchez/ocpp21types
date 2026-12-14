//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*V2XFreqWattPointType)(nil)

// V2XFreqWattPointTypeFields holds the validated fields of a
// [V2XFreqWattPointType] (section 2.114). Build each field with its own
// constructor.
type V2XFreqWattPointTypeFields struct {
	// Frequency is frequency, decimal, 1..1. Spec: "Required. Net frequency in
	// Hz."
	Frequency Decimal
	// Power is power, decimal, 1..1. Spec: "Required. Power in W to charge
	// (positive) or discharge (negative) at specified frequency."
	Power Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// V2XFreqWattPointType is the OCPP 2.1 class V2XFreqWattPointType: "(2.1) A
// point of a frequency-watt curve."
//
// Fields: frequency (decimal, 1..1), power (decimal, 1..1) and customData
// ([CustomDataType], 0..1).
//
// Section 2.114 states no rule beyond the field types, so every
// V2XFreqWattPointType, including the zero value V2XFreqWattPointType{}, is
// valid.
//
// Do not compare two V2XFreqWattPointType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.114
// V2XFreqWattPointType.
type V2XFreqWattPointType struct {
	frequency  Decimal
	power      Decimal
	customData *CustomDataType
}

// NewV2XFreqWattPointType creates a new [V2XFreqWattPointType] from validated
// fields (section 2.114). It cannot fail: section 2.114 states no rule beyond
// the field types, which the field constructors check.
func NewV2XFreqWattPointType(
	fields V2XFreqWattPointTypeFields,
) V2XFreqWattPointType {
	return V2XFreqWattPointType{
		frequency:  fields.Frequency,
		power:      fields.Power,
		customData: copyPointer(fields.CustomData),
	}
}

// Frequency returns frequency (section 2.114).
func (v V2XFreqWattPointType) Frequency() Decimal {
	return v.frequency
}

// Power returns power (section 2.114).
func (v V2XFreqWattPointType) Power() Decimal {
	return v.power
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (v V2XFreqWattPointType) CustomData() *CustomDataType {
	return copyPointer(v.customData)
}

// String returns a text form of the [V2XFreqWattPointType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	V2XFreqWattPointType{frequency: 50.1, power: -5000}
//
// The format may change between releases; do not parse it.
func (v V2XFreqWattPointType) String() string {
	text := newClassText("V2XFreqWattPointType")
	text.add("frequency", v.frequency.String())
	text.add("power", v.power.String())
	addOptional(text, "customData", v.customData)

	return text.String()
}
