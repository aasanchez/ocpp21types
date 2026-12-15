package ocpp21types

import (
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*EnterServiceType)(nil)

// enterServiceSection is the section of Part 2 that defines EnterServiceType.
const enterServiceSection = "Datatypes 2.39"

// EnterServiceTypeFields holds the validated fields of an [EnterServiceType]
// (section 2.39). Build each field with its own constructor;
// [NewEnterServiceType] checks them.
type EnterServiceTypeFields struct {
	// Priority is priority, integer, 0 <= val, 1..1. Spec: "Required. Priority
	// of setting (0=highest)"
	Priority Integer
	// HighVoltage is highVoltage, decimal, 1..1. Spec: "Required. Enter service
	// voltage high"
	HighVoltage Decimal
	// LowVoltage is lowVoltage, decimal, 1..1. Spec: "Required. Enter service
	// voltage low"
	LowVoltage Decimal
	// HighFreq is highFreq, decimal, 1..1. Spec: "Required. Enter service
	// frequency high"
	HighFreq Decimal
	// LowFreq is lowFreq, decimal, 1..1. Spec: "Required. Enter service
	// frequency low"
	LowFreq Decimal
	// Delay is delay, decimal, 0..1. Spec: "Optional. Enter service delay" Set
	// it to nil to leave the field absent.
	Delay *Decimal
	// RandomDelay is randomDelay, decimal, 0..1. Spec: "Optional. Enter service
	// randomized delay" Set it to nil to leave the field absent.
	RandomDelay *Decimal
	// RampRate is rampRate, decimal, 0..1. Spec: "Optional. Enter service ramp
	// rate in seconds" Set it to nil to leave the field absent.
	RampRate *Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// EnterServiceType is the OCPP 2.1 class EnterServiceType. Section 2.39 gives
// it no description.
//
// Fields: priority (integer, 0 <= val, 1..1), highVoltage (decimal, 1..1),
// lowVoltage (decimal, 1..1), highFreq (decimal, 1..1), lowFreq (decimal,
// 1..1), delay (decimal, 0..1), randomDelay (decimal, 0..1), rampRate
// (decimal, 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value EnterServiceType{} is valid.
//
// Do not compare two EnterServiceType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.39 EnterServiceType.
type EnterServiceType struct {
	priority    Integer
	highVoltage Decimal
	lowVoltage  Decimal
	highFreq    Decimal
	lowFreq     Decimal
	delay       *Decimal
	randomDelay *Decimal
	rampRate    *Decimal
	customData  *CustomDataType
}

// NewEnterServiceType creates a new [EnterServiceType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Priority is in the range "0 <= val" (section 2.39). A value out of the
//     range wraps [ErrInvalidValue].
func NewEnterServiceType(
	fields EnterServiceTypeFields,
) (EnterServiceType, error) {
	enterService := EnterServiceType{
		priority:    fields.Priority,
		highVoltage: fields.HighVoltage,
		lowVoltage:  fields.LowVoltage,
		highFreq:    fields.HighFreq,
		lowFreq:     fields.LowFreq,
		delay:       copyPointer(fields.Delay),
		randomDelay: copyPointer(fields.RandomDelay),
		rampRate:    copyPointer(fields.RampRate),
		customData:  copyPointer(fields.CustomData),
	}

	err := enterService.validate()
	if err != nil {
		return EnterServiceType{}, err
	}

	return enterService, nil
}

// Priority returns priority (section 2.39).
func (e EnterServiceType) Priority() Integer {
	return e.priority
}

// HighVoltage returns highVoltage (section 2.39).
func (e EnterServiceType) HighVoltage() Decimal {
	return e.highVoltage
}

// LowVoltage returns lowVoltage (section 2.39).
func (e EnterServiceType) LowVoltage() Decimal {
	return e.lowVoltage
}

// HighFreq returns highFreq (section 2.39).
func (e EnterServiceType) HighFreq() Decimal {
	return e.highFreq
}

// LowFreq returns lowFreq (section 2.39).
func (e EnterServiceType) LowFreq() Decimal {
	return e.lowFreq
}

// Delay returns a copy of delay (section 2.39), or nil if the field is absent.
func (e EnterServiceType) Delay() *Decimal {
	return copyPointer(e.delay)
}

// RandomDelay returns a copy of randomDelay (section 2.39), or nil if the
// field is absent.
func (e EnterServiceType) RandomDelay() *Decimal {
	return copyPointer(e.randomDelay)
}

// RampRate returns a copy of rampRate (section 2.39), or nil if the field is
// absent.
func (e EnterServiceType) RampRate() *Decimal {
	return copyPointer(e.rampRate)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (e EnterServiceType) CustomData() *CustomDataType {
	return copyPointer(e.customData)
}

// String returns a text form of the [EnterServiceType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	EnterServiceType{priority: 0, highVoltage: 253, lowVoltage: 207,
//		highFreq: 50.1, lowFreq: 47.5}
//
// The format may change between releases; do not parse it.
func (e EnterServiceType) String() string {
	text := newClassText("EnterServiceType")
	text.add("priority", e.priority.String())
	text.add("highVoltage", e.highVoltage.String())
	text.add("lowVoltage", e.lowVoltage.String())
	text.add("highFreq", e.highFreq.String())
	text.add("lowFreq", e.lowFreq.String())
	addOptional(text, "delay", e.delay)
	addOptional(text, "randomDelay", e.randomDelay)
	addOptional(text, "rampRate", e.rampRate)
	addOptional(text, "customData", e.customData)

	return text.String()
}

// validate reports whether the [EnterServiceType] meets the rules of section
// 2.39 and of the sections of its fields. It returns nil for every value from
// [NewEnterServiceType]. validate never panics.
func (e EnterServiceType) validate() error {
	return integerRange(
		"priority",
		nonNegativeType,
		nonNegativeRule,
		enterServiceSection,
		&e.priority,
		minNonNegative,
		math.MaxInt32,
	)
}
