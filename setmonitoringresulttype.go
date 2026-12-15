package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*SetMonitoringResultType)(nil)

const (
	// monitorIdField is the spec name of the field id.
	monitorIdField = "id"
	// monitorIdRule is the sentence of section 2.89 that ties id to status.
	monitorIdRule = "The Id is only returned when status is accepted."
	// setMonitoringResultSection is the section of Part 2 that defines
	// SetMonitoringResultType.
	setMonitoringResultSection = "Datatypes 2.89"
	// setMonitoringResultStatusRule is the description of status in section
	// 2.89.
	setMonitoringResultStatusRule = "Required. Status is OK if a value " +
		"could be returned. Otherwise this will indicate the reason why a" +
		" value could not be returned."
	// setMonitoringResultTypeRule is the description of type in section 2.89.
	setMonitoringResultTypeRule = "Required. The type of this monitor, e.g." +
		" a threshold, delta or periodic monitor."
)

// SetMonitoringResultTypeFields holds the validated fields of a
// [SetMonitoringResultType] (section 2.89). Build each field with its own
// constructor; [NewSetMonitoringResultType] checks them.
type SetMonitoringResultTypeFields struct {
	// Id is id, integer, 0 <= val, 0..1. Spec: "Optional. Id given to the
	// VariableMonitor by the Charging Station. The Id is only returned when
	// status is accepted. Installed VariableMonitors should have unique id’s
	// but the id’s of removed Installed monitors should have unique id’s but
	// the id’s of removed monitors MAY be reused." Set it to nil to leave the
	// field absent.
	Id *Integer
	// Status is status, [SetMonitoringStatusEnumType], 1..1 (section 3.93).
	// Spec: "Required. Status is OK if a value could be returned. Otherwise
	// this will indicate the reason why a value could not be returned."
	Status SetMonitoringStatusEnumType
	// Type is type, [MonitorEnumType], 1..1 (section 3.65). Spec: "Required.
	// The type of this monitor, e.g. a threshold, delta or periodic monitor."
	Type MonitorEnumType
	// Severity is severity, integer, 0 <= val, 1..1. Spec: "Required. The
	// severity that will be assigned to an event that is triggered by this
	// monitor. The severity range is 0-9, with 0 as the highest and 9 as the
	// lowest severity level. The severity levels have the following meaning:
	// 0-Danger Indicates lives are potentially in danger. Urgent attention is
	// needed and action should be taken immediately. 1-Hardware Failure
	// Indicates that the Charging Station is unable to continue regular
	// operations due to Hardware issues. Action is required. 2-System Failure
	// Indicates that the Charging Station is unable to continue regular
	// operations due to software or minor hardware issues. Action is required.
	// 3-Critical Indicates a critical error. Action is required. 4-Error
	// Indicates a non-urgent error. Action is required. 5-Alert Indicates an
	// alert event. Default severity for any type of monitoring event. 6-Warning
	// Indicates a warning event. Action may be required. 7-Notice Indicates an
	// unusual event. No immediate action is required. 8-Informational Indicates
	// a regular operational event. May be used for reporting, measuring
	// throughput, etc. No action is required. 9-Debug Indicates information
	// useful to developers for debugging, not useful during operations."
	Severity Integer
	// Component is component, [ComponentType], 1..1 (section 2.25). Spec:
	// "Required. Component for which status is returned."
	Component ComponentType
	// Variable is variable, [VariableType], 1..1 (section 2.119). Spec:
	// "Required. Variable for which status is returned."
	Variable VariableType
	// StatusInfo is statusInfo, [StatusInfoType], 0..1 (section 2.93). Spec:
	// "Optional. Detailed status information." Set it to nil to leave the field
	// absent.
	StatusInfo *StatusInfoType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SetMonitoringResultType is the OCPP 2.1 class SetMonitoringResultType:
// "Class to hold result of SetVariableMonitoring request."
//
// Fields: id (integer, 0 <= val, 0..1), status ([SetMonitoringStatusEnumType],
// 1..1), type ([MonitorEnumType], 1..1), severity (integer, 0 <= val, 1..1),
// component ([ComponentType], 1..1), variable ([VariableType], 1..1),
// statusInfo ([StatusInfoType], 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value SetMonitoringResultType{} is not valid.
//
// Do not compare two SetMonitoringResultType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.89
// SetMonitoringResultType.
type SetMonitoringResultType struct {
	id         *Integer
	status     SetMonitoringStatusEnumType
	typ        MonitorEnumType
	severity   Integer
	component  ComponentType
	variable   VariableType
	statusInfo *StatusInfoType
	customData *CustomDataType
}

// NewSetMonitoringResultType creates a new [SetMonitoringResultType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Id, when set, is in the range "0 <= val" (section 2.89). A value out of
//     the range wraps [ErrInvalidValue].
//   - Status is "Required" and is a [SetMonitoringStatusEnumType] value
//     (sections 2.89 and 3.93). An empty value wraps [ErrEmptyValue]; any
//     other value wraps [ErrInvalidValue].
//   - Type is "Required" and is a [MonitorEnumType] value (sections 2.89 and
//     3.65). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - Severity is 0 to 9 (section 2.89): "The severity range is 0-9". Any
//     other value wraps [ErrInvalidValue].
//   - Id is set only when Status is Accepted (section 2.89): "The Id is
//     only returned when status is accepted." Otherwise the error wraps
//     [ErrInvalidValue].
func NewSetMonitoringResultType(
	fields SetMonitoringResultTypeFields,
) (SetMonitoringResultType, error) {
	setMonitoringResult := SetMonitoringResultType{
		id:         copyPointer(fields.Id),
		status:     fields.Status,
		typ:        fields.Type,
		severity:   fields.Severity,
		component:  fields.Component,
		variable:   fields.Variable,
		statusInfo: copyPointer(fields.StatusInfo),
		customData: copyPointer(fields.CustomData),
	}

	err := setMonitoringResult.validate()
	if err != nil {
		return SetMonitoringResultType{}, err
	}

	return setMonitoringResult, nil
}

// Id returns a copy of id (section 2.89), or nil if the field is absent.
func (s SetMonitoringResultType) Id() *Integer {
	return copyPointer(s.id)
}

// Status returns status (section 2.89).
func (s SetMonitoringResultType) Status() SetMonitoringStatusEnumType {
	return s.status
}

// Type returns type (section 2.89).
func (s SetMonitoringResultType) Type() MonitorEnumType {
	return s.typ
}

// Severity returns severity (section 2.89).
func (s SetMonitoringResultType) Severity() Integer {
	return s.severity
}

// Component returns component (section 2.89).
func (s SetMonitoringResultType) Component() ComponentType {
	return s.component
}

// Variable returns variable (section 2.89).
func (s SetMonitoringResultType) Variable() VariableType {
	return s.variable
}

// StatusInfo returns a copy of statusInfo (section 2.89), or nil if the field
// is absent.
func (s SetMonitoringResultType) StatusInfo() *StatusInfoType {
	return copyPointer(s.statusInfo)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SetMonitoringResultType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SetMonitoringResultType] for debugging.
// It lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	SetMonitoringResultType{id: 7, status: Accepted, type: UpperThreshold,
//		severity: 5, component: ComponentType{name: EVSE},
//		variable: VariableType{name: Power}}
//
// The format may change between releases; do not parse it.
func (s SetMonitoringResultType) String() string {
	text := newClassText("SetMonitoringResultType")
	addOptional(text, monitorIdField, s.id)
	text.add("status", s.status.String())
	text.add("type", s.typ.String())
	text.add("severity", s.severity.String())
	text.add("component", s.component.String())
	text.add("variable", s.variable.String())
	addOptional(text, "statusInfo", s.statusInfo)
	addOptional(text, "customData", s.customData)

	return text.String()
}

// validate reports whether the [SetMonitoringResultType] meets the rules of
// section 2.89 and of the sections of its fields. It returns nil for every
// value from [NewSetMonitoringResultType]. validate never panics.
func (s SetMonitoringResultType) validate() error {
	return errors.Join(
		s.checkId(),
		integerRange(
			monitorIdField,
			nonNegativeType,
			nonNegativeRule,
			setMonitoringResultSection,
			s.id,
			minNonNegative,
			math.MaxInt32,
		),
		requiredEnum(
			"status",
			"SetMonitoringStatusEnumType",
			s.status,
			setMonitoringResultStatusRule,
			setMonitoringResultSection,
			"Enumerations 3.93",
		),
		requiredEnum(
			"type",
			"MonitorEnumType",
			s.typ,
			setMonitoringResultTypeRule,
			setMonitoringResultSection,
			"Enumerations 3.65",
		),
		integerRange(
			"severity",
			nonNegativeType,
			severityRule,
			setMonitoringResultSection,
			&s.severity,
			minNonNegative,
			maxSeverity,
		),
	)
}

// checkId reports whether id is set only when status is Accepted (section
// 2.89). It skips the check when status is not a valid value, because the
// status rule reports that.
func (s SetMonitoringResultType) checkId() error {
	if s.id == nil || !s.status.IsValid() ||
		s.status == SetMonitoringStatusEnumTypeAccepted {
		return nil
	}

	return invalidValue(
		monitorIdField,
		integerType,
		s.id.String(),
		monitorIdRule,
		setMonitoringResultSection,
	)
}
