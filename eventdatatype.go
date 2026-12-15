package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*EventDataType)(nil)

const (
	// eventDataSection is the section of Part 2 that defines EventDataType.
	eventDataSection = "Datatypes 2.43"
	// triggerRule is the description of trigger in section 2.43.
	triggerRule = "Required. Type of trigger for this event, e.g. exceeding" +
		" a threshold value."
	// eventNotificationTypeRule is the description of eventNotificationType in
	// section 2.43.
	eventNotificationTypeRule = "Required. Specifies the event notification" +
		" type of the message."
)

// EventDataTypeFields holds the validated fields of an [EventDataType]
// (section 2.43). Build each field with its own constructor;
// [NewEventDataType] checks them.
type EventDataTypeFields struct {
	// EventId is eventId, integer, 0 <= val, 1..1. Spec: "Required. Identifies
	// the event. This field can be referred to as a cause by other events."
	EventId Integer
	// Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Timestamp of the
	// moment the report was generated."
	Timestamp DateTime
	// Trigger is trigger, [EventTriggerEnumType], 1..1 (section 3.39). Spec:
	// "Required. Type of trigger for this event, e.g. exceeding a threshold
	// value."
	Trigger EventTriggerEnumType
	// Cause is cause, integer, 0 <= val, 0..1. Spec: "Optional. Refers to the
	// Id of an event that is considered to be the cause for this event." Set it
	// to nil to leave the field absent.
	Cause *Integer
	// ActualValue is actualValue, string[0..2500], 1..1. Spec: "Required.
	// Actual value (attributeType Actual) of the variable. The Configuration
	// Variable ReportingValueSize can be used to limit
	// GetVariableResult.attributeValue, VariableAttribute.value and
	// EventData.actualValue. The max size of these values will always remain
	// equal."
	ActualValue String2500
	// TechCode is techCode, string[0..50], 0..1. Spec: "Optional. Technical
	// (error) code as reported by component." Set it to nil to leave the field
	// absent.
	TechCode *String50
	// TechInfo is techInfo, string[0..500], 0..1. Spec: "Optional. Technical
	// detail information as reported by component." Set it to nil to leave the
	// field absent.
	TechInfo *String500
	// Cleared is cleared, boolean, 0..1. Spec: "Optional. Cleared is set to
	// true to report the clearing of a monitored situation, i.e. a 'return to
	// normal'." Set it to nil to leave the field absent.
	Cleared *bool
	// TransactionId is transactionId, identifierString[0..36], 0..1. Spec:
	// "Optional. If an event notification is linked to a specific transaction,
	// this field can be used to specify its transactionId." Set it to nil to
	// leave the field absent.
	TransactionId *IdentifierString36
	// VariableMonitoringId is variableMonitoringId, integer, 0 <= val, 0..1.
	// Spec: "Optional. Identifies the VariableMonitoring which triggered the
	// event." Set it to nil to leave the field absent.
	VariableMonitoringId *Integer
	// EventNotificationType is eventNotificationType,
	// [EventNotificationEnumType], 1..1 (section 3.38). Spec: "Required.
	// Specifies the event notification type of the message."
	EventNotificationType EventNotificationEnumType
	// Severity is severity, integer, 0 <= val, 0..1. Spec: "Optional. (2.1)
	// Severity associated with the monitor in variableMonitoringId or with the
	// hardwired notification." Set it to nil to leave the field absent.
	Severity *Integer
	// Component is component, [ComponentType], 1..1 (section 2.25). Spec:
	// "Required. Component for which event is notified."
	Component ComponentType
	// Variable is variable, [VariableType], 1..1 (section 2.119). Spec:
	// "Required. Variable for which event is notified."
	Variable VariableType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// EventDataType is the OCPP 2.1 class EventDataType: "Class to report an event
// notification for a component-variable."
//
// Fields: eventId (integer, 0 <= val, 1..1), timestamp (dateTime, 1..1),
// trigger ([EventTriggerEnumType], 1..1), cause (integer, 0 <= val, 0..1),
// actualValue (string[0..2500], 1..1), techCode (string[0..50], 0..1),
// techInfo (string[0..500], 0..1), cleared (boolean, 0..1), transactionId
// (identifierString[0..36], 0..1), variableMonitoringId (integer, 0 <= val,
// 0..1), eventNotificationType ([EventNotificationEnumType], 1..1), severity
// (integer, 0 <= val, 0..1), component ([ComponentType], 1..1), variable
// ([VariableType], 1..1) and customData ([CustomDataType], 0..1).
//
// The zero value EventDataType{} is not valid.
//
// Do not compare two EventDataType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.43 EventDataType.
type EventDataType struct {
	eventId               Integer
	timestamp             DateTime
	trigger               EventTriggerEnumType
	cause                 *Integer
	actualValue           String2500
	techCode              *String50
	techInfo              *String500
	cleared               *bool
	transactionId         *IdentifierString36
	variableMonitoringId  *Integer
	eventNotificationType EventNotificationEnumType
	severity              *Integer
	component             ComponentType
	variable              VariableType
	customData            *CustomDataType
}

// NewEventDataType creates a new [EventDataType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - EventId is in the range "0 <= val" (section 2.43). A value out of the
//     range wraps [ErrInvalidValue].
//   - Trigger is "Required" and is an [EventTriggerEnumType] value (sections
//     2.43 and 3.39). An empty value wraps [ErrEmptyValue]; any other value
//     wraps [ErrInvalidValue].
//   - Cause, when set, is in the range "0 <= val" (section 2.43). A value out
//     of the range wraps [ErrInvalidValue].
//   - VariableMonitoringId, when set, is in the range "0 <= val" (section
//     2.43). A value out of the range wraps [ErrInvalidValue].
//   - EventNotificationType is "Required" and is an
//     [EventNotificationEnumType] value (sections 2.43 and 3.38). An empty
//     value wraps [ErrEmptyValue]; any other value wraps [ErrInvalidValue].
//   - Severity, when set, is in the range "0 <= val" (section 2.43). A value
//     out of the range wraps [ErrInvalidValue].
func NewEventDataType(
	fields EventDataTypeFields,
) (EventDataType, error) {
	eventData := EventDataType{
		eventId:               fields.EventId,
		timestamp:             fields.Timestamp,
		trigger:               fields.Trigger,
		cause:                 copyPointer(fields.Cause),
		actualValue:           fields.ActualValue,
		techCode:              copyPointer(fields.TechCode),
		techInfo:              copyPointer(fields.TechInfo),
		cleared:               copyPointer(fields.Cleared),
		transactionId:         copyPointer(fields.TransactionId),
		variableMonitoringId:  copyPointer(fields.VariableMonitoringId),
		eventNotificationType: fields.EventNotificationType,
		severity:              copyPointer(fields.Severity),
		component:             fields.Component,
		variable:              fields.Variable,
		customData:            copyPointer(fields.CustomData),
	}

	err := eventData.validate()
	if err != nil {
		return EventDataType{}, err
	}

	return eventData, nil
}

// EventId returns eventId (section 2.43).
func (e EventDataType) EventId() Integer {
	return e.eventId
}

// Timestamp returns timestamp (section 2.43).
func (e EventDataType) Timestamp() DateTime {
	return e.timestamp
}

// Trigger returns trigger (section 2.43).
func (e EventDataType) Trigger() EventTriggerEnumType {
	return e.trigger
}

// Cause returns a copy of cause (section 2.43), or nil if the field is absent.
func (e EventDataType) Cause() *Integer {
	return copyPointer(e.cause)
}

// ActualValue returns actualValue (section 2.43).
func (e EventDataType) ActualValue() String2500 {
	return e.actualValue
}

// TechCode returns a copy of techCode (section 2.43), or nil if the field is
// absent.
func (e EventDataType) TechCode() *String50 {
	return copyPointer(e.techCode)
}

// TechInfo returns a copy of techInfo (section 2.43), or nil if the field is
// absent.
func (e EventDataType) TechInfo() *String500 {
	return copyPointer(e.techInfo)
}

// Cleared returns a copy of cleared (section 2.43), or nil if the field is
// absent.
func (e EventDataType) Cleared() *bool {
	return copyPointer(e.cleared)
}

// TransactionId returns a copy of transactionId (section 2.43), or nil if the
// field is absent.
func (e EventDataType) TransactionId() *IdentifierString36 {
	return copyPointer(e.transactionId)
}

// VariableMonitoringId returns a copy of variableMonitoringId (section 2.43),
// or nil if the field is absent.
func (e EventDataType) VariableMonitoringId() *Integer {
	return copyPointer(e.variableMonitoringId)
}

// EventNotificationType returns eventNotificationType (section 2.43).
func (e EventDataType) EventNotificationType() EventNotificationEnumType {
	return e.eventNotificationType
}

// Severity returns a copy of severity (section 2.43), or nil if the field is
// absent.
func (e EventDataType) Severity() *Integer {
	return copyPointer(e.severity)
}

// Component returns component (section 2.43).
func (e EventDataType) Component() ComponentType {
	return e.component
}

// Variable returns variable (section 2.43).
func (e EventDataType) Variable() VariableType {
	return e.variable
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (e EventDataType) CustomData() *CustomDataType {
	return copyPointer(e.customData)
}

// String returns a text form of the [EventDataType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	EventDataType{eventId: 12, timestamp: 2026-12-14T08:00:00Z,
//		trigger: Alerting, actualValue: 251,
//		eventNotificationType: CustomMonitor,
//		component: ComponentType{name: EVSE},
//		variable: VariableType{name: Power}}
//
// The format may change between releases; do not parse it.
func (e EventDataType) String() string {
	text := newClassText("EventDataType")
	text.add("eventId", e.eventId.String())
	text.add("timestamp", e.timestamp.String())
	text.add("trigger", e.trigger.String())
	addOptional(text, "cause", e.cause)
	text.add("actualValue", e.actualValue.String())
	addOptional(text, "techCode", e.techCode)
	addOptional(text, "techInfo", e.techInfo)
	addOptionalBool(text, "cleared", e.cleared)
	addOptional(text, "transactionId", e.transactionId)
	addOptional(text, "variableMonitoringId", e.variableMonitoringId)
	text.add("eventNotificationType", e.eventNotificationType.String())
	addOptional(text, "severity", e.severity)
	text.add("component", e.component.String())
	text.add("variable", e.variable.String())
	addOptional(text, "customData", e.customData)

	return text.String()
}

// validate reports whether the [EventDataType] meets the rules of section 2.43
// and of the sections of its fields. It returns nil for every value from
// [NewEventDataType]. validate never panics.
func (e EventDataType) validate() error {
	return errors.Join(
		integerRange(
			"eventId",
			nonNegativeType,
			nonNegativeRule,
			eventDataSection,
			&e.eventId,
			minNonNegative,
			math.MaxInt32,
		),
		requiredEnum(
			"trigger",
			"EventTriggerEnumType",
			e.trigger,
			triggerRule,
			eventDataSection,
			"Enumerations 3.39",
		),
		integerRange(
			"cause",
			nonNegativeType,
			nonNegativeRule,
			eventDataSection,
			e.cause,
			minNonNegative,
			math.MaxInt32,
		),
		integerRange(
			"variableMonitoringId",
			nonNegativeType,
			nonNegativeRule,
			eventDataSection,
			e.variableMonitoringId,
			minNonNegative,
			math.MaxInt32,
		),
		requiredEnum(
			"eventNotificationType",
			"EventNotificationEnumType",
			e.eventNotificationType,
			eventNotificationTypeRule,
			eventDataSection,
			"Enumerations 3.38",
		),
		integerRange(
			"severity",
			nonNegativeType,
			nonNegativeRule,
			eventDataSection,
			e.severity,
			minNonNegative,
			math.MaxInt32,
		),
	)
}
