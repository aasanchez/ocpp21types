package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*PeriodicEventStreamParamsType)(nil)

// periodicEventStreamParamsSection is the section of Part 2 that defines
// PeriodicEventStreamParamsType.
const periodicEventStreamParamsSection = "Datatypes 2.75"

// PeriodicEventStreamParamsTypeFields holds the validated fields of a
// [PeriodicEventStreamParamsType] (section 2.75). Build each field with its
// own constructor; [NewPeriodicEventStreamParamsType] checks them.
type PeriodicEventStreamParamsTypeFields struct {
	// Interval is interval, integer, 0 <= val, 0..1. Spec: "Optional. Time
	// in seconds after which stream data is sent." Set it to nil to leave
	// the field absent.
	Interval *Integer
	// Values is values, integer, 0 <= val, 0..1. Spec: "Optional. Number of
	// items to be sent together in stream." Set it to nil to leave the
	// field absent.
	Values *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// PeriodicEventStreamParamsType is the OCPP 2.1 class
// PeriodicEventStreamParamsType. Section 2.75 gives it no description; it
// holds the parameters of a periodic event stream.
//
// Fields: interval (integer, 0 <= val, 0..1), values (integer, 0 <= val,
// 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value PeriodicEventStreamParamsType{} is valid: every field is
// optional.
//
// Do not compare two PeriodicEventStreamParamsType values with ==: each
// optional field is a pointer to a private copy. Compare the accessors one
// by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.75
// PeriodicEventStreamParamsType.
type PeriodicEventStreamParamsType struct {
	interval   *Integer
	values     *Integer
	customData *CustomDataType
}

// NewPeriodicEventStreamParamsType creates a new
// [PeriodicEventStreamParamsType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Interval, when set, is at least 0 ("integer, 0 <= val", section
//     2.75). A value below 0 wraps [ErrInvalidValue].
//   - Values, when set, is at least 0, with the same error.
func NewPeriodicEventStreamParamsType(
	fields PeriodicEventStreamParamsTypeFields,
) (PeriodicEventStreamParamsType, error) {
	params := PeriodicEventStreamParamsType{
		interval:   copyPointer(fields.Interval),
		values:     copyPointer(fields.Values),
		customData: copyPointer(fields.CustomData),
	}

	err := params.validate()
	if err != nil {
		return PeriodicEventStreamParamsType{}, err
	}

	return params, nil
}

// Interval returns a copy of interval (section 2.75), or nil if the field
// is absent.
func (p PeriodicEventStreamParamsType) Interval() *Integer {
	return copyPointer(p.interval)
}

// Values returns a copy of values (section 2.75), or nil if the field is
// absent.
func (p PeriodicEventStreamParamsType) Values() *Integer {
	return copyPointer(p.values)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (p PeriodicEventStreamParamsType) CustomData() *CustomDataType {
	return copyPointer(p.customData)
}

// String returns a text form of the [PeriodicEventStreamParamsType] for
// debugging. It lists each field that is set, in spec order, under its
// spec field name. For example:
//
//	PeriodicEventStreamParamsType{interval: 60, values: 10}
//
// The format may change between releases; do not parse it.
func (p PeriodicEventStreamParamsType) String() string {
	text := newClassText("PeriodicEventStreamParamsType")
	addOptional(text, "interval", p.interval)
	addOptional(text, "values", p.values)
	addOptional(text, "customData", p.customData)

	return text.String()
}

// validate reports whether the [PeriodicEventStreamParamsType] meets the
// rules of section 2.75. It returns nil for every value from
// [NewPeriodicEventStreamParamsType] and for the zero value
// PeriodicEventStreamParamsType{}. validate never panics.
func (p PeriodicEventStreamParamsType) validate() error {
	return errors.Join(
		integerRange(
			"interval",
			nonNegativeType,
			nonNegativeRule,
			periodicEventStreamParamsSection,
			p.interval,
			minNonNegative,
			math.MaxInt32,
		),
		integerRange(
			"values",
			nonNegativeType,
			nonNegativeRule,
			periodicEventStreamParamsSection,
			p.values,
			minNonNegative,
			math.MaxInt32,
		),
	)
}
