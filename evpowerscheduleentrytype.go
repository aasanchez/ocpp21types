//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*EVPowerScheduleEntryType)(nil)

// EVPowerScheduleEntryTypeFields holds the validated fields of an
// [EVPowerScheduleEntryType] (section 2.44). Build each field with its own
// constructor.
type EVPowerScheduleEntryTypeFields struct {
	// Duration is duration, integer, 1..1. Spec: "Required. The duration of
	// this entry."
	Duration Integer
	// Power is power, decimal, 1..1. Spec: "Required. Defines maximum amount of
	// power for the duration of this EVPowerScheduleEntry to be discharged from
	// the EV battery through EVSE power outlet. Negative values are used for
	// discharging."
	Power Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// EVPowerScheduleEntryType is the OCPP 2.1 class EVPowerScheduleEntryType:
// "(2.1) An entry in schedule of the energy amount over time that EV is
// willing to discharge. A negative value indicates the willingness to
// discharge under specific conditions, a positive value indicates that the EV
// currently is not able to offer energy to discharge."
//
// Fields: duration (integer, 1..1), power (decimal, 1..1) and customData
// ([CustomDataType], 0..1).
//
// Section 2.44 states no rule beyond the field types, so every
// EVPowerScheduleEntryType, including the zero value
// EVPowerScheduleEntryType{}, is valid.
//
// Do not compare two EVPowerScheduleEntryType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.44
// EVPowerScheduleEntryType.
type EVPowerScheduleEntryType struct {
	duration   Integer
	power      Decimal
	customData *CustomDataType
}

// NewEVPowerScheduleEntryType creates a new [EVPowerScheduleEntryType] from
// validated fields (section 2.44). It cannot fail: section 2.44 states no rule
// beyond the field types, which the field constructors check.
func NewEVPowerScheduleEntryType(
	fields EVPowerScheduleEntryTypeFields,
) EVPowerScheduleEntryType {
	return EVPowerScheduleEntryType{
		duration:   fields.Duration,
		power:      fields.Power,
		customData: copyPointer(fields.CustomData),
	}
}

// Duration returns duration (section 2.44).
func (e EVPowerScheduleEntryType) Duration() Integer {
	return e.duration
}

// Power returns power (section 2.44).
func (e EVPowerScheduleEntryType) Power() Decimal {
	return e.power
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (e EVPowerScheduleEntryType) CustomData() *CustomDataType {
	return copyPointer(e.customData)
}

// String returns a text form of the [EVPowerScheduleEntryType] for debugging.
// It lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	EVPowerScheduleEntryType{duration: 3600, power: -7400}
//
// The format may change between releases; do not parse it.
func (e EVPowerScheduleEntryType) String() string {
	text := newClassText("EVPowerScheduleEntryType")
	text.add("duration", e.duration.String())
	text.add("power", e.power.String())
	addOptional(text, "customData", e.customData)

	return text.String()
}
