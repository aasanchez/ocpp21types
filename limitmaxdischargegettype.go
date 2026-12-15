//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import (
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*LimitMaxDischargeGetType)(nil)

// LimitMaxDischargeGetTypeFields holds the validated fields of a
// [LimitMaxDischargeGetType] (section 2.63). Build each field with its own
// constructor; [NewLimitMaxDischargeGetType] checks them.
type LimitMaxDischargeGetTypeFields struct {
	// Id is id, identifierString[0..36], 1..1. Spec: "Required. Id of setting"
	Id IdentifierString36
	// IsDefault is isDefault, boolean, 1..1. Spec: "Required. True if setting
	// is a default control."
	IsDefault bool
	// IsSuperseded is isSuperseded, boolean, 1..1. Spec: "Required. True if
	// this setting is superseded by a higher priority setting (i.e. lower value
	// of priority)"
	IsSuperseded bool
	// LimitMaxDischarge is limitMaxDischarge, [LimitMaxDischargeType], 1..1
	// (section 2.64). Spec: "Required. Maximum discharge power as percentage or
	// rated capability"
	LimitMaxDischarge LimitMaxDischargeType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// LimitMaxDischargeGetType is the OCPP 2.1 class LimitMaxDischargeGetType.
// Section 2.63 gives it no description.
//
// Fields: id (identifierString[0..36], 1..1), isDefault (boolean, 1..1),
// isSuperseded (boolean, 1..1), limitMaxDischarge ([LimitMaxDischargeType],
// 1..1) and customData ([CustomDataType], 0..1).
//
// The zero value LimitMaxDischargeGetType{} is valid.
//
// Do not compare two LimitMaxDischargeGetType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.63
// LimitMaxDischargeGetType.
type LimitMaxDischargeGetType struct {
	id                IdentifierString36
	isDefault         bool
	isSuperseded      bool
	limitMaxDischarge LimitMaxDischargeType
	customData        *CustomDataType
}

// NewLimitMaxDischargeGetType creates a new [LimitMaxDischargeGetType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - LimitMaxDischarge meets the rules of [LimitMaxDischargeType] (section
//     2.64). The Field of its error starts with "limitMaxDischarge.".
func NewLimitMaxDischargeGetType(
	fields LimitMaxDischargeGetTypeFields,
) (LimitMaxDischargeGetType, error) {
	limitMaxDischargeGet := LimitMaxDischargeGetType{
		id:                fields.Id,
		isDefault:         fields.IsDefault,
		isSuperseded:      fields.IsSuperseded,
		limitMaxDischarge: fields.LimitMaxDischarge,
		customData:        copyPointer(fields.CustomData),
	}

	err := limitMaxDischargeGet.validate()
	if err != nil {
		return LimitMaxDischargeGetType{}, err
	}

	return limitMaxDischargeGet, nil
}

// Id returns id (section 2.63).
func (l LimitMaxDischargeGetType) Id() IdentifierString36 {
	return l.id
}

// IsDefault returns isDefault (section 2.63).
func (l LimitMaxDischargeGetType) IsDefault() bool {
	return l.isDefault
}

// IsSuperseded returns isSuperseded (section 2.63).
func (l LimitMaxDischargeGetType) IsSuperseded() bool {
	return l.isSuperseded
}

// LimitMaxDischarge returns limitMaxDischarge (section 2.63).
func (l LimitMaxDischargeGetType) LimitMaxDischarge() LimitMaxDischargeType {
	return l.limitMaxDischarge
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (l LimitMaxDischargeGetType) CustomData() *CustomDataType {
	return copyPointer(l.customData)
}

// String returns a text form of the [LimitMaxDischargeGetType] for debugging.
// It lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	LimitMaxDischargeGetType{id: setting-1, isDefault: true,
//		isSuperseded: false,
//		limitMaxDischarge: LimitMaxDischargeType{priority: 0,
//		pctMaxDischargePower: 50}}
//
// The format may change between releases; do not parse it.
func (l LimitMaxDischargeGetType) String() string {
	text := newClassText("LimitMaxDischargeGetType")
	text.add("id", l.id.String())
	text.add("isDefault", strconv.FormatBool(l.isDefault))
	text.add("isSuperseded", strconv.FormatBool(l.isSuperseded))
	text.add("limitMaxDischarge", l.limitMaxDischarge.String())
	addOptional(text, "customData", l.customData)

	return text.String()
}

// validate reports whether the [LimitMaxDischargeGetType] meets the rules of
// section 2.63 and of the sections of its fields. It returns nil for every
// value from [NewLimitMaxDischargeGetType]. validate never panics.
func (l LimitMaxDischargeGetType) validate() error {
	return inField("limitMaxDischarge", l.limitMaxDischarge.validate())
}
