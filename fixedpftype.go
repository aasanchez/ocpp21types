package ocpp21types

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*FixedPFType)(nil)

// fixedPFSection is the section of Part 2 that defines FixedPFType.
const (
	// displacementRule is the description of displacement in section 2.50.
	displacementRule = "Required. Power factor, cos(phi), as value " +
		"between 0..1."
	fixedPFSection = "Datatypes 2.50"
)

// FixedPFTypeFields holds the validated fields of a [FixedPFType] (section
// 2.50). Build each field with its own constructor; [NewFixedPFType] checks
// them.
type FixedPFTypeFields struct {
	// Priority is priority, integer, 0 <= val, 1..1. Spec: "Required. Priority
	// of setting (0=highest)"
	Priority Integer
	// Displacement is displacement, decimal, 1..1. Spec: "Required. Power
	// factor, cos(phi), as value between 0..1."
	Displacement Decimal
	// Excitation is excitation, boolean, 1..1. Spec: "Required. True when
	// absorbing reactive power (under- excited), false when injecting reactive
	// power (over- excited)."
	Excitation bool
	// StartTime is startTime, dateTime, 0..1. Spec: "Optional. Time when this
	// setting becomes active" Set it to nil to leave the field absent.
	StartTime *DateTime
	// Duration is duration, decimal, 0..1. Spec: "Optional. Duration in seconds
	// that this setting is active." Set it to nil to leave the field absent.
	Duration *Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// FixedPFType is the OCPP 2.1 class FixedPFType. Section 2.50 gives it no
// description.
//
// Fields: priority (integer, 0 <= val, 1..1), displacement (decimal, 1..1),
// excitation (boolean, 1..1), startTime (dateTime, 0..1), duration (decimal,
// 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value FixedPFType{} is valid.
//
// Do not compare two FixedPFType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.50 FixedPFType.
type FixedPFType struct {
	priority     Integer
	displacement Decimal
	excitation   bool
	startTime    *DateTime
	duration     *Decimal
	customData   *CustomDataType
}

// NewFixedPFType creates a new [FixedPFType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Priority is in the range "0 <= val" (section 2.50). A value out of the
//     range wraps [ErrInvalidValue].
//   - Displacement is 0 to 1 (section 2.50): "Power factor, cos(phi), as
//     value between 0..1". Any other value wraps [ErrInvalidValue].
func NewFixedPFType(
	fields FixedPFTypeFields,
) (FixedPFType, error) {
	fixedPF := FixedPFType{
		priority:     fields.Priority,
		displacement: fields.Displacement,
		excitation:   fields.Excitation,
		startTime:    copyPointer(fields.StartTime),
		duration:     copyPointer(fields.Duration),
		customData:   copyPointer(fields.CustomData),
	}

	err := fixedPF.validate()
	if err != nil {
		return FixedPFType{}, err
	}

	return fixedPF, nil
}

// Priority returns priority (section 2.50).
func (f FixedPFType) Priority() Integer {
	return f.priority
}

// Displacement returns displacement (section 2.50).
func (f FixedPFType) Displacement() Decimal {
	return f.displacement
}

// Excitation returns excitation (section 2.50).
func (f FixedPFType) Excitation() bool {
	return f.excitation
}

// StartTime returns a copy of startTime (section 2.50), or nil if the field is
// absent.
func (f FixedPFType) StartTime() *DateTime {
	return copyPointer(f.startTime)
}

// Duration returns a copy of duration (section 2.50), or nil if the field is
// absent.
func (f FixedPFType) Duration() *Decimal {
	return copyPointer(f.duration)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (f FixedPFType) CustomData() *CustomDataType {
	return copyPointer(f.customData)
}

// String returns a text form of the [FixedPFType] for debugging. It lists each
// field that is set, in spec order, under its spec field name. For example:
//
//	FixedPFType{priority: 0, displacement: 0.95, excitation: true}
//
// The format may change between releases; do not parse it.
func (f FixedPFType) String() string {
	text := newClassText("FixedPFType")
	text.add("priority", f.priority.String())
	text.add("displacement", f.displacement.String())
	text.add("excitation", strconv.FormatBool(f.excitation))
	addOptional(text, "startTime", f.startTime)
	addOptional(text, "duration", f.duration)
	addOptional(text, "customData", f.customData)

	return text.String()
}

// validate reports whether the [FixedPFType] meets the rules of section 2.50
// and of the sections of its fields. It returns nil for every value from
// [NewFixedPFType]. validate never panics.
func (f FixedPFType) validate() error {
	return errors.Join(
		integerRange(
			"priority",
			nonNegativeType,
			nonNegativeRule,
			fixedPFSection,
			&f.priority,
			minNonNegative,
			math.MaxInt32,
		),
		decimalRange(
			"displacement",
			decimalType,
			displacementRule,
			fixedPFSection,
			&f.displacement,
			decimalZero,
			maxPowerFactorText,
		),
	)
}
