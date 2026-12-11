package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ControlModeEnumType("")

// ControlModeEnumType is the OCPP 2.1 enumeration ControlModeEnumType: "(2.1)
// ISO 15118-20 service parameter for control mode"
//
// Part 2 says that ControlModeEnumType is used by: Common:ChargingNeedsType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.25
// ControlModeEnumType.
type ControlModeEnumType string

// [ControlModeEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.25.
const (
	// ControlModeEnumTypeScheduledControl is "ScheduledControl": "Scheduled
	// control mode, EVSE provides up to three schedules for EV to choose from.
	// EV follows the selected schedule."
	ControlModeEnumTypeScheduledControl ControlModeEnumType = "ScheduledControl"
	// ControlModeEnumTypeDynamicControl is "DynamicControl": "Dynamic control
	// mode, EVSE executes a single schedule by sending setpoints to EV at
	// every interval."
	ControlModeEnumTypeDynamicControl ControlModeEnumType = "DynamicControl"
)

// IsValid reports whether the value is one of the [ControlModeEnumType] values
// in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.25.
func (c ControlModeEnumType) IsValid() bool {
	switch c {
	case ControlModeEnumTypeScheduledControl,
		ControlModeEnumTypeDynamicControl:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ControlModeEnumType) String() string {
	return string(c)
}

// ParseControlModeEnumType returns the [ControlModeEnumType] whose value is
// exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.25. The match is case-sensitive and input is not trimmed. For
// example, ParseControlModeEnumType("ScheduledControl") returns
// ControlModeEnumTypeScheduledControl, but
// ParseControlModeEnumType("scheduledcontrol") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ControlModeEnumType values of section 3.25.
func ParseControlModeEnumType(
	input string,
) (ControlModeEnumType, error) {
	return parseEnum[ControlModeEnumType](
		input,
		"ControlModeEnumType",
		"Enumerations 3.25",
	)
}
