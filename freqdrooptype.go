package ocpp21types

import (
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*FreqDroopType)(nil)

// freqDroopSection is the section of Part 2 that defines FreqDroopType.
const freqDroopSection = "Datatypes 2.54"

// FreqDroopTypeFields holds the validated fields of a [FreqDroopType] (section
// 2.54). Build each field with its own constructor; [NewFreqDroopType] checks
// them.
type FreqDroopTypeFields struct {
	// Priority is priority, integer, 0 <= val, 1..1. Spec: "Required. Priority
	// of setting (0=highest)"
	Priority Integer
	// OverFreq is overFreq, decimal, 1..1. Spec: "Required. Over-frequency
	// start of droop"
	OverFreq Decimal
	// UnderFreq is underFreq, decimal, 1..1. Spec: "Required. Under-frequency
	// start of droop"
	UnderFreq Decimal
	// OverDroop is overDroop, decimal, 1..1. Spec: "Required. Over-frequency
	// droop per unit, oFDroop"
	OverDroop Decimal
	// UnderDroop is underDroop, decimal, 1..1. Spec: "Required. Under-frequency
	// droop per unit, uFDroop"
	UnderDroop Decimal
	// ResponseTime is responseTime, decimal, 1..1. Spec: "Required. Open loop
	// response time in seconds"
	ResponseTime Decimal
	// StartTime is startTime, dateTime, 0..1. Spec: "Optional. Time when this
	// setting becomes active" Set it to nil to leave the field absent.
	StartTime *DateTime
	// Duration is duration, decimal, 0..1. Spec: "Optional. Duration in seconds
	// that this setting is active" Set it to nil to leave the field absent.
	Duration *Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// FreqDroopType is the OCPP 2.1 class FreqDroopType. Section 2.54 gives it no
// description.
//
// Fields: priority (integer, 0 <= val, 1..1), overFreq (decimal, 1..1),
// underFreq (decimal, 1..1), overDroop (decimal, 1..1), underDroop (decimal,
// 1..1), responseTime (decimal, 1..1), startTime (dateTime, 0..1), duration
// (decimal, 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value FreqDroopType{} is valid.
//
// Do not compare two FreqDroopType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.54 FreqDroopType.
type FreqDroopType struct {
	priority     Integer
	overFreq     Decimal
	underFreq    Decimal
	overDroop    Decimal
	underDroop   Decimal
	responseTime Decimal
	startTime    *DateTime
	duration     *Decimal
	customData   *CustomDataType
}

// NewFreqDroopType creates a new [FreqDroopType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Priority is in the range "0 <= val" (section 2.54). A value out of the
//     range wraps [ErrInvalidValue].
func NewFreqDroopType(
	fields FreqDroopTypeFields,
) (FreqDroopType, error) {
	freqDroop := FreqDroopType{
		priority:     fields.Priority,
		overFreq:     fields.OverFreq,
		underFreq:    fields.UnderFreq,
		overDroop:    fields.OverDroop,
		underDroop:   fields.UnderDroop,
		responseTime: fields.ResponseTime,
		startTime:    copyPointer(fields.StartTime),
		duration:     copyPointer(fields.Duration),
		customData:   copyPointer(fields.CustomData),
	}

	err := freqDroop.validate()
	if err != nil {
		return FreqDroopType{}, err
	}

	return freqDroop, nil
}

// Priority returns priority (section 2.54).
func (f FreqDroopType) Priority() Integer {
	return f.priority
}

// OverFreq returns overFreq (section 2.54).
func (f FreqDroopType) OverFreq() Decimal {
	return f.overFreq
}

// UnderFreq returns underFreq (section 2.54).
func (f FreqDroopType) UnderFreq() Decimal {
	return f.underFreq
}

// OverDroop returns overDroop (section 2.54).
func (f FreqDroopType) OverDroop() Decimal {
	return f.overDroop
}

// UnderDroop returns underDroop (section 2.54).
func (f FreqDroopType) UnderDroop() Decimal {
	return f.underDroop
}

// ResponseTime returns responseTime (section 2.54).
func (f FreqDroopType) ResponseTime() Decimal {
	return f.responseTime
}

// StartTime returns a copy of startTime (section 2.54), or nil if the field is
// absent.
func (f FreqDroopType) StartTime() *DateTime {
	return copyPointer(f.startTime)
}

// Duration returns a copy of duration (section 2.54), or nil if the field is
// absent.
func (f FreqDroopType) Duration() *Decimal {
	return copyPointer(f.duration)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (f FreqDroopType) CustomData() *CustomDataType {
	return copyPointer(f.customData)
}

// String returns a text form of the [FreqDroopType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	FreqDroopType{priority: 0, overFreq: 50.2, underFreq: 49.8,
//		overDroop: 0.05, underDroop: 0.05, responseTime: 2}
//
// The format may change between releases; do not parse it.
func (f FreqDroopType) String() string {
	text := newClassText("FreqDroopType")
	text.add("priority", f.priority.String())
	text.add("overFreq", f.overFreq.String())
	text.add("underFreq", f.underFreq.String())
	text.add("overDroop", f.overDroop.String())
	text.add("underDroop", f.underDroop.String())
	text.add("responseTime", f.responseTime.String())
	addOptional(text, "startTime", f.startTime)
	addOptional(text, "duration", f.duration)
	addOptional(text, "customData", f.customData)

	return text.String()
}

// validate reports whether the [FreqDroopType] meets the rules of section 2.54
// and of the sections of its fields. It returns nil for every value from
// [NewFreqDroopType]. validate never panics.
func (f FreqDroopType) validate() error {
	return integerRange(
		"priority",
		nonNegativeType,
		nonNegativeRule,
		freqDroopSection,
		&f.priority,
		minNonNegative,
		math.MaxInt32,
	)
}
