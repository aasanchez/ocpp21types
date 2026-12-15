//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*LogParametersType)(nil)

// LogParametersTypeFields holds the validated fields of a [LogParametersType]
// (section 2.65). Build each field with its own constructor.
type LogParametersTypeFields struct {
	// RemoteLocation is remoteLocation, string[0..2000], 1..1. Spec: "Required.
	// The URL of the location at the remote system where the log should be
	// stored."
	RemoteLocation String2000
	// OldestTimestamp is oldestTimestamp, dateTime, 0..1. Spec: "Optional. This
	// contains the date and time of the oldest logging information to include
	// in the diagnostics." Set it to nil to leave the field absent.
	OldestTimestamp *DateTime
	// LatestTimestamp is latestTimestamp, dateTime, 0..1. Spec: "Optional. This
	// contains the date and time of the latest logging information to include
	// in the diagnostics." Set it to nil to leave the field absent.
	LatestTimestamp *DateTime
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// LogParametersType is the OCPP 2.1 class LogParametersType: "Generic class
// for the configuration of logging entries."
//
// Fields: remoteLocation (string[0..2000], 1..1), oldestTimestamp (dateTime,
// 0..1), latestTimestamp (dateTime, 0..1) and customData ([CustomDataType],
// 0..1).
//
// Section 2.65 states no rule beyond the field types, so every
// LogParametersType, including the zero value LogParametersType{}, is valid.
//
// Do not compare two LogParametersType values with ==: each optional field is
// a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.65 LogParametersType.
type LogParametersType struct {
	remoteLocation  String2000
	oldestTimestamp *DateTime
	latestTimestamp *DateTime
	customData      *CustomDataType
}

// NewLogParametersType creates a new [LogParametersType] from validated fields
// (section 2.65). It cannot fail: section 2.65 states no rule beyond the field
// types, which the field constructors check.
func NewLogParametersType(fields LogParametersTypeFields) LogParametersType {
	return LogParametersType{
		remoteLocation:  fields.RemoteLocation,
		oldestTimestamp: copyPointer(fields.OldestTimestamp),
		latestTimestamp: copyPointer(fields.LatestTimestamp),
		customData:      copyPointer(fields.CustomData),
	}
}

// RemoteLocation returns remoteLocation (section 2.65).
func (l LogParametersType) RemoteLocation() String2000 {
	return l.remoteLocation
}

// OldestTimestamp returns a copy of oldestTimestamp (section 2.65), or nil if
// the field is absent.
func (l LogParametersType) OldestTimestamp() *DateTime {
	return copyPointer(l.oldestTimestamp)
}

// LatestTimestamp returns a copy of latestTimestamp (section 2.65), or nil if
// the field is absent.
func (l LogParametersType) LatestTimestamp() *DateTime {
	return copyPointer(l.latestTimestamp)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (l LogParametersType) CustomData() *CustomDataType {
	return copyPointer(l.customData)
}

// String returns a text form of the [LogParametersType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	LogParametersType{remoteLocation: https://example.com/logs,
//		oldestTimestamp: 2026-12-01T00:00:00Z}
//
// The format may change between releases; do not parse it.
func (l LogParametersType) String() string {
	text := newClassText("LogParametersType")
	text.add("remoteLocation", l.remoteLocation.String())
	addOptional(text, "oldestTimestamp", l.oldestTimestamp)
	addOptional(text, "latestTimestamp", l.latestTimestamp)
	addOptional(text, "customData", l.customData)

	return text.String()
}
