//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingLimitType)(nil)

// ChargingLimitTypeFields holds the validated fields of a [ChargingLimitType]
// (section 2.13). Build each field with its own constructor.
type ChargingLimitTypeFields struct {
	// ChargingLimitSource is chargingLimitSource, string[0..20], 1..1. Spec:
	// "Required. Represents the source of the charging limit. Values defined in
	// appendix as ChargingLimitSourceEnumStringType." The
	// ChargingLimitSourceEnumStringType constants, such as
	// [ChargingLimitSourceEnumStringTypeEMS], hold those values. Other values
	// are allowed.
	ChargingLimitSource String20
	// IsLocalGeneration is isLocalGeneration, boolean, 0..1. Spec: "Optional.
	// (2.1) True when the reported limit concerns local generation that is
	// providing extra capacity, instead of a limitation." Set it to nil to
	// leave the field absent.
	IsLocalGeneration *bool
	// IsGridCritical is isGridCritical, boolean, 0..1. Spec: "Optional.
	// Indicates whether the charging limit is critical for the grid." Set it to
	// nil to leave the field absent.
	IsGridCritical *bool
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingLimitType is the OCPP 2.1 class ChargingLimitType. Section 2.13
// gives it no description.
//
// Fields: chargingLimitSource (string[0..20], 1..1), isLocalGeneration
// (boolean, 0..1), isGridCritical (boolean, 0..1) and customData
// ([CustomDataType], 0..1).
//
// Section 2.13 states no rule beyond the field types, so every
// ChargingLimitType, including the zero value ChargingLimitType{}, is valid.
//
// Do not compare two ChargingLimitType values with ==: each optional field is
// a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.13 ChargingLimitType.
type ChargingLimitType struct {
	chargingLimitSource String20
	isLocalGeneration   *bool
	isGridCritical      *bool
	customData          *CustomDataType
}

// NewChargingLimitType creates a new [ChargingLimitType] from validated fields
// (section 2.13). It cannot fail: section 2.13 states no rule beyond the field
// types, which the field constructors check.
func NewChargingLimitType(fields ChargingLimitTypeFields) ChargingLimitType {
	return ChargingLimitType{
		chargingLimitSource: fields.ChargingLimitSource,
		isLocalGeneration:   copyPointer(fields.IsLocalGeneration),
		isGridCritical:      copyPointer(fields.IsGridCritical),
		customData:          copyPointer(fields.CustomData),
	}
}

// ChargingLimitSource returns chargingLimitSource (section 2.13).
func (c ChargingLimitType) ChargingLimitSource() String20 {
	return c.chargingLimitSource
}

// IsLocalGeneration returns a copy of isLocalGeneration (section 2.13), or nil
// if the field is absent.
func (c ChargingLimitType) IsLocalGeneration() *bool {
	return copyPointer(c.isLocalGeneration)
}

// IsGridCritical returns a copy of isGridCritical (section 2.13), or nil if
// the field is absent.
func (c ChargingLimitType) IsGridCritical() *bool {
	return copyPointer(c.isGridCritical)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingLimitType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingLimitType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	ChargingLimitType{chargingLimitSource: EMS, isGridCritical: true}
//
// The format may change between releases; do not parse it.
func (c ChargingLimitType) String() string {
	text := newClassText("ChargingLimitType")
	text.add("chargingLimitSource", c.chargingLimitSource.String())
	addOptionalBool(text, "isLocalGeneration", c.isLocalGeneration)
	addOptionalBool(text, "isGridCritical", c.isGridCritical)
	addOptional(text, "customData", c.customData)

	return text.String()
}
