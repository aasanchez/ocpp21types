package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = OperationModeEnumType("")

// OperationModeEnumType is the OCPP 2.1 enumeration OperationModeEnumType:
// "(2.1) Operation mode for (bi-)directional charging during a charging
// schedule period."
//
// Part 2 says that OperationModeEnumType is used by:
// Common:ChargingSchedulePeriodType, Common:TransactionType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.75
// OperationModeEnumType.
type OperationModeEnumType string

// [OperationModeEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.75.
const (
	// OperationModeEnumTypeIdle is "Idle": "Minimize energy consumption by
	// having the EV either on standby or in sleep."
	OperationModeEnumTypeIdle OperationModeEnumType = "Idle"
	// OperationModeEnumTypeChargingOnly is "ChargingOnly": "Classic charging
	// or smart charging mode. (default)"
	OperationModeEnumTypeChargingOnly OperationModeEnumType = "ChargingOnly"
	// OperationModeEnumTypeCentralSetpoint is "CentralSetpoint": "Control of
	// setpoint by CSMS or some secondary actor that relays through the CSMS."
	OperationModeEnumTypeCentralSetpoint OperationModeEnumType = "CentralSetpoint"
	// OperationModeEnumTypeExternalSetpoint is "ExternalSetpoint": "Control of
	// setpoint by an external actor directly on the Charging Station."
	OperationModeEnumTypeExternalSetpoint OperationModeEnumType = "ExternalSetpoint"
	// OperationModeEnumTypeExternalLimits is "ExternalLimits": "Control of
	// (dis)charging limits by an external actor on the Charging Station."
	OperationModeEnumTypeExternalLimits OperationModeEnumType = "ExternalLimits"
	// OperationModeEnumTypeCentralFrequency is "CentralFrequency": "Frequency
	// support with control by CSMS or some secondary actor that relays through
	// the CSMS."
	OperationModeEnumTypeCentralFrequency OperationModeEnumType = "CentralFrequency"
	// OperationModeEnumTypeLocalFrequency is "LocalFrequency": "Frequency
	// support with control in the Charging Station."
	OperationModeEnumTypeLocalFrequency OperationModeEnumType = "LocalFrequency"
	// OperationModeEnumTypeLocalLoadBalancing is "LocalLoadBalancing":
	// "Load-balancing performed by the Charging Station."
	OperationModeEnumTypeLocalLoadBalancing OperationModeEnumType = "LocalLoadBalancing"
)

// IsValid reports whether the value is one of the [OperationModeEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.75.
func (o OperationModeEnumType) IsValid() bool {
	switch o {
	case OperationModeEnumTypeIdle,
		OperationModeEnumTypeChargingOnly,
		OperationModeEnumTypeCentralSetpoint,
		OperationModeEnumTypeExternalSetpoint,
		OperationModeEnumTypeExternalLimits,
		OperationModeEnumTypeCentralFrequency,
		OperationModeEnumTypeLocalFrequency,
		OperationModeEnumTypeLocalLoadBalancing:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (o OperationModeEnumType) String() string {
	return string(o)
}

// ParseOperationModeEnumType returns the [OperationModeEnumType] whose value
// is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.75. The match is case-sensitive and input is not trimmed. For
// example, ParseOperationModeEnumType("Idle") returns
// OperationModeEnumTypeIdle, but ParseOperationModeEnumType("idle") returns an
// error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     OperationModeEnumType values of section 3.75.
func ParseOperationModeEnumType(
	input string,
) (OperationModeEnumType, error) {
	return parseEnum[OperationModeEnumType](
		input,
		"OperationModeEnumType",
		"Enumerations 3.75",
	)
}
