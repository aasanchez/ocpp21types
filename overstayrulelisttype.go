package ocpp21types

import (
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*OverstayRuleListType)(nil)

const (
	// overstayRuleListSection is the section of Part 2 that defines
	// OverstayRuleListType.
	overstayRuleListSection = "Datatypes 2.73"
	// overstayRuleRule is the description of overstayRule in section 2.73, with
	// its cardinality.
	overstayRuleRule = "Required. Overstay rules that will be applied. " +
		"[cardinality 1..5]"
	// overstayRuleField is the spec name of the field overstayRule.
	overstayRuleField = "overstayRule"
	// overstayRuleMax is the most items overstayRule can hold (cardinality
	// 1..5).
	overstayRuleMax = 5
)

// OverstayRuleListTypeFields holds the validated fields of an
// [OverstayRuleListType] (section 2.73). Build each field with its own
// constructor; [NewOverstayRuleListType] checks them.
type OverstayRuleListTypeFields struct {
	// OverstayTimeThreshold is overstayTimeThreshold, integer, 0..1. Spec:
	// "Optional. Time till overstay is applied in seconds." Set it to nil to
	// leave the field absent.
	OverstayTimeThreshold *Integer
	// OverstayPowerThreshold is overstayPowerThreshold, [RationalNumberType],
	// 0..1 (section 2.81). Spec: "Optional. Power threshold in W at which the
	// overstay applies." Set it to nil to leave the field absent.
	OverstayPowerThreshold *RationalNumberType
	// OverstayRule is overstayRule, [OverstayRuleType], 1..5 (section 2.74).
	// Spec: "Required. Overstay rules that will be applied."
	OverstayRule []OverstayRuleType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// OverstayRuleListType is the OCPP 2.1 class OverstayRuleListType: "Part of
// ISO 15118-20 price schedule."
//
// Fields: overstayTimeThreshold (integer, 0..1), overstayPowerThreshold
// ([RationalNumberType], 0..1), overstayRule ([OverstayRuleType], 1..5) and
// customData ([CustomDataType], 0..1).
//
// The zero value OverstayRuleListType{} is not valid.
//
// OverstayRuleListType holds a list, so == does not compile for it. Compare
// the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.73
// OverstayRuleListType.
type OverstayRuleListType struct {
	overstayTimeThreshold  *Integer
	overstayPowerThreshold *RationalNumberType
	overstayRule           []OverstayRuleType
	customData             *CustomDataType
}

// NewOverstayRuleListType creates a new [OverstayRuleListType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - OverstayRule has 1 to 5 items (section 2.73, cardinality 1..5). An empty
//     list wraps ErrEmptyValue; more items wrap ErrInvalidValue.
func NewOverstayRuleListType(
	fields OverstayRuleListTypeFields,
) (OverstayRuleListType, error) {
	overstayRuleList := OverstayRuleListType{
		overstayTimeThreshold:  copyPointer(fields.OverstayTimeThreshold),
		overstayPowerThreshold: copyPointer(fields.OverstayPowerThreshold),
		overstayRule:           cloneList(fields.OverstayRule),
		customData:             copyPointer(fields.CustomData),
	}

	err := overstayRuleList.validate()
	if err != nil {
		return OverstayRuleListType{}, err
	}

	return overstayRuleList, nil
}

// OverstayTimeThreshold returns a copy of overstayTimeThreshold (section
// 2.73), or nil if the field is absent.
func (o OverstayRuleListType) OverstayTimeThreshold() *Integer {
	return copyPointer(o.overstayTimeThreshold)
}

// OverstayPowerThreshold returns a copy of overstayPowerThreshold (section
// 2.73), or nil if the field is absent.
func (o OverstayRuleListType) OverstayPowerThreshold() *RationalNumberType {
	return copyPointer(o.overstayPowerThreshold)
}

// OverstayRule returns a copy of overstayRule (section 2.73). A change to the
// returned slice does not change the [OverstayRuleListType].
func (o OverstayRuleListType) OverstayRule() []OverstayRuleType {
	return slices.Clone(o.overstayRule)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (o OverstayRuleListType) CustomData() *CustomDataType {
	return copyPointer(o.customData)
}

// String returns a text form of the [OverstayRuleListType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	OverstayRuleListType{overstayTimeThreshold: 3600, overstayRule: [1 item]}
//
// The format may change between releases; do not parse it.
func (o OverstayRuleListType) String() string {
	text := newClassText("OverstayRuleListType")
	addOptional(text, "overstayTimeThreshold", o.overstayTimeThreshold)
	addOptional(text, "overstayPowerThreshold", o.overstayPowerThreshold)
	text.list(overstayRuleField, len(o.overstayRule))
	addOptional(text, "customData", o.customData)

	return text.String()
}

// validate reports whether the [OverstayRuleListType] meets the rules of
// section 2.73 and of the sections of its fields. It returns nil for every
// value from [NewOverstayRuleListType]. validate never panics.
func (o OverstayRuleListType) validate() error {
	return o.checkOverstayRuleCount()
}

// checkOverstayRuleCount reports whether overstayRule has 1 to 5 items
// (cardinality 1..5).
func (o OverstayRuleListType) checkOverstayRuleCount() error {
	count := len(o.overstayRule)
	if count == noLength {
		return emptyValue(
			overstayRuleField,
			"OverstayRuleType",
			overstayRuleRule,
			overstayRuleListSection,
		)
	}

	return maxItems(
		overstayRuleField,
		"OverstayRuleType",
		overstayRuleRule,
		overstayRuleListSection,
		count,
		overstayRuleMax,
	)
}
