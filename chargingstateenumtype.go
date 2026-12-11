package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingStateEnumType("")

// ChargingStateEnumType is the OCPP 2.1 enumeration ChargingStateEnumType:
// "The state of the charging process."
//
// Part 2 says that ChargingStateEnumType is used by: Common:TransactionType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.18
// ChargingStateEnumType.
type ChargingStateEnumType string

// [ChargingStateEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.18.
const (
	// ChargingStateEnumTypeEVConnected is "EVConnected": "There is a
	// connection between EV and EVSE, in case the protocol used between EV and
	// the Charging Station can detect a connection, the protocol needs to
	// detect this for the state to become active. The connection can either be
	// wired or wireless. Authorization is required to proceed to state
	// Charging."
	ChargingStateEnumTypeEVConnected ChargingStateEnumType = "EVConnected"
	// ChargingStateEnumTypeCharging is "Charging": "The contactor of the
	// Connector is closed and energy is flowing to between EVSE and EV."
	ChargingStateEnumTypeCharging ChargingStateEnumType = "Charging"
	// ChargingStateEnumTypeSuspendedEV is "SuspendedEV": "When the EV is
	// connected to the EVSE and the EVSE is offering energy but the EV is not
	// taking any energy."
	ChargingStateEnumTypeSuspendedEV ChargingStateEnumType = "SuspendedEV"
	// ChargingStateEnumTypeSuspendedEVSE is "SuspendedEVSE": "When the EV is
	// connected to the EVSE but the EVSE is not offering energy to the EV,
	// e.g. due to a smart charging restrictions or local supply power
	// constraints."
	ChargingStateEnumTypeSuspendedEVSE ChargingStateEnumType = "SuspendedEVSE"
	// ChargingStateEnumTypeIdle is "Idle": "There is no connection between EV
	// and EVSE."
	ChargingStateEnumTypeIdle ChargingStateEnumType = "Idle"
)

// IsValid reports whether the value is one of the [ChargingStateEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.18.
func (c ChargingStateEnumType) IsValid() bool {
	switch c {
	case ChargingStateEnumTypeEVConnected,
		ChargingStateEnumTypeCharging,
		ChargingStateEnumTypeSuspendedEV,
		ChargingStateEnumTypeSuspendedEVSE,
		ChargingStateEnumTypeIdle:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingStateEnumType) String() string {
	return string(c)
}

// ParseChargingStateEnumType returns the [ChargingStateEnumType] whose value
// is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.18. The match is case-sensitive and input is not trimmed. For
// example, ParseChargingStateEnumType("EVConnected") returns
// ChargingStateEnumTypeEVConnected, but
// ParseChargingStateEnumType("evconnected") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargingStateEnumType values of section 3.18.
func ParseChargingStateEnumType(
	input string,
) (ChargingStateEnumType, error) {
	return parseEnum[ChargingStateEnumType](
		input,
		"ChargingStateEnumType",
		"Enumerations 3.18",
	)
}
