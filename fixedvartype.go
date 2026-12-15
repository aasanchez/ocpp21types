package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*FixedVarType)(nil)

const (
	// fixedVarSetpointRule is the part of the description of setpoint in
	// section 2.52 that gives its range.
	fixedVarSetpointRule = "Required. The value specifies a target var " +
		"output interpreted as a signed percentage (-100 to 100)."
	// fixedVarSection is the section of Part 2 that defines FixedVarType.
	fixedVarSection = "Datatypes 2.52"
	// unitRule is the description of unit in section 2.52.
	unitRule = "Required. Unit of the setpoint."
)

// FixedVarTypeFields holds the validated fields of a [FixedVarType] (section
// 2.52). Build each field with its own constructor; [NewFixedVarType] checks
// them.
type FixedVarTypeFields struct {
	// Priority is priority, integer, 0 <= val, 1..1. Spec: "Required. Priority
	// of setting (0=highest)"
	Priority Integer
	// Setpoint is setpoint, decimal, 1..1. Spec: "Required. The value specifies
	// a target var output interpreted as a signed percentage (-100 to 100). A
	// negative value refers to charging, whereas a positive one refers to
	// discharging. The value type is determined by the unit field."
	Setpoint Decimal
	// Unit is unit, [DERUnitEnumType], 1..1 (section 3.35). Spec: "Required.
	// Unit of the setpoint."
	Unit DERUnitEnumType
	// StartTime is startTime, dateTime, 0..1. Spec: "Optional. Time when this
	// setting becomes active." Set it to nil to leave the field absent.
	StartTime *DateTime
	// Duration is duration, decimal, 0..1. Spec: "Optional. Duration in seconds
	// that this setting is active." Set it to nil to leave the field absent.
	Duration *Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// FixedVarType is the OCPP 2.1 class FixedVarType. Section 2.52 gives it no
// description.
//
// Fields: priority (integer, 0 <= val, 1..1), setpoint (decimal, 1..1), unit
// ([DERUnitEnumType], 1..1), startTime (dateTime, 0..1), duration (decimal,
// 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value FixedVarType{} is not valid.
//
// Do not compare two FixedVarType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.52 FixedVarType.
type FixedVarType struct {
	priority   Integer
	setpoint   Decimal
	unit       DERUnitEnumType
	startTime  *DateTime
	duration   *Decimal
	customData *CustomDataType
}

// NewFixedVarType creates a new [FixedVarType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Priority is in the range "0 <= val" (section 2.52). A value out of the
//     range wraps [ErrInvalidValue].
//   - Unit is "Required" and is a [DERUnitEnumType] value (sections 2.52 and
//     3.35). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - Setpoint is -100 to 100 (section 2.52): "a signed percentage (-100 to
//     100)". Any other value wraps [ErrInvalidValue].
func NewFixedVarType(
	fields FixedVarTypeFields,
) (FixedVarType, error) {
	fixedVar := FixedVarType{
		priority:   fields.Priority,
		setpoint:   fields.Setpoint,
		unit:       fields.Unit,
		startTime:  copyPointer(fields.StartTime),
		duration:   copyPointer(fields.Duration),
		customData: copyPointer(fields.CustomData),
	}

	err := fixedVar.validate()
	if err != nil {
		return FixedVarType{}, err
	}

	return fixedVar, nil
}

// Priority returns priority (section 2.52).
func (f FixedVarType) Priority() Integer {
	return f.priority
}

// Setpoint returns setpoint (section 2.52).
func (f FixedVarType) Setpoint() Decimal {
	return f.setpoint
}

// Unit returns unit (section 2.52).
func (f FixedVarType) Unit() DERUnitEnumType {
	return f.unit
}

// StartTime returns a copy of startTime (section 2.52), or nil if the field is
// absent.
func (f FixedVarType) StartTime() *DateTime {
	return copyPointer(f.startTime)
}

// Duration returns a copy of duration (section 2.52), or nil if the field is
// absent.
func (f FixedVarType) Duration() *Decimal {
	return copyPointer(f.duration)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (f FixedVarType) CustomData() *CustomDataType {
	return copyPointer(f.customData)
}

// String returns a text form of the [FixedVarType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	FixedVarType{priority: 0, setpoint: -20, unit: PctMaxVar}
//
// The format may change between releases; do not parse it.
func (f FixedVarType) String() string {
	text := newClassText("FixedVarType")
	text.add("priority", f.priority.String())
	text.add("setpoint", f.setpoint.String())
	text.add("unit", f.unit.String())
	addOptional(text, "startTime", f.startTime)
	addOptional(text, "duration", f.duration)
	addOptional(text, "customData", f.customData)

	return text.String()
}

// validate reports whether the [FixedVarType] meets the rules of section 2.52
// and of the sections of its fields. It returns nil for every value from
// [NewFixedVarType]. validate never panics.
func (f FixedVarType) validate() error {
	return errors.Join(
		integerRange(
			"priority",
			nonNegativeType,
			nonNegativeRule,
			fixedVarSection,
			&f.priority,
			minNonNegative,
			math.MaxInt32,
		),
		requiredEnum(
			"unit",
			"DERUnitEnumType",
			f.unit,
			unitRule,
			fixedVarSection,
			"Enumerations 3.35",
		),
		decimalRange(
			"setpoint",
			decimalType,
			fixedVarSetpointRule,
			fixedVarSection,
			&f.setpoint,
			minSignedPercentText,
			maxPercentText,
		),
	)
}
