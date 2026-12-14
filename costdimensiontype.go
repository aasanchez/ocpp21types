package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*CostDimensionType)(nil)

const (
	// costDimensionSection is the section of Part 2 that defines
	// CostDimensionType.
	costDimensionSection = "Datatypes 2.31"
	// typeRule is the description of type in section 2.31.
	typeRule = "Required. Type of cost dimension: energy, power, time, etc."
)

// CostDimensionTypeFields holds the validated fields of a [CostDimensionType]
// (section 2.31). Build each field with its own constructor;
// [NewCostDimensionType] checks them.
type CostDimensionTypeFields struct {
	// Type is type, [CostDimensionEnumType], 1..1 (section 3.26). Spec:
	// "Required. Type of cost dimension: energy, power, time, etc."
	Type CostDimensionEnumType
	// Volume is volume, decimal, 1..1. Spec: "Required. Volume of the dimension
	// consumed, measured according to the dimension type."
	Volume Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// CostDimensionType is the OCPP 2.1 class CostDimensionType: "Volume consumed
// of cost dimension."
//
// Fields: type ([CostDimensionEnumType], 1..1), volume (decimal, 1..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value CostDimensionType{} is not valid.
//
// Do not compare two CostDimensionType values with ==: each optional field is
// a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.31 CostDimensionType.
type CostDimensionType struct {
	typ        CostDimensionEnumType
	volume     Decimal
	customData *CustomDataType
}

// NewCostDimensionType creates a new [CostDimensionType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Type is "Required" and is a [CostDimensionEnumType] value (sections 2.31
//     and 3.26). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
func NewCostDimensionType(
	fields CostDimensionTypeFields,
) (CostDimensionType, error) {
	costDimension := CostDimensionType{
		typ:        fields.Type,
		volume:     fields.Volume,
		customData: copyPointer(fields.CustomData),
	}

	err := costDimension.validate()
	if err != nil {
		return CostDimensionType{}, err
	}

	return costDimension, nil
}

// Type returns type (section 2.31).
func (c CostDimensionType) Type() CostDimensionEnumType {
	return c.typ
}

// Volume returns volume (section 2.31).
func (c CostDimensionType) Volume() Decimal {
	return c.volume
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c CostDimensionType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [CostDimensionType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	CostDimensionType{type: Energy, volume: 12500}
//
// The format may change between releases; do not parse it.
func (c CostDimensionType) String() string {
	text := newClassText("CostDimensionType")
	text.add("type", c.typ.String())
	text.add("volume", c.volume.String())
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [CostDimensionType] meets the rules of section
// 2.31 and of the sections of its fields. It returns nil for every value from
// [NewCostDimensionType]. validate never panics.
func (c CostDimensionType) validate() error {
	return requiredEnum(
		"type",
		"CostDimensionEnumType",
		c.typ,
		typeRule,
		costDimensionSection,
		"Enumerations 3.26",
	)
}
