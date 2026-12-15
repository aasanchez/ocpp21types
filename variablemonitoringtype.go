package ocpp21types

import (
	"errors"
	"fmt"
	"math"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*VariableMonitoringType)(nil)

const (
	// variableMonitoringSection is the section of Part 2 that defines
	// VariableMonitoringType.
	variableMonitoringSection = "Datatypes 2.118"
	// variableMonitoringTypeRule is the description of type in section 2.118.
	variableMonitoringTypeRule = "Required. The type of this monitor, e.g. " +
		"a threshold, delta or periodic monitor."
	// variableMonitoringEventNotificationTypeRule is the description of
	// eventNotificationType in section 2.118.
	variableMonitoringEventNotificationTypeRule = "Required. (2.1) Type of " +
		"monitor."
)

// VariableMonitoringTypeFields holds the validated fields of a
// [VariableMonitoringType] (section 2.118). Build each field with its own
// constructor; [NewVariableMonitoringType] checks them.
type VariableMonitoringTypeFields struct {
	// Id is id, integer, 0 <= val, 1..1. Spec: "Required. Identifies the
	// monitor."
	Id Integer
	// Transaction is transaction, boolean, 1..1. Spec: "Required. Monitor only
	// active when a transaction is ongoing on a component relevant to this
	// transaction."
	Transaction bool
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
	// EventNotificationType is eventNotificationType,
	// [EventNotificationEnumType], 1..1 (section 3.38). Spec: "Required. (2.1)
	// Type of monitor."
	EventNotificationType EventNotificationEnumType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// VariableMonitoringType is the OCPP 2.1 class VariableMonitoringType: "A
// monitoring setting for a variable."
//
// Fields: id (integer, 0 <= val, 1..1), transaction (boolean, 1..1), value
// (decimal, 1..1), type ([MonitorEnumType], 1..1), severity (integer, 0 <=
// val, 1..1), eventNotificationType ([EventNotificationEnumType], 1..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value VariableMonitoringType{} is not valid.
//
// Do not compare two VariableMonitoringType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.118
// VariableMonitoringType.
type VariableMonitoringType struct {
	id                    Integer
	transaction           bool
	value                 Decimal
	typ                   MonitorEnumType
	severity              Integer
	eventNotificationType EventNotificationEnumType
	customData            *CustomDataType
}

// NewVariableMonitoringType creates a new [VariableMonitoringType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Id is in the range "0 <= val" (section 2.118). A value out of the range
//     wraps [ErrInvalidValue].
//   - Type is "Required" and is a [MonitorEnumType] value (sections 2.118 and
//     3.65). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - Severity is 0 to 9 (section 2.118): "The severity range is 0-9". Any
//     other value wraps [ErrInvalidValue].
//   - EventNotificationType is "Required" and is an
//     [EventNotificationEnumType] value (sections 2.118 and 3.38). An empty
//     value wraps [ErrEmptyValue]; any other value wraps [ErrInvalidValue].
func NewVariableMonitoringType(
	fields VariableMonitoringTypeFields,
) (VariableMonitoringType, error) {
	variableMonitoring := VariableMonitoringType{
		id:                    fields.Id,
		transaction:           fields.Transaction,
		value:                 fields.Value,
		typ:                   fields.Type,
		severity:              fields.Severity,
		eventNotificationType: fields.EventNotificationType,
		customData:            copyPointer(fields.CustomData),
	}

	err := variableMonitoring.validate()
	if err != nil {
		return VariableMonitoringType{}, err
	}

	return variableMonitoring, nil
}

// Id returns id (section 2.118).
func (v VariableMonitoringType) Id() Integer {
	return v.id
}

// Transaction returns transaction (section 2.118).
func (v VariableMonitoringType) Transaction() bool {
	return v.transaction
}

// Value returns value (section 2.118).
func (v VariableMonitoringType) Value() Decimal {
	return v.value
}

// Type returns type (section 2.118).
func (v VariableMonitoringType) Type() MonitorEnumType {
	return v.typ
}

// Severity returns severity (section 2.118).
func (v VariableMonitoringType) Severity() Integer {
	return v.severity
}

// EventNotificationType returns eventNotificationType (section 2.118).
func (v VariableMonitoringType) EventNotificationType() EventNotificationEnumType {
	return v.eventNotificationType
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (v VariableMonitoringType) CustomData() *CustomDataType {
	return copyPointer(v.customData)
}

// String returns a text form of the [VariableMonitoringType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	VariableMonitoringType{id: 7, transaction: false, value: 250,
//		type: UpperThreshold, severity: 5,
//		eventNotificationType: CustomMonitor}
//
// The format may change between releases; do not parse it.
func (v VariableMonitoringType) String() string {
	text := newClassText("VariableMonitoringType")
	text.add("id", v.id.String())
	text.add("transaction", strconv.FormatBool(v.transaction))
	text.add("value", v.value.String())
	text.add("type", v.typ.String())
	text.add("severity", v.severity.String())
	text.add("eventNotificationType", v.eventNotificationType.String())
	addOptional(text, "customData", v.customData)

	return text.String()
}

// validate reports whether the [VariableMonitoringType] meets the rules of
// section 2.118 and of the sections of its fields. It returns nil for every
// value from [NewVariableMonitoringType]. validate never panics.
func (v VariableMonitoringType) validate() error {
	return errors.Join(
		integerRange(
			"id",
			nonNegativeType,
			nonNegativeRule,
			variableMonitoringSection,
			&v.id,
			minNonNegative,
			math.MaxInt32,
		),
		requiredEnum(
			"type",
			"MonitorEnumType",
			v.typ,
			variableMonitoringTypeRule,
			variableMonitoringSection,
			"Enumerations 3.65",
		),
		integerRange(
			"severity",
			nonNegativeType,
			severityRule,
			variableMonitoringSection,
			&v.severity,
			minNonNegative,
			maxSeverity,
		),
		requiredEnum(
			"eventNotificationType",
			"EventNotificationEnumType",
			v.eventNotificationType,
			variableMonitoringEventNotificationTypeRule,
			variableMonitoringSection,
			"Enumerations 3.38",
		),
	)
}
