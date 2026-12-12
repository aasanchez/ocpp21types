package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*OverstayRuleType)(nil)

// OverstayRuleTypeFields holds the validated fields of an [OverstayRuleType]
// (section 2.74). Build each field with its own constructor.
type OverstayRuleTypeFields struct {
	// OverstayRuleDescription is overstayRuleDescription, string[0..32], 0..1.
	// Spec: "Optional. Human readable string to identify the overstay rule."
	// Set it to nil to leave the field absent.
	OverstayRuleDescription *String32
	// StartTime is startTime, integer, 1..1. Spec: "Required. Time in seconds
	// after trigger of the parent Overstay Rules for this particular fee to
	// apply."
	StartTime Integer
	// OverstayFeePeriod is overstayFeePeriod, integer, 1..1. Spec: "Required.
	// Time till overstay will be reapplied"
	OverstayFeePeriod Integer
	// OverstayFee is overstayFee, [RationalNumberType], 1..1 (section 2.81).
	// Spec: "Required. Fee that applies to this overstay."
	OverstayFee RationalNumberType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// OverstayRuleType is the OCPP 2.1 class OverstayRuleType: "Part of ISO
// 15118-20 price schedule."
//
// Fields: overstayRuleDescription (string[0..32], 0..1), startTime (integer,
// 1..1), overstayFeePeriod (integer, 1..1), overstayFee ([RationalNumberType],
// 1..1) and customData ([CustomDataType], 0..1).
//
// Section 2.74 states no rule beyond the field types, so every
// OverstayRuleType, including the zero value OverstayRuleType{}, is valid.
//
// Do not compare two OverstayRuleType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.74 OverstayRuleType.
type OverstayRuleType struct {
	overstayRuleDescription *String32
	startTime               Integer
	overstayFeePeriod       Integer
	overstayFee             RationalNumberType
	customData              *CustomDataType
}

// NewOverstayRuleType creates a new [OverstayRuleType] from validated fields
// (section 2.74). It cannot fail: section 2.74 states no rule beyond the field
// types, which the field constructors check.
func NewOverstayRuleType(fields OverstayRuleTypeFields) OverstayRuleType {
	return OverstayRuleType{
		overstayRuleDescription: copyPointer(fields.OverstayRuleDescription),
		startTime:               fields.StartTime,
		overstayFeePeriod:       fields.OverstayFeePeriod,
		overstayFee:             fields.OverstayFee,
		customData:              copyPointer(fields.CustomData),
	}
}

// OverstayRuleDescription returns a copy of overstayRuleDescription (section
// 2.74), or nil if the field is absent.
func (o OverstayRuleType) OverstayRuleDescription() *String32 {
	return copyPointer(o.overstayRuleDescription)
}

// StartTime returns startTime (section 2.74).
func (o OverstayRuleType) StartTime() Integer {
	return o.startTime
}

// OverstayFeePeriod returns overstayFeePeriod (section 2.74).
func (o OverstayRuleType) OverstayFeePeriod() Integer {
	return o.overstayFeePeriod
}

// OverstayFee returns overstayFee (section 2.74).
func (o OverstayRuleType) OverstayFee() RationalNumberType {
	return o.overstayFee
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (o OverstayRuleType) CustomData() *CustomDataType {
	return copyPointer(o.customData)
}

// String returns a text form of the [OverstayRuleType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	OverstayRuleType{startTime: 7200, overstayFeePeriod: 900,
//		overstayFee: RationalNumberType{exponent: -2, value: 50}}
//
// The format may change between releases; do not parse it.
func (o OverstayRuleType) String() string {
	text := newClassText("OverstayRuleType")
	addOptional(text, "overstayRuleDescription", o.overstayRuleDescription)
	text.add("startTime", o.startTime.String())
	text.add("overstayFeePeriod", o.overstayFeePeriod.String())
	text.add("overstayFee", o.overstayFee.String())
	addOptional(text, "customData", o.customData)

	return text.String()
}
