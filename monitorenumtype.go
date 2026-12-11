package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MonitorEnumType("")

// MonitorEnumType is the OCPP 2.1 enumeration MonitorEnumType.
//
// Part 2 says that MonitorEnumType is used by: Common:VariableMonitoringType,
// setVariableMonitoring:SetVariableMonitoringRequest.SetMonitoringDataType,
// setVariableMonitoring:SetVariableMonitoringResponse.SetMonitoringResultType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.65
// MonitorEnumType.
type MonitorEnumType string

// [MonitorEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.65.
const (
	// MonitorEnumTypeUpperThreshold is "UpperThreshold": "Triggers an event
	// notice when the actual value of the Variable rises above value."
	MonitorEnumTypeUpperThreshold MonitorEnumType = "UpperThreshold"
	// MonitorEnumTypeLowerThreshold is "LowerThreshold": "Triggers an event
	// notice when the actual value of the Variable drops below value."
	MonitorEnumTypeLowerThreshold MonitorEnumType = "LowerThreshold"
	// MonitorEnumTypeDelta is "Delta": "Triggers an event notice when the
	// actual value has changed more than plus or minus value since the time
	// that this monitor was set or since the last time this event notice was
	// sent, whichever was last. For variables that are not numeric, like
	// boolean, string or enumerations, a monitor of type Delta will trigger an
	// event notice whenever the variable changes, regardless of the value of
	// value."
	MonitorEnumTypeDelta MonitorEnumType = "Delta"
	// MonitorEnumTypePeriodic is "Periodic": "Triggers an event notice every
	// value seconds interval, starting from the time that this monitor was
	// set."
	MonitorEnumTypePeriodic MonitorEnumType = "Periodic"
	// MonitorEnumTypePeriodicClockAligned is "PeriodicClockAligned": "Triggers
	// an event notice every value seconds interval, starting from the nearest
	// clock-aligned interval after this monitor was set. For example, a value
	// of 900 will trigger event notices at 0, 15, 30 and 45 minutes after the
	// hour, every hour."
	MonitorEnumTypePeriodicClockAligned MonitorEnumType = "PeriodicClockAligned"
	// MonitorEnumTypeTargetDelta is "TargetDelta": "(2.1) Triggers an event
	// notice when the actual value differs from the target value more than
	// plus or minus value since the time that this monitor was set or since
	// the last time this event notice was sent, whichever was last. Behavior
	// of this type of monitor for a variable that is not numeric, is not
	// defined. Example: when target = 100, value = 10, then an event is
	// triggered when actual < 90 or actual > 110."
	MonitorEnumTypeTargetDelta MonitorEnumType = "TargetDelta"
	// MonitorEnumTypeTargetDeltaRelative is "TargetDeltaRelative": "(2.1)
	// Triggers an event notice when the actual value differs from the target
	// value more than plus or minus (value * target value) since the time that
	// this monitor was set or since the last time this event notice was sent,
	// whichever was last. Behavior of this type of monitor for a variable that
	// is not numeric, is not defined. Example: when target = 100, value = 0.1,
	// then an event is triggered when actual < 90 or actual > 110."
	MonitorEnumTypeTargetDeltaRelative MonitorEnumType = "TargetDeltaRelative"
)

// IsValid reports whether the value is one of the [MonitorEnumType] values in
// OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.65.
func (m MonitorEnumType) IsValid() bool {
	switch m {
	case MonitorEnumTypeUpperThreshold,
		MonitorEnumTypeLowerThreshold,
		MonitorEnumTypeDelta,
		MonitorEnumTypePeriodic,
		MonitorEnumTypePeriodicClockAligned,
		MonitorEnumTypeTargetDelta,
		MonitorEnumTypeTargetDeltaRelative:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MonitorEnumType) String() string {
	return string(m)
}

// ParseMonitorEnumType returns the [MonitorEnumType] whose value is exactly
// input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.65.
// The match is case-sensitive and input is not trimmed. For example,
// ParseMonitorEnumType("UpperThreshold") returns
// MonitorEnumTypeUpperThreshold, but ParseMonitorEnumType("upperthreshold")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MonitorEnumType values of section 3.65.
func ParseMonitorEnumType(
	input string,
) (MonitorEnumType, error) {
	return parseEnum[MonitorEnumType](
		input,
		"MonitorEnumType",
		"Enumerations 3.65",
	)
}
