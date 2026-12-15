//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import (
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*FixedPFGetType)(nil)

// FixedPFGetTypeFields holds the validated fields of a [FixedPFGetType]
// (section 2.49). Build each field with its own constructor;
// [NewFixedPFGetType] checks them.
type FixedPFGetTypeFields struct {
	// Id is id, identifierString[0..36], 1..1. Spec: "Required. Id of setting."
	Id IdentifierString36
	// IsDefault is isDefault, boolean, 1..1. Spec: "Required. True if setting
	// is a default control."
	IsDefault bool
	// IsSuperseded is isSuperseded, boolean, 1..1. Spec: "Required. True if
	// this setting is superseded by a lower priority setting."
	IsSuperseded bool
	// FixedPF is fixedPF, [FixedPFType], 1..1 (section 2.50). Spec: "Required.
	// FixedPF for AbsorbW or InjectW"
	FixedPF FixedPFType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// FixedPFGetType is the OCPP 2.1 class FixedPFGetType. Section 2.49 gives it
// no description.
//
// Fields: id (identifierString[0..36], 1..1), isDefault (boolean, 1..1),
// isSuperseded (boolean, 1..1), fixedPF ([FixedPFType], 1..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value FixedPFGetType{} is valid.
//
// Do not compare two FixedPFGetType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.49 FixedPFGetType.
type FixedPFGetType struct {
	id           IdentifierString36
	isDefault    bool
	isSuperseded bool
	fixedPF      FixedPFType
	customData   *CustomDataType
}

// NewFixedPFGetType creates a new [FixedPFGetType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - FixedPF meets the rules of [FixedPFType] (section 2.50). The Field of
//     its error starts with "fixedPF.".
func NewFixedPFGetType(
	fields FixedPFGetTypeFields,
) (FixedPFGetType, error) {
	fixedPFGet := FixedPFGetType{
		id:           fields.Id,
		isDefault:    fields.IsDefault,
		isSuperseded: fields.IsSuperseded,
		fixedPF:      fields.FixedPF,
		customData:   copyPointer(fields.CustomData),
	}

	err := fixedPFGet.validate()
	if err != nil {
		return FixedPFGetType{}, err
	}

	return fixedPFGet, nil
}

// Id returns id (section 2.49).
func (f FixedPFGetType) Id() IdentifierString36 {
	return f.id
}

// IsDefault returns isDefault (section 2.49).
func (f FixedPFGetType) IsDefault() bool {
	return f.isDefault
}

// IsSuperseded returns isSuperseded (section 2.49).
func (f FixedPFGetType) IsSuperseded() bool {
	return f.isSuperseded
}

// FixedPF returns fixedPF (section 2.49).
func (f FixedPFGetType) FixedPF() FixedPFType {
	return f.fixedPF
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (f FixedPFGetType) CustomData() *CustomDataType {
	return copyPointer(f.customData)
}

// String returns a text form of the [FixedPFGetType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	FixedPFGetType{id: setting-1, isDefault: true, isSuperseded: false,
//		fixedPF: FixedPFType{priority: 0, displacement: 0.95,
//		excitation: true}}
//
// The format may change between releases; do not parse it.
func (f FixedPFGetType) String() string {
	text := newClassText("FixedPFGetType")
	text.add("id", f.id.String())
	text.add("isDefault", strconv.FormatBool(f.isDefault))
	text.add("isSuperseded", strconv.FormatBool(f.isSuperseded))
	text.add("fixedPF", f.fixedPF.String())
	addOptional(text, "customData", f.customData)

	return text.String()
}

// validate reports whether the [FixedPFGetType] meets the rules of section
// 2.49 and of the sections of its fields. It returns nil for every value from
// [NewFixedPFGetType]. validate never panics.
func (f FixedPFGetType) validate() error {
	return inField("fixedPF", f.fixedPF.validate())
}
