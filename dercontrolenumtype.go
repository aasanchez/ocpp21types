package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DERControlEnumType("")

// DERControlEnumType is the OCPP 2.1 enumeration DERControlEnumType:
// "Enumeration of DER controls"
//
// Part 2 says that DERControlEnumType is used by:
// Common:DERChargingParametersType, Common:DERCurveGetType,
// setDERControl:SetDERControlRequest, getDERControl:GetDERControlRequest,
// clearDERControl:ClearDERControlRequest,
// notifyDERAlarm:NotifyDERAlarmRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.33
// DERControlEnumType, with errata 2026-09, item 2.30.
type DERControlEnumType string

// [DERControlEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.33.
const (
	// DERControlEnumTypeEnterService is "EnterService": "Enter Service
	// parameters setting"
	DERControlEnumTypeEnterService DERControlEnumType = "EnterService"
	// DERControlEnumTypeFreqDroop is "FreqDroop": "Frequency droop settings"
	DERControlEnumTypeFreqDroop DERControlEnumType = "FreqDroop"
	// DERControlEnumTypeFreqWatt is "FreqWatt": "Frequency-Watt curve"
	DERControlEnumTypeFreqWatt DERControlEnumType = "FreqWatt"
	// DERControlEnumTypeFixedPFAbsorb is "FixedPFAbsorb": "Fixed power factor
	// when absorbing power setting"
	DERControlEnumTypeFixedPFAbsorb DERControlEnumType = "FixedPFAbsorb"
	// DERControlEnumTypeFixedPFInject is "FixedPFInject": "Fixed power factor
	// when injecting power setting"
	DERControlEnumTypeFixedPFInject DERControlEnumType = "FixedPFInject"
	// DERControlEnumTypeFixedVar is "FixedVar": "Fixed reactive power
	// setpoint"
	DERControlEnumTypeFixedVar DERControlEnumType = "FixedVar"
	// DERControlEnumTypeGradients is "Gradients": "Gradient settings"
	DERControlEnumTypeGradients DERControlEnumType = "Gradients"
	// DERControlEnumTypeHFMustTrip is "HFMustTrip": "High Frequency Must Trip
	// curve"
	DERControlEnumTypeHFMustTrip DERControlEnumType = "HFMustTrip"
	// DERControlEnumTypeHFMayTrip is "HFMayTrip": "High Frequency May Trip
	// curve (ride-through)"
	DERControlEnumTypeHFMayTrip DERControlEnumType = "HFMayTrip"
	// DERControlEnumTypeHVMustTrip is "HVMustTrip": "High Voltage Must Trip
	// curve"
	DERControlEnumTypeHVMustTrip DERControlEnumType = "HVMustTrip"
	// DERControlEnumTypeHVMomCess is "HVMomCess": "High Voltage Momentary
	// Cessation curve"
	DERControlEnumTypeHVMomCess DERControlEnumType = "HVMomCess"
	// DERControlEnumTypeHVMayTrip is "HVMayTrip": "High Voltage May Trip curve
	// (ride-through)"
	DERControlEnumTypeHVMayTrip DERControlEnumType = "HVMayTrip"
	// DERControlEnumTypeLimitMaxDischarge is "LimitMaxDischarge": "Limit
	// discharge power to percentage of rated discharge power"
	DERControlEnumTypeLimitMaxDischarge DERControlEnumType = "LimitMaxDischarge"
	// DERControlEnumTypeLFMustTrip is "LFMustTrip": "Low Frequency Must Trip
	// curve"
	DERControlEnumTypeLFMustTrip DERControlEnumType = "LFMustTrip"
	// DERControlEnumTypeLVMustTrip is "LVMustTrip": "Low Voltage Must Trip
	// curve"
	DERControlEnumTypeLVMustTrip DERControlEnumType = "LVMustTrip"
	// DERControlEnumTypeLVMomCess is "LVMomCess": "Low Voltage Momentary
	// Cessation curve"
	DERControlEnumTypeLVMomCess DERControlEnumType = "LVMomCess"
	// DERControlEnumTypeLVMayTrip is "LVMayTrip": "Low Voltage May Trip curve
	// (ride-through)"
	DERControlEnumTypeLVMayTrip DERControlEnumType = "LVMayTrip"
	// DERControlEnumTypePowerMonitoringMustTrip is "PowerMonitoringMustTrip".
	// Spec (errata 2026-09, item 2.30): "Not valid as a DER control! The
	// PowerMonitoringMustTrip DER control only exists as part of a
	// LimitMaxDischarge DER control. It cannot be defined stand-alone." The
	// errata keeps the value: "It cannot be removed from the existing
	// enumeration, but it has been marked as a value that cannot be used."
	// IsValid accepts it.
	DERControlEnumTypePowerMonitoringMustTrip DERControlEnumType = "PowerMonitoringMustTrip"
	// DERControlEnumTypeVoltVar is "VoltVar": "Volt-Var curve"
	DERControlEnumTypeVoltVar DERControlEnumType = "VoltVar"
	// DERControlEnumTypeVoltWatt is "VoltWatt": "Volt-Watt curve"
	DERControlEnumTypeVoltWatt DERControlEnumType = "VoltWatt"
	// DERControlEnumTypeWattPF is "WattPF": "Watt-PowerFactor curve"
	DERControlEnumTypeWattPF DERControlEnumType = "WattPF"
	// DERControlEnumTypeWattVar is "WattVar": "Watt-Var curve"
	DERControlEnumTypeWattVar DERControlEnumType = "WattVar"
)

// IsValid reports whether the value is one of the [DERControlEnumType] values
// in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.33.
func (d DERControlEnumType) IsValid() bool {
	switch d {
	case DERControlEnumTypeEnterService,
		DERControlEnumTypeFreqDroop,
		DERControlEnumTypeFreqWatt,
		DERControlEnumTypeFixedPFAbsorb,
		DERControlEnumTypeFixedPFInject,
		DERControlEnumTypeFixedVar,
		DERControlEnumTypeGradients,
		DERControlEnumTypeHFMustTrip,
		DERControlEnumTypeHFMayTrip,
		DERControlEnumTypeHVMustTrip,
		DERControlEnumTypeHVMomCess,
		DERControlEnumTypeHVMayTrip,
		DERControlEnumTypeLimitMaxDischarge,
		DERControlEnumTypeLFMustTrip,
		DERControlEnumTypeLVMustTrip,
		DERControlEnumTypeLVMomCess,
		DERControlEnumTypeLVMayTrip,
		DERControlEnumTypePowerMonitoringMustTrip,
		DERControlEnumTypeVoltVar,
		DERControlEnumTypeVoltWatt,
		DERControlEnumTypeWattPF,
		DERControlEnumTypeWattVar:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (d DERControlEnumType) String() string {
	return string(d)
}

// ParseDERControlEnumType returns the [DERControlEnumType] whose value is
// exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.33. The match is case-sensitive and input is not trimmed. For
// example, ParseDERControlEnumType("EnterService") returns
// DERControlEnumTypeEnterService, but ParseDERControlEnumType("enterservice")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     DERControlEnumType values of section 3.33.
func ParseDERControlEnumType(
	input string,
) (DERControlEnumType, error) {
	return parseEnum[DERControlEnumType](
		input,
		"DERControlEnumType",
		"Enumerations 3.33",
	)
}
