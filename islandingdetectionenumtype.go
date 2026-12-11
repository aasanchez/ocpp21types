package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = IslandingDetectionEnumType("")

// IslandingDetectionEnumType is the OCPP 2.1 enumeration
// IslandingDetectionEnumType: "Methods of islanding detection"
//
// Part 2 says that IslandingDetectionEnumType is used by:
// Common:DERChargingParametersType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.54
// IslandingDetectionEnumType.
type IslandingDetectionEnumType string

// [IslandingDetectionEnumType] values, as defined in OCPP 2.1 Edition 2, Part
// 2, Enumerations, section 3.54.
const (
	// IslandingDetectionEnumTypeNoAntiIslandingSupport is
	// "NoAntiIslandingSupport": "No anti-island detection supported"
	IslandingDetectionEnumTypeNoAntiIslandingSupport IslandingDetectionEnumType = "NoAntiIslandingSupport"
	// IslandingDetectionEnumTypeRoCoF is "RoCoF": "RoCoF - Rate of Change of
	// Frequency"
	IslandingDetectionEnumTypeRoCoF IslandingDetectionEnumType = "RoCoF"
	// IslandingDetectionEnumTypeUVPOVP is "UVP_OVP": "Under/over voltage
	// (UVP/OVP)"
	IslandingDetectionEnumTypeUVPOVP IslandingDetectionEnumType = "UVP_OVP"
	// IslandingDetectionEnumTypeUFPOFP is "UFP_OFP": "Under/over frequency
	// (UFP/OFP)"
	IslandingDetectionEnumTypeUFPOFP IslandingDetectionEnumType = "UFP_OFP"
	// IslandingDetectionEnumTypeVoltageVectorShift is "VoltageVectorShift":
	// "Voltage Vector Shift"
	IslandingDetectionEnumTypeVoltageVectorShift IslandingDetectionEnumType = "VoltageVectorShift"
	// IslandingDetectionEnumTypeZeroCrossingDetection is
	// "ZeroCrossingDetection": "Zero Crossing Detection"
	IslandingDetectionEnumTypeZeroCrossingDetection IslandingDetectionEnumType = "ZeroCrossingDetection"
	// IslandingDetectionEnumTypeOtherPassive is "OtherPassive": "Other passive
	// anti-island detection method supported"
	IslandingDetectionEnumTypeOtherPassive IslandingDetectionEnumType = "OtherPassive"
	// IslandingDetectionEnumTypeImpedanceMeasurement is
	// "ImpedanceMeasurement": "Impedance measurement"
	IslandingDetectionEnumTypeImpedanceMeasurement IslandingDetectionEnumType = "ImpedanceMeasurement"
	// IslandingDetectionEnumTypeImpedanceAtFrequency is
	// "ImpedanceAtFrequency": "Impedance detection at a specific frequency"
	IslandingDetectionEnumTypeImpedanceAtFrequency IslandingDetectionEnumType = "ImpedanceAtFrequency"
	// IslandingDetectionEnumTypeSlipModeFrequencyShift is
	// "SlipModeFrequencyShift": "Slip-mode frequency shift"
	IslandingDetectionEnumTypeSlipModeFrequencyShift IslandingDetectionEnumType = "SlipModeFrequencyShift"
	// IslandingDetectionEnumTypeSandiaFrequencyShift is
	// "SandiaFrequencyShift": "Frequency bias/Sandia frequency shift"
	IslandingDetectionEnumTypeSandiaFrequencyShift IslandingDetectionEnumType = "SandiaFrequencyShift"
	// IslandingDetectionEnumTypeSandiaVoltageShift is "SandiaVoltageShift":
	// "Sandia voltage shift"
	IslandingDetectionEnumTypeSandiaVoltageShift IslandingDetectionEnumType = "SandiaVoltageShift"
	// IslandingDetectionEnumTypeFrequencyJump is "FrequencyJump": "Frequency
	// jump"
	IslandingDetectionEnumTypeFrequencyJump IslandingDetectionEnumType = "FrequencyJump"
	// IslandingDetectionEnumTypeRCLQFactor is "RCLQFactor": "RCL Q factor"
	IslandingDetectionEnumTypeRCLQFactor IslandingDetectionEnumType = "RCLQFactor"
	// IslandingDetectionEnumTypeOtherActive is "OtherActive": "Other active
	// anti-island detection method supported"
	IslandingDetectionEnumTypeOtherActive IslandingDetectionEnumType = "OtherActive"
)

// IsValid reports whether the value is one of the [IslandingDetectionEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.54.
func (i IslandingDetectionEnumType) IsValid() bool {
	switch i {
	case IslandingDetectionEnumTypeNoAntiIslandingSupport,
		IslandingDetectionEnumTypeRoCoF,
		IslandingDetectionEnumTypeUVPOVP,
		IslandingDetectionEnumTypeUFPOFP,
		IslandingDetectionEnumTypeVoltageVectorShift,
		IslandingDetectionEnumTypeZeroCrossingDetection,
		IslandingDetectionEnumTypeOtherPassive,
		IslandingDetectionEnumTypeImpedanceMeasurement,
		IslandingDetectionEnumTypeImpedanceAtFrequency,
		IslandingDetectionEnumTypeSlipModeFrequencyShift,
		IslandingDetectionEnumTypeSandiaFrequencyShift,
		IslandingDetectionEnumTypeSandiaVoltageShift,
		IslandingDetectionEnumTypeFrequencyJump,
		IslandingDetectionEnumTypeRCLQFactor,
		IslandingDetectionEnumTypeOtherActive:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (i IslandingDetectionEnumType) String() string {
	return string(i)
}

// ParseIslandingDetectionEnumType returns the [IslandingDetectionEnumType]
// whose value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.54. The match is case-sensitive and input is not
// trimmed. For example,
// ParseIslandingDetectionEnumType("NoAntiIslandingSupport") returns
// IslandingDetectionEnumTypeNoAntiIslandingSupport, but
// ParseIslandingDetectionEnumType("noantiislandingsupport") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     IslandingDetectionEnumType values of section 3.54.
func ParseIslandingDetectionEnumType(
	input string,
) (IslandingDetectionEnumType, error) {
	return parseEnum[IslandingDetectionEnumType](
		input,
		"IslandingDetectionEnumType",
		"Enumerations 3.54",
	)
}
