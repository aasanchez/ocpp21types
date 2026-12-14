//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*RelativeTimeIntervalType)(nil)

// RelativeTimeIntervalTypeFields holds the validated fields of a
// [RelativeTimeIntervalType] (section 2.83). Build each field with its own
// constructor.
type RelativeTimeIntervalTypeFields struct {
	// Start is start, integer, 1..1. Spec: "Required. Start of the interval, in
	// seconds from NOW."
	Start Integer
	// Duration is duration, integer, 0..1. Spec: "Optional. Duration of the
	// interval, in seconds." Set it to nil to leave the field absent.
	Duration *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// RelativeTimeIntervalType is the OCPP 2.1 class RelativeTimeIntervalType.
// Section 2.83 gives it no description.
//
// Fields: start (integer, 1..1), duration (integer, 0..1) and customData
// ([CustomDataType], 0..1).
//
// Section 2.83 states no rule beyond the field types, so every
// RelativeTimeIntervalType, including the zero value
// RelativeTimeIntervalType{}, is valid.
//
// Do not compare two RelativeTimeIntervalType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.83
// RelativeTimeIntervalType.
type RelativeTimeIntervalType struct {
	start      Integer
	duration   *Integer
	customData *CustomDataType
}

// NewRelativeTimeIntervalType creates a new [RelativeTimeIntervalType] from
// validated fields (section 2.83). It cannot fail: section 2.83 states no rule
// beyond the field types, which the field constructors check.
func NewRelativeTimeIntervalType(
	fields RelativeTimeIntervalTypeFields,
) RelativeTimeIntervalType {
	return RelativeTimeIntervalType{
		start:      fields.Start,
		duration:   copyPointer(fields.Duration),
		customData: copyPointer(fields.CustomData),
	}
}

// Start returns start (section 2.83).
func (r RelativeTimeIntervalType) Start() Integer {
	return r.start
}

// Duration returns a copy of duration (section 2.83), or nil if the field is
// absent.
func (r RelativeTimeIntervalType) Duration() *Integer {
	return copyPointer(r.duration)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (r RelativeTimeIntervalType) CustomData() *CustomDataType {
	return copyPointer(r.customData)
}

// String returns a text form of the [RelativeTimeIntervalType] for debugging.
// It lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	RelativeTimeIntervalType{start: 0, duration: 3600}
//
// The format may change between releases; do not parse it.
func (r RelativeTimeIntervalType) String() string {
	text := newClassText("RelativeTimeIntervalType")
	text.add("start", r.start.String())
	addOptional(text, "duration", r.duration)
	addOptional(text, "customData", r.customData)

	return text.String()
}
