package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*SetMonitoringDataType)(nil)

const (
	// setMonitoringDataSection is the section of Part 2 that defines
	// SetMonitoringDataType.
	setMonitoringDataSection = "Datatypes 2.88"
	// setMonitoringDataTypeRule is the description of type in section 2.88.
	setMonitoringDataTypeRule = "Required. The type of this monitor, e.g. a" +
		" threshold, delta or periodic monitor."
)

// SetMonitoringDataTypeFields holds the validated fields of a
// [SetMonitoringDataType] (section 2.88). Build each field with its own
// constructor; [NewSetMonitoringDataType] checks them.
type SetMonitoringDataTypeFields struct {
	// Id is id, integer, 0 <= val, 0..1. Spec: "Optional. An id SHALL only be
	// given to replace an existing monitor. The Charging Station handles the
	// generation of id’s for new monitors." Set it to nil to leave the field
	// absent.
	Id *Integer
	// Transaction is transaction, boolean, 0..1. Spec: "Optional. Monitor only
	// active when a transaction is ongoing on a component relevant to this
	// transaction. Default = false." Set it to nil to leave the field absent.
	Transaction *bool
	// Value is value, decimal, 1..1. Spec: "Required. Value for threshold or
	// delta monitoring. For Periodic or PeriodicClockAligned this is the
	// interval in seconds."
	Value Decimal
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
	// "Required. Component for which monitor is set."
	Component ComponentType
	// Variable is variable, [VariableType], 1..1 (section 2.119). Spec:
	// "Required. Variable for which monitor is set."
	Variable VariableType
	// PeriodicEventStream is periodicEventStream,
	// [PeriodicEventStreamParamsType], 0..1 (section 2.75). Spec: "Optional.
	// (2.1) Optional. When present, events from a monitor will be sent via a
	// periodic event stream. Used for monitors of type Periodic,
	// PeriodicClockAligned or Delta." Set it to nil to leave the field absent.
	PeriodicEventStream *PeriodicEventStreamParamsType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SetMonitoringDataType is the OCPP 2.1 class SetMonitoringDataType: "Class to
// hold parameters of SetVariableMonitoring request."
//
// Fields: id (integer, 0 <= val, 0..1), transaction (boolean, 0..1), value
// (decimal, 1..1), type ([MonitorEnumType], 1..1), severity (integer, 0 <=
// val, 1..1), component ([ComponentType], 1..1), variable ([VariableType],
// 1..1), periodicEventStream ([PeriodicEventStreamParamsType], 0..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value SetMonitoringDataType{} is not valid.
//
// Do not compare two SetMonitoringDataType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.88
// SetMonitoringDataType.
type SetMonitoringDataType struct {
	id                  *Integer
	transaction         *bool
	value               Decimal
	typ                 MonitorEnumType
	severity            Integer
	component           ComponentType
	variable            VariableType
	periodicEventStream *PeriodicEventStreamParamsType
	customData          *CustomDataType
}

// NewSetMonitoringDataType creates a new [SetMonitoringDataType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Id, when set, is in the range "0 <= val" (section 2.88). A value out of
//     the range wraps [ErrInvalidValue].
//   - Type is "Required" and is a [MonitorEnumType] value (sections 2.88 and
//     3.65). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - Severity is 0 to 9 (section 2.88): "The severity range is 0-9". Any
//     other value wraps [ErrInvalidValue].
//   - PeriodicEventStream, when set, meets the rules of
//     [PeriodicEventStreamParamsType] (section 2.75). The Field of its error
//     starts with "periodicEventStream.".
func NewSetMonitoringDataType(
	fields SetMonitoringDataTypeFields,
) (SetMonitoringDataType, error) {
	setMonitoringData := SetMonitoringDataType{
		id:                  copyPointer(fields.Id),
		transaction:         copyPointer(fields.Transaction),
		value:               fields.Value,
		typ:                 fields.Type,
		severity:            fields.Severity,
		component:           fields.Component,
		variable:            fields.Variable,
		periodicEventStream: copyPointer(fields.PeriodicEventStream),
		customData:          copyPointer(fields.CustomData),
	}

	err := setMonitoringData.validate()
	if err != nil {
		return SetMonitoringDataType{}, err
	}

	return setMonitoringData, nil
}

// Id returns a copy of id (section 2.88), or nil if the field is absent.
func (s SetMonitoringDataType) Id() *Integer {
	return copyPointer(s.id)
}

// Transaction returns a copy of transaction (section 2.88), or nil if the
// field is absent.
func (s SetMonitoringDataType) Transaction() *bool {
	return copyPointer(s.transaction)
}

// Value returns value (section 2.88).
func (s SetMonitoringDataType) Value() Decimal {
	return s.value
}

// Type returns type (section 2.88).
func (s SetMonitoringDataType) Type() MonitorEnumType {
	return s.typ
}

// Severity returns severity (section 2.88).
func (s SetMonitoringDataType) Severity() Integer {
	return s.severity
}

// Component returns component (section 2.88).
func (s SetMonitoringDataType) Component() ComponentType {
	return s.component
}

// Variable returns variable (section 2.88).
func (s SetMonitoringDataType) Variable() VariableType {
	return s.variable
}

// PeriodicEventStream returns a copy of periodicEventStream (section 2.88), or
// nil if the field is absent.
func (s SetMonitoringDataType) PeriodicEventStream() *PeriodicEventStreamParamsType {
	return copyPointer(s.periodicEventStream)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SetMonitoringDataType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SetMonitoringDataType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	SetMonitoringDataType{value: 250, type: UpperThreshold, severity: 5,
//		component: ComponentType{name: EVSE},
//		variable: VariableType{name: Power}}
//
// The format may change between releases; do not parse it.
func (s SetMonitoringDataType) String() string {
	text := newClassText("SetMonitoringDataType")
	addOptional(text, "id", s.id)
	addOptionalBool(text, "transaction", s.transaction)
	text.add("value", s.value.String())
	text.add("type", s.typ.String())
	text.add("severity", s.severity.String())
	text.add("component", s.component.String())
	text.add("variable", s.variable.String())
	addOptional(text, "periodicEventStream", s.periodicEventStream)
	addOptional(text, "customData", s.customData)

	return text.String()
}

// validate reports whether the [SetMonitoringDataType] meets the rules of
// section 2.88 and of the sections of its fields. It returns nil for every
// value from [NewSetMonitoringDataType]. validate never panics.
func (s SetMonitoringDataType) validate() error {
	return errors.Join(
		integerRange(
			"id",
			nonNegativeType,
			nonNegativeRule,
			setMonitoringDataSection,
			s.id,
			minNonNegative,
			math.MaxInt32,
		),
		requiredEnum(
			"type",
			"MonitorEnumType",
			s.typ,
			setMonitoringDataTypeRule,
			setMonitoringDataSection,
			"Enumerations 3.65",
		),
		integerRange(
			"severity",
			nonNegativeType,
			severityRule,
			setMonitoringDataSection,
			&s.severity,
			minNonNegative,
			maxSeverity,
		),
		optionalClass("periodicEventStream", s.periodicEventStream),
	)
}
