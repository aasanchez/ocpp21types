package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*LimitMaxDischargeType)(nil)

// limitMaxDischargeSection is the section of Part 2 that defines
// LimitMaxDischargeType.
const (
	// pctMaxDischargePowerRule is the part of the description of
	// pctMaxDischargePower in section 2.64 that gives its range.
	pctMaxDischargePowerRule = "The value specifies a percentage (0 to " +
		"100) of the rated maximum discharge power of EV."
	limitMaxDischargeSection = "Datatypes 2.64"
)

// LimitMaxDischargeTypeFields holds the validated fields of a
// [LimitMaxDischargeType] (section 2.64). Build each field with its own
// constructor; [NewLimitMaxDischargeType] checks them.
type LimitMaxDischargeTypeFields struct {
	// Priority is priority, integer, 0 <= val, 1..1. Spec: "Required. Priority
	// of setting (0=highest)"
	Priority Integer
	// PctMaxDischargePower is pctMaxDischargePower, decimal, 0..1. Spec:
	// "Optional. Only for PowerMonitoring. The value specifies a percentage (0
	// to 100) of the rated maximum discharge power of EV. The PowerMonitoring
	// curve becomes active when power exceeds this percentage." Set it to nil
	// to leave the field absent.
	PctMaxDischargePower *Decimal
	// StartTime is startTime, dateTime, 0..1. Spec: "Optional. Time when this
	// setting becomes active" Set it to nil to leave the field absent.
	StartTime *DateTime
	// Duration is duration, decimal, 0..1. Spec: "Optional. Duration in seconds
	// that this setting is active" Set it to nil to leave the field absent.
	Duration *Decimal
	// PowerMonitoringMustTrip is powerMonitoringMustTrip, [DERCurveType], 0..1
	// (section 2.37). Spec: "Optional. The curve is an interpolation of data
	// points where the x-axis values are time in seconds and the y-axis values
	// refer to the percentage value of the rated EVMaximumDischargePower,
	// reported in the ChargeParameterDiscoveryRequest message. The value lies
	// between 0 and 100. The curve is activated when the power value measured
	// via the ExternalMeter value reported in the ChargeLoopRes is higher than
	// the pctMaxDischargePower defined above. If the power does not stay within
	// the defined curve for the respective time period, the EV must trip." Set
	// it to nil to leave the field absent.
	PowerMonitoringMustTrip *DERCurveType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// LimitMaxDischargeType is the OCPP 2.1 class LimitMaxDischargeType. Section
// 2.64 gives it no description.
//
// Fields: priority (integer, 0 <= val, 1..1), pctMaxDischargePower (decimal,
// 0..1), startTime (dateTime, 0..1), duration (decimal, 0..1),
// powerMonitoringMustTrip ([DERCurveType], 0..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value LimitMaxDischargeType{} is valid.
//
// Do not compare two LimitMaxDischargeType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.64
// LimitMaxDischargeType, with errata 2026-09, item 2.28.
type LimitMaxDischargeType struct {
	priority                Integer
	pctMaxDischargePower    *Decimal
	startTime               *DateTime
	duration                *Decimal
	powerMonitoringMustTrip *DERCurveType
	customData              *CustomDataType
}

// NewLimitMaxDischargeType creates a new [LimitMaxDischargeType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Priority is in the range "0 <= val" (section 2.64). A value out of the
//     range wraps [ErrInvalidValue].
//   - PowerMonitoringMustTrip, when set, meets the rules of [DERCurveType]
//     (section 2.37). The Field of its error starts with
//     "powerMonitoringMustTrip.".
//   - PctMaxDischargePower, when set, is 0 to 100 (section 2.64): "a
//     percentage (0 to 100)". Any other value wraps [ErrInvalidValue]. Errata
//     2026-09, item 2.28 says it "Should be treated as required"; that is
//     advice, so an absent value is not an error.
func NewLimitMaxDischargeType(
	fields LimitMaxDischargeTypeFields,
) (LimitMaxDischargeType, error) {
	limitMaxDischarge := LimitMaxDischargeType{
		priority:                fields.Priority,
		pctMaxDischargePower:    copyPointer(fields.PctMaxDischargePower),
		startTime:               copyPointer(fields.StartTime),
		duration:                copyPointer(fields.Duration),
		powerMonitoringMustTrip: copyPointer(fields.PowerMonitoringMustTrip),
		customData:              copyPointer(fields.CustomData),
	}

	err := limitMaxDischarge.validate()
	if err != nil {
		return LimitMaxDischargeType{}, err
	}

	return limitMaxDischarge, nil
}

// Priority returns priority (section 2.64).
func (l LimitMaxDischargeType) Priority() Integer {
	return l.priority
}

// PctMaxDischargePower returns a copy of pctMaxDischargePower (section 2.64),
// or nil if the field is absent.
func (l LimitMaxDischargeType) PctMaxDischargePower() *Decimal {
	return copyPointer(l.pctMaxDischargePower)
}

// StartTime returns a copy of startTime (section 2.64), or nil if the field is
// absent.
func (l LimitMaxDischargeType) StartTime() *DateTime {
	return copyPointer(l.startTime)
}

// Duration returns a copy of duration (section 2.64), or nil if the field is
// absent.
func (l LimitMaxDischargeType) Duration() *Decimal {
	return copyPointer(l.duration)
}

// PowerMonitoringMustTrip returns a copy of powerMonitoringMustTrip (section
// 2.64), or nil if the field is absent.
func (l LimitMaxDischargeType) PowerMonitoringMustTrip() *DERCurveType {
	return copyPointer(l.powerMonitoringMustTrip)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (l LimitMaxDischargeType) CustomData() *CustomDataType {
	return copyPointer(l.customData)
}

// String returns a text form of the [LimitMaxDischargeType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	LimitMaxDischargeType{priority: 0, pctMaxDischargePower: 50}
//
// The format may change between releases; do not parse it.
func (l LimitMaxDischargeType) String() string {
	text := newClassText("LimitMaxDischargeType")
	text.add("priority", l.priority.String())
	addOptional(text, "pctMaxDischargePower", l.pctMaxDischargePower)
	addOptional(text, "startTime", l.startTime)
	addOptional(text, "duration", l.duration)
	addOptional(text, "powerMonitoringMustTrip", l.powerMonitoringMustTrip)
	addOptional(text, "customData", l.customData)

	return text.String()
}

// validate reports whether the [LimitMaxDischargeType] meets the rules of
// section 2.64 and of the sections of its fields. It returns nil for every
// value from [NewLimitMaxDischargeType]. validate never panics.
func (l LimitMaxDischargeType) validate() error {
	return errors.Join(
		integerRange(
			"priority",
			nonNegativeType,
			nonNegativeRule,
			limitMaxDischargeSection,
			&l.priority,
			minNonNegative,
			math.MaxInt32,
		),
		optionalClass("powerMonitoringMustTrip", l.powerMonitoringMustTrip),
		decimalRange(
			"pctMaxDischargePower",
			decimalType,
			pctMaxDischargePowerRule,
			limitMaxDischargeSection,
			l.pctMaxDischargePower,
			decimalZero,
			maxPercentText,
		),
	)
}
