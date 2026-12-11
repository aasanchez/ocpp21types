package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MonitoringCriterionEnumType("")

// MonitoringCriterionEnumType is the OCPP 2.1 enumeration
// MonitoringCriterionEnumType.
//
// Part 2 says that MonitoringCriterionEnumType is used by:
// getMonitoringReport:GetMonitoringReportRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.67
// MonitoringCriterionEnumType.
type MonitoringCriterionEnumType string

// [MonitoringCriterionEnumType] values, as defined in OCPP 2.1 Edition 2, Part
// 2, Enumerations, section 3.67.
const (
	// MonitoringCriterionEnumTypeThresholdMonitoring is "ThresholdMonitoring":
	// "Report variables and components with a monitor of type UpperThreshold
	// or LowerThreshold."
	MonitoringCriterionEnumTypeThresholdMonitoring MonitoringCriterionEnumType = "ThresholdMonitoring"
	// MonitoringCriterionEnumTypeDeltaMonitoring is "DeltaMonitoring": "Report
	// variables and components with a monitor of type Delta."
	MonitoringCriterionEnumTypeDeltaMonitoring MonitoringCriterionEnumType = "DeltaMonitoring"
	// MonitoringCriterionEnumTypePeriodicMonitoring is "PeriodicMonitoring":
	// "Report variables and components with a monitor of type Periodic or
	// PeriodicClockAligned."
	MonitoringCriterionEnumTypePeriodicMonitoring MonitoringCriterionEnumType = "PeriodicMonitoring"
)

// IsValid reports whether the value is one of the
// [MonitoringCriterionEnumType] values in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.67.
func (m MonitoringCriterionEnumType) IsValid() bool {
	switch m {
	case MonitoringCriterionEnumTypeThresholdMonitoring,
		MonitoringCriterionEnumTypeDeltaMonitoring,
		MonitoringCriterionEnumTypePeriodicMonitoring:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MonitoringCriterionEnumType) String() string {
	return string(m)
}

// ParseMonitoringCriterionEnumType returns the [MonitoringCriterionEnumType]
// whose value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.67. The match is case-sensitive and input is not
// trimmed. For example,
// ParseMonitoringCriterionEnumType("ThresholdMonitoring") returns
// MonitoringCriterionEnumTypeThresholdMonitoring, but
// ParseMonitoringCriterionEnumType("thresholdmonitoring") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MonitoringCriterionEnumType values of section 3.67.
func ParseMonitoringCriterionEnumType(
	input string,
) (MonitoringCriterionEnumType, error) {
	return parseEnum[MonitoringCriterionEnumType](
		input,
		"MonitoringCriterionEnumType",
		"Enumerations 3.67",
	)
}
