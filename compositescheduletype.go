package ocpp21types

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CompositeScheduleType)(nil)

const (
	// compositeScheduleSection is the section of Part 2 that defines
	// CompositeScheduleType.
	compositeScheduleSection = "Datatypes 2.27"
	// compositeScheduleChargingRateUnitRule is the description of
	// chargingRateUnit in section 2.27.
	compositeScheduleChargingRateUnitRule = "Required."
	// compositeScheduleChargingSchedulePeriodRule is the description of
	// chargingSchedulePeriod in section 2.27, with its cardinality.
	compositeScheduleChargingSchedulePeriodRule = "Required. List of " +
		"ChargingSchedulePeriod elements defining maximum power or " +
		"current over time. [cardinality 1..*]"
	// compositeScheduleChargingSchedulePeriodField is the spec name of the
	// field chargingSchedulePeriod.
	compositeScheduleChargingSchedulePeriodField = "chargingSchedulePeriod"
)

// CompositeScheduleTypeFields holds the validated fields of a
// [CompositeScheduleType] (section 2.27). Build each field with its own
// constructor; [NewCompositeScheduleType] checks them.
type CompositeScheduleTypeFields struct {
	// EvseId is evseId, integer, 0 <= val, 1..1. Spec: "Required."
	EvseId Integer
	// Duration is duration, integer, 1..1. Spec: "Required."
	Duration Integer
	// ScheduleStart is scheduleStart, dateTime, 1..1. Spec: "Required."
	ScheduleStart DateTime
	// ChargingRateUnit is chargingRateUnit, [ChargingRateUnitEnumType], 1..1
	// (section 3.17). Spec: "Required."
	ChargingRateUnit ChargingRateUnitEnumType
	// ChargingSchedulePeriod is chargingSchedulePeriod,
	// [ChargingSchedulePeriodType], 1..* (section 2.18). Spec: "Required. List
	// of ChargingSchedulePeriod elements defining maximum power or current over
	// time."
	ChargingSchedulePeriod []ChargingSchedulePeriodType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// CompositeScheduleType is the OCPP 2.1 class CompositeScheduleType. Section
// 2.27 gives it no description.
//
// Fields: evseId (integer, 0 <= val, 1..1), duration (integer, 1..1),
// scheduleStart (dateTime, 1..1), chargingRateUnit
// ([ChargingRateUnitEnumType], 1..1), chargingSchedulePeriod
// ([ChargingSchedulePeriodType], 1..*) and customData ([CustomDataType],
// 0..1).
//
// The zero value CompositeScheduleType{} is not valid.
//
// CompositeScheduleType holds a list, so == does not compile for it. Compare
// the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.27
// CompositeScheduleType.
type CompositeScheduleType struct {
	evseId                 Integer
	duration               Integer
	scheduleStart          DateTime
	chargingRateUnit       ChargingRateUnitEnumType
	chargingSchedulePeriod []ChargingSchedulePeriodType
	customData             *CustomDataType
}

// NewCompositeScheduleType creates a new [CompositeScheduleType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - EvseId is in the range "0 <= val" (section 2.27). A value out of the
//     range wraps [ErrInvalidValue].
//   - ChargingRateUnit is "Required" and is a [ChargingRateUnitEnumType] value
//     (sections 2.27 and 3.17). An empty value wraps [ErrEmptyValue]; any
//     other value wraps [ErrInvalidValue].
//   - ChargingSchedulePeriod has at least one item (section 2.27, cardinality
//     1..*). An empty list wraps ErrEmptyValue.
//   - Each item of ChargingSchedulePeriod meets the rules of
//     [ChargingSchedulePeriodType] (section 2.18). The Field of each error
//     starts with "chargingSchedulePeriod[i].".
//   - ChargingRateUnit is W when an item of ChargingSchedulePeriod has
//     OperationMode LocalFrequency (section 2.18): "chargingRateUnit must be
//     W for LocalFrequency control". Otherwise the error wraps
//     [ErrInvalidValue].
func NewCompositeScheduleType(
	fields CompositeScheduleTypeFields,
) (CompositeScheduleType, error) {
	compositeSchedule := CompositeScheduleType{
		evseId:                 fields.EvseId,
		duration:               fields.Duration,
		scheduleStart:          fields.ScheduleStart,
		chargingRateUnit:       fields.ChargingRateUnit,
		chargingSchedulePeriod: cloneList(fields.ChargingSchedulePeriod),
		customData:             copyPointer(fields.CustomData),
	}

	err := compositeSchedule.validate()
	if err != nil {
		return CompositeScheduleType{}, err
	}

	return compositeSchedule, nil
}

// EvseId returns evseId (section 2.27).
func (c CompositeScheduleType) EvseId() Integer {
	return c.evseId
}

// Duration returns duration (section 2.27).
func (c CompositeScheduleType) Duration() Integer {
	return c.duration
}

// ScheduleStart returns scheduleStart (section 2.27).
func (c CompositeScheduleType) ScheduleStart() DateTime {
	return c.scheduleStart
}

// ChargingRateUnit returns chargingRateUnit (section 2.27).
func (c CompositeScheduleType) ChargingRateUnit() ChargingRateUnitEnumType {
	return c.chargingRateUnit
}

// ChargingSchedulePeriod returns a copy of chargingSchedulePeriod (section
// 2.27). A change to the returned slice does not change the
// [CompositeScheduleType].
func (c CompositeScheduleType) ChargingSchedulePeriod() []ChargingSchedulePeriodType {
	return slices.Clone(c.chargingSchedulePeriod)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c CompositeScheduleType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [CompositeScheduleType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	CompositeScheduleType{evseId: 1, duration: 3600,
//		scheduleStart: 2026-01-02T03:04:05Z, chargingRateUnit: W,
//		chargingSchedulePeriod: [2 items]}
//
// The format may change between releases; do not parse it.
func (c CompositeScheduleType) String() string {
	text := newClassText("CompositeScheduleType")
	text.add("evseId", c.evseId.String())
	text.add("duration", c.duration.String())
	text.add("scheduleStart", c.scheduleStart.String())
	text.add("chargingRateUnit", c.chargingRateUnit.String())
	text.list(
		compositeScheduleChargingSchedulePeriodField,
		len(c.chargingSchedulePeriod),
	)
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [CompositeScheduleType] meets the rules of
// section 2.27 and of the sections of its fields. It returns nil for every
// value from [NewCompositeScheduleType]. validate never panics.
func (c CompositeScheduleType) validate() error {
	return errors.Join(
		integerRange(
			"evseId",
			nonNegativeType,
			nonNegativeRule,
			compositeScheduleSection,
			&c.evseId,
			minNonNegative,
			math.MaxInt32,
		),
		requiredEnum(
			"chargingRateUnit",
			"ChargingRateUnitEnumType",
			c.chargingRateUnit,
			compositeScheduleChargingRateUnitRule,
			compositeScheduleSection,
			"Enumerations 3.17",
		),
		c.checkChargingSchedulePeriodCount(),
		classItems(
			compositeScheduleChargingSchedulePeriodField,
			c.chargingSchedulePeriod,
		),
		localFrequencyUnit(c.chargingRateUnit, c.chargingSchedulePeriod),
	)
}

// checkChargingSchedulePeriodCount reports whether chargingSchedulePeriod has
// at least one item (cardinality 1..*).
func (c CompositeScheduleType) checkChargingSchedulePeriodCount() error {
	count := len(c.chargingSchedulePeriod)
	if count == noLength {
		return emptyValue(
			compositeScheduleChargingSchedulePeriodField,
			"ChargingSchedulePeriodType",
			compositeScheduleChargingSchedulePeriodRule,
			compositeScheduleSection,
		)
	}

	return nil
}
