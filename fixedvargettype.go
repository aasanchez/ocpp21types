//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import (
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*FixedVarGetType)(nil)

// FixedVarGetTypeFields holds the validated fields of a [FixedVarGetType]
// (section 2.51). Build each field with its own constructor;
// [NewFixedVarGetType] checks them.
type FixedVarGetTypeFields struct {
	// Id is id, identifierString[0..36], 1..1. Spec: "Required. Id of setting"
	Id IdentifierString36
	// IsDefault is isDefault, boolean, 1..1. Spec: "Required. True if setting
	// is a default control."
	IsDefault bool
	// IsSuperseded is isSuperseded, boolean, 1..1. Spec: "Required. True if
	// this setting is superseded by a lower priority setting"
	IsSuperseded bool
	// FixedVar is fixedVar, [FixedVarType], 1..1 (section 2.52). Spec:
	// "Required. Fixed Var setpoint"
	FixedVar FixedVarType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// FixedVarGetType is the OCPP 2.1 class FixedVarGetType. Section 2.51 gives it
// no description.
//
// Fields: id (identifierString[0..36], 1..1), isDefault (boolean, 1..1),
// isSuperseded (boolean, 1..1), fixedVar ([FixedVarType], 1..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value FixedVarGetType{} is not valid.
//
// Do not compare two FixedVarGetType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.51 FixedVarGetType.
type FixedVarGetType struct {
	id           IdentifierString36
	isDefault    bool
	isSuperseded bool
	fixedVar     FixedVarType
	customData   *CustomDataType
}

// NewFixedVarGetType creates a new [FixedVarGetType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - FixedVar meets the rules of [FixedVarType] (section 2.52). The Field of
//     its error starts with "fixedVar.".
func NewFixedVarGetType(
	fields FixedVarGetTypeFields,
) (FixedVarGetType, error) {
	fixedVarGet := FixedVarGetType{
		id:           fields.Id,
		isDefault:    fields.IsDefault,
		isSuperseded: fields.IsSuperseded,
		fixedVar:     fields.FixedVar,
		customData:   copyPointer(fields.CustomData),
	}

	err := fixedVarGet.validate()
	if err != nil {
		return FixedVarGetType{}, err
	}

	return fixedVarGet, nil
}

// Id returns id (section 2.51).
func (f FixedVarGetType) Id() IdentifierString36 {
	return f.id
}

// IsDefault returns isDefault (section 2.51).
func (f FixedVarGetType) IsDefault() bool {
	return f.isDefault
}

// IsSuperseded returns isSuperseded (section 2.51).
func (f FixedVarGetType) IsSuperseded() bool {
	return f.isSuperseded
}

// FixedVar returns fixedVar (section 2.51).
func (f FixedVarGetType) FixedVar() FixedVarType {
	return f.fixedVar
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (f FixedVarGetType) CustomData() *CustomDataType {
	return copyPointer(f.customData)
}

// String returns a text form of the [FixedVarGetType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	FixedVarGetType{id: setting-1, isDefault: true, isSuperseded: false,
//		fixedVar: FixedVarType{priority: 0, setpoint: -20, unit: PctMaxVar}}
//
// The format may change between releases; do not parse it.
func (f FixedVarGetType) String() string {
	text := newClassText("FixedVarGetType")
	text.add("id", f.id.String())
	text.add("isDefault", strconv.FormatBool(f.isDefault))
	text.add("isSuperseded", strconv.FormatBool(f.isSuperseded))
	text.add("fixedVar", f.fixedVar.String())
	addOptional(text, "customData", f.customData)

	return text.String()
}

// validate reports whether the [FixedVarGetType] meets the rules of section
// 2.51 and of the sections of its fields. It returns nil for every value from
// [NewFixedVarGetType]. validate never panics.
func (f FixedVarGetType) validate() error {
	return inField("fixedVar", f.fixedVar.validate())
}
