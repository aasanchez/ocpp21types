package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GridEventFaultEnumType("")

// GridEventFaultEnumType is the OCPP 2.1 enumeration GridEventFaultEnumType.
//
// Part 2 says that GridEventFaultEnumType is used by:
// notifyDERAlarm:NotifyDERAlarmRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.50
// GridEventFaultEnumType.
type GridEventFaultEnumType string

// [GridEventFaultEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.50.
const (
	// GridEventFaultEnumTypeCurrentImbalance is "CurrentImbalance": "Current
	// imbalance detected"
	GridEventFaultEnumTypeCurrentImbalance GridEventFaultEnumType = "CurrentImbalance"
	// GridEventFaultEnumTypeLocalEmergency is "LocalEmergency": "A local
	// emergency detected"
	GridEventFaultEnumTypeLocalEmergency GridEventFaultEnumType = "LocalEmergency"
	// GridEventFaultEnumTypeLowInputPower is "LowInputPower": "Low input power
	// detected"
	GridEventFaultEnumTypeLowInputPower GridEventFaultEnumType = "LowInputPower"
	// GridEventFaultEnumTypeOverCurrent is "OverCurrent": "Overcurrent
	// detected"
	GridEventFaultEnumTypeOverCurrent GridEventFaultEnumType = "OverCurrent"
	// GridEventFaultEnumTypeOverFrequency is "OverFrequency": "Over frequency
	// detected"
	GridEventFaultEnumTypeOverFrequency GridEventFaultEnumType = "OverFrequency"
	// GridEventFaultEnumTypeOverVoltage is "OverVoltage": "Over voltage
	// detected"
	GridEventFaultEnumTypeOverVoltage GridEventFaultEnumType = "OverVoltage"
	// GridEventFaultEnumTypePhaseRotation is "PhaseRotation": "Phase rotation
	// detected"
	GridEventFaultEnumTypePhaseRotation GridEventFaultEnumType = "PhaseRotation"
	// GridEventFaultEnumTypeRemoteEmergency is "RemoteEmergency": "A remote
	// emergency detected"
	GridEventFaultEnumTypeRemoteEmergency GridEventFaultEnumType = "RemoteEmergency"
	// GridEventFaultEnumTypeUnderFrequency is "UnderFrequency": "Under
	// frequency detected"
	GridEventFaultEnumTypeUnderFrequency GridEventFaultEnumType = "UnderFrequency"
	// GridEventFaultEnumTypeUnderVoltage is "UnderVoltage": "Under voltage
	// detected"
	GridEventFaultEnumTypeUnderVoltage GridEventFaultEnumType = "UnderVoltage"
	// GridEventFaultEnumTypeVoltageImbalance is "VoltageImbalance": "Voltage
	// imbalance detected"
	GridEventFaultEnumTypeVoltageImbalance GridEventFaultEnumType = "VoltageImbalance"
)

// IsValid reports whether the value is one of the [GridEventFaultEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.50.
func (g GridEventFaultEnumType) IsValid() bool {
	switch g {
	case GridEventFaultEnumTypeCurrentImbalance,
		GridEventFaultEnumTypeLocalEmergency,
		GridEventFaultEnumTypeLowInputPower,
		GridEventFaultEnumTypeOverCurrent,
		GridEventFaultEnumTypeOverFrequency,
		GridEventFaultEnumTypeOverVoltage,
		GridEventFaultEnumTypePhaseRotation,
		GridEventFaultEnumTypeRemoteEmergency,
		GridEventFaultEnumTypeUnderFrequency,
		GridEventFaultEnumTypeUnderVoltage,
		GridEventFaultEnumTypeVoltageImbalance:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (g GridEventFaultEnumType) String() string {
	return string(g)
}

// ParseGridEventFaultEnumType returns the [GridEventFaultEnumType] whose value
// is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.50. The match is case-sensitive and input is not trimmed. For
// example, ParseGridEventFaultEnumType("CurrentImbalance") returns
// GridEventFaultEnumTypeCurrentImbalance, but
// ParseGridEventFaultEnumType("currentimbalance") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     GridEventFaultEnumType values of section 3.50.
func ParseGridEventFaultEnumType(
	input string,
) (GridEventFaultEnumType, error) {
	return parseEnum[GridEventFaultEnumType](
		input,
		"GridEventFaultEnumType",
		"Enumerations 3.50",
	)
}
