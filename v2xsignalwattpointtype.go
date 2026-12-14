//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*V2XSignalWattPointType)(nil)

// V2XSignalWattPointTypeFields holds the validated fields of a
// [V2XSignalWattPointType] (section 2.115). Build each field with its own
// constructor.
type V2XSignalWattPointTypeFields struct {
	// Signal is signal, integer, 1..1. Spec: "Required. Signal value from an
	// AFRRSignalRequest."
	Signal Integer
	// Power is power, decimal, 1..1. Spec: "Required. Power in W to charge
	// (positive) or discharge (negative) at specified frequency."
	Power Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// V2XSignalWattPointType is the OCPP 2.1 class V2XSignalWattPointType: "(2.1)
// A point of a signal-watt curve."
//
// Fields: signal (integer, 1..1), power (decimal, 1..1) and customData
// ([CustomDataType], 0..1).
//
// Section 2.115 states no rule beyond the field types, so every
// V2XSignalWattPointType, including the zero value V2XSignalWattPointType{},
// is valid.
//
// Do not compare two V2XSignalWattPointType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.115
// V2XSignalWattPointType.
type V2XSignalWattPointType struct {
	signal     Integer
	power      Decimal
	customData *CustomDataType
}

// NewV2XSignalWattPointType creates a new [V2XSignalWattPointType] from
// validated fields (section 2.115). It cannot fail: section 2.115 states no
// rule beyond the field types, which the field constructors check.
func NewV2XSignalWattPointType(
	fields V2XSignalWattPointTypeFields,
) V2XSignalWattPointType {
	return V2XSignalWattPointType{
		signal:     fields.Signal,
		power:      fields.Power,
		customData: copyPointer(fields.CustomData),
	}
}

// Signal returns signal (section 2.115).
func (v V2XSignalWattPointType) Signal() Integer {
	return v.signal
}

// Power returns power (section 2.115).
func (v V2XSignalWattPointType) Power() Decimal {
	return v.power
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (v V2XSignalWattPointType) CustomData() *CustomDataType {
	return copyPointer(v.customData)
}

// String returns a text form of the [V2XSignalWattPointType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	V2XSignalWattPointType{signal: 80, power: 3000}
//
// The format may change between releases; do not parse it.
func (v V2XSignalWattPointType) String() string {
	text := newClassText("V2XSignalWattPointType")
	text.add("signal", v.signal.String())
	text.add("power", v.power.String())
	addOptional(text, "customData", v.customData)

	return text.String()
}
