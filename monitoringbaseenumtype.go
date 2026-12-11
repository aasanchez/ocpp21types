package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MonitoringBaseEnumType("")

// MonitoringBaseEnumType is the OCPP 2.1 enumeration MonitoringBaseEnumType.
//
// Part 2 says that MonitoringBaseEnumType is used by:
// setMonitoringBase:SetMonitoringBaseRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.66
// MonitoringBaseEnumType.
type MonitoringBaseEnumType string

// [MonitoringBaseEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.66.
const (
	// MonitoringBaseEnumTypeAll is "All": "Activate all pre-configured
	// monitors while leaving custom monitors intact, including those that
	// overrule a pre-configured monitor."
	MonitoringBaseEnumTypeAll MonitoringBaseEnumType = "All"
	// MonitoringBaseEnumTypeFactoryDefault is "FactoryDefault": "(Re)activate
	// the default monitors of the charging station and remove all custom
	// monitors."
	MonitoringBaseEnumTypeFactoryDefault MonitoringBaseEnumType = "FactoryDefault"
	// MonitoringBaseEnumTypeHardWiredOnly is "HardWiredOnly": "Removes all
	// custom monitors and disables all pre-configured monitors."
	MonitoringBaseEnumTypeHardWiredOnly MonitoringBaseEnumType = "HardWiredOnly"
)

// IsValid reports whether the value is one of the [MonitoringBaseEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.66.
func (m MonitoringBaseEnumType) IsValid() bool {
	switch m {
	case MonitoringBaseEnumTypeAll,
		MonitoringBaseEnumTypeFactoryDefault,
		MonitoringBaseEnumTypeHardWiredOnly:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MonitoringBaseEnumType) String() string {
	return string(m)
}

// ParseMonitoringBaseEnumType returns the [MonitoringBaseEnumType] whose value
// is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.66. The match is case-sensitive and input is not trimmed. For
// example, ParseMonitoringBaseEnumType("All") returns
// MonitoringBaseEnumTypeAll, but ParseMonitoringBaseEnumType("all") returns an
// error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MonitoringBaseEnumType values of section 3.66.
func ParseMonitoringBaseEnumType(
	input string,
) (MonitoringBaseEnumType, error) {
	return parseEnum[MonitoringBaseEnumType](
		input,
		"MonitoringBaseEnumType",
		"Enumerations 3.66",
	)
}
