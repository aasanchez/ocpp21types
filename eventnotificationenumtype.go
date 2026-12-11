package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = EventNotificationEnumType("")

// EventNotificationEnumType is the OCPP 2.1 enumeration
// EventNotificationEnumType: "Specifies the event notification type of the
// message."
//
// Part 2 says that EventNotificationEnumType is used by:
// Common:VariableMonitoringType, notifyEvent:NotifyEventRequest.EventDataType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.38
// EventNotificationEnumType.
type EventNotificationEnumType string

// [EventNotificationEnumType] values, as defined in OCPP 2.1 Edition 2, Part
// 2, Enumerations, section 3.38.
const (
	// EventNotificationEnumTypeHardWiredNotification is
	// "HardWiredNotification": "The software implemented by the manufacturer
	// triggered a hardwired notification."
	EventNotificationEnumTypeHardWiredNotification EventNotificationEnumType = "HardWiredNotification"
	// EventNotificationEnumTypeHardWiredMonitor is "HardWiredMonitor":
	// "Triggered by a monitor, which is hardwired by the manufacturer."
	EventNotificationEnumTypeHardWiredMonitor EventNotificationEnumType = "HardWiredMonitor"
	// EventNotificationEnumTypePreconfiguredMonitor is "PreconfiguredMonitor":
	// "Triggered by a monitor, which is preconfigured by the manufacturer."
	EventNotificationEnumTypePreconfiguredMonitor EventNotificationEnumType = "PreconfiguredMonitor"
	// EventNotificationEnumTypeCustomMonitor is "CustomMonitor": "Triggered by
	// a monitor, which is set with the setvariablemonitoringrequest message by
	// the Charging Station Operator."
	EventNotificationEnumTypeCustomMonitor EventNotificationEnumType = "CustomMonitor"
)

// IsValid reports whether the value is one of the [EventNotificationEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.38.
func (e EventNotificationEnumType) IsValid() bool {
	switch e {
	case EventNotificationEnumTypeHardWiredNotification,
		EventNotificationEnumTypeHardWiredMonitor,
		EventNotificationEnumTypePreconfiguredMonitor,
		EventNotificationEnumTypeCustomMonitor:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (e EventNotificationEnumType) String() string {
	return string(e)
}

// ParseEventNotificationEnumType returns the [EventNotificationEnumType] whose
// value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.38. The match is case-sensitive and input is not
// trimmed. For example,
// ParseEventNotificationEnumType("HardWiredNotification") returns
// EventNotificationEnumTypeHardWiredNotification, but
// ParseEventNotificationEnumType("hardwirednotification") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     EventNotificationEnumType values of section 3.38.
func ParseEventNotificationEnumType(
	input string,
) (EventNotificationEnumType, error) {
	return parseEnum[EventNotificationEnumType](
		input,
		"EventNotificationEnumType",
		"Enumerations 3.38",
	)
}
