//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*DERCurvePointsType)(nil)

// DERCurvePointsTypeFields holds the validated fields of a
// [DERCurvePointsType] (section 2.36). Build each field with its own
// constructor.
type DERCurvePointsTypeFields struct {
	// X is x, decimal, 1..1. Spec: "Required. The data value of the X-axis
	// (independent) variable, depending on the curve type."
	X Decimal
	// Y is y, decimal, 1..1. Spec: "Required. The data value of the Y-axis
	// (dependent) variable, depending on the DERUnitEnumType of the curve. If y
	// is power factor, then a positive value means DER is absorbing reactive
	// power (under-excited), a negative value when DER is injecting reactive
	// power (over-excited)."
	Y Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// DERCurvePointsType is the OCPP 2.1 class DERCurvePointsType. Section 2.36
// gives it no description.
//
// Fields: x (decimal, 1..1), y (decimal, 1..1) and customData
// ([CustomDataType], 0..1).
//
// Section 2.36 states no rule beyond the field types, so every
// DERCurvePointsType, including the zero value DERCurvePointsType{}, is valid.
//
// Do not compare two DERCurvePointsType values with ==: each optional field is
// a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.36
// DERCurvePointsType.
type DERCurvePointsType struct {
	x          Decimal
	y          Decimal
	customData *CustomDataType
}

// NewDERCurvePointsType creates a new [DERCurvePointsType] from validated
// fields (section 2.36). It cannot fail: section 2.36 states no rule beyond
// the field types, which the field constructors check.
func NewDERCurvePointsType(fields DERCurvePointsTypeFields) DERCurvePointsType {
	return DERCurvePointsType{
		x:          fields.X,
		y:          fields.Y,
		customData: copyPointer(fields.CustomData),
	}
}

// X returns x (section 2.36).
func (d DERCurvePointsType) X() Decimal {
	return d.x
}

// Y returns y (section 2.36).
func (d DERCurvePointsType) Y() Decimal {
	return d.y
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (d DERCurvePointsType) CustomData() *CustomDataType {
	return copyPointer(d.customData)
}

// String returns a text form of the [DERCurvePointsType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	DERCurvePointsType{x: 207, y: 44}
//
// The format may change between releases; do not parse it.
func (d DERCurvePointsType) String() string {
	text := newClassText("DERCurvePointsType")
	text.add("x", d.x.String())
	text.add("y", d.y.String())
	addOptional(text, "customData", d.customData)

	return text.String()
}
