//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import (
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*FreqDroopGetType)(nil)

// FreqDroopGetTypeFields holds the validated fields of a [FreqDroopGetType]
// (section 2.53). Build each field with its own constructor;
// [NewFreqDroopGetType] checks them.
type FreqDroopGetTypeFields struct {
	// Id is id, identifierString[0..36], 1..1. Spec: "Required. Id of setting"
	Id IdentifierString36
	// IsDefault is isDefault, boolean, 1..1. Spec: "Required. True if setting
	// is a default control."
	IsDefault bool
	// IsSuperseded is isSuperseded, boolean, 1..1. Spec: "Required. True if
	// this setting is superseded by a higher priority setting (i.e. lower value
	// of priority)"
	IsSuperseded bool
	// FreqDroop is freqDroop, [FreqDroopType], 1..1 (section 2.54). Spec:
	// "Required. FreqDroop parameters"
	FreqDroop FreqDroopType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// FreqDroopGetType is the OCPP 2.1 class FreqDroopGetType. Section 2.53 gives
// it no description.
//
// Fields: id (identifierString[0..36], 1..1), isDefault (boolean, 1..1),
// isSuperseded (boolean, 1..1), freqDroop ([FreqDroopType], 1..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value FreqDroopGetType{} is valid.
//
// Do not compare two FreqDroopGetType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.53 FreqDroopGetType.
type FreqDroopGetType struct {
	id           IdentifierString36
	isDefault    bool
	isSuperseded bool
	freqDroop    FreqDroopType
	customData   *CustomDataType
}

// NewFreqDroopGetType creates a new [FreqDroopGetType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - FreqDroop meets the rules of [FreqDroopType] (section 2.54). The Field
//     of its error starts with "freqDroop.".
func NewFreqDroopGetType(
	fields FreqDroopGetTypeFields,
) (FreqDroopGetType, error) {
	freqDroopGet := FreqDroopGetType{
		id:           fields.Id,
		isDefault:    fields.IsDefault,
		isSuperseded: fields.IsSuperseded,
		freqDroop:    fields.FreqDroop,
		customData:   copyPointer(fields.CustomData),
	}

	err := freqDroopGet.validate()
	if err != nil {
		return FreqDroopGetType{}, err
	}

	return freqDroopGet, nil
}

// Id returns id (section 2.53).
func (f FreqDroopGetType) Id() IdentifierString36 {
	return f.id
}

// IsDefault returns isDefault (section 2.53).
func (f FreqDroopGetType) IsDefault() bool {
	return f.isDefault
}

// IsSuperseded returns isSuperseded (section 2.53).
func (f FreqDroopGetType) IsSuperseded() bool {
	return f.isSuperseded
}

// FreqDroop returns freqDroop (section 2.53).
func (f FreqDroopGetType) FreqDroop() FreqDroopType {
	return f.freqDroop
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (f FreqDroopGetType) CustomData() *CustomDataType {
	return copyPointer(f.customData)
}

// String returns a text form of the [FreqDroopGetType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	FreqDroopGetType{id: setting-1, isDefault: true, isSuperseded: false,
//		freqDroop: FreqDroopType{priority: 0, overFreq: 50.2, underFreq: 49.8,
//		overDroop: 0.05, underDroop: 0.05, responseTime: 2}}
//
// The format may change between releases; do not parse it.
func (f FreqDroopGetType) String() string {
	text := newClassText("FreqDroopGetType")
	text.add("id", f.id.String())
	text.add("isDefault", strconv.FormatBool(f.isDefault))
	text.add("isSuperseded", strconv.FormatBool(f.isSuperseded))
	text.add("freqDroop", f.freqDroop.String())
	addOptional(text, "customData", f.customData)

	return text.String()
}

// validate reports whether the [FreqDroopGetType] meets the rules of section
// 2.53 and of the sections of its fields. It returns nil for every value from
// [NewFreqDroopGetType]. validate never panics.
func (f FreqDroopGetType) validate() error {
	return inField("freqDroop", f.freqDroop.validate())
}
