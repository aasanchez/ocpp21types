package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ClearMonitoringResultType)(nil)

const (
	// clearMonitoringResultSection is the section of Part 2 that defines
	// ClearMonitoringResultType.
	clearMonitoringResultSection = "Datatypes 2.23"
	// clearMonitoringResultStatusRule is the description of status in section
	// 2.23.
	clearMonitoringResultStatusRule = "Required. Result of the clear " +
		"request for this monitor, identified by its Id."
)

// ClearMonitoringResultTypeFields holds the validated fields of a
// [ClearMonitoringResultType] (section 2.23). Build each field with its own
// constructor; [NewClearMonitoringResultType] checks them.
type ClearMonitoringResultTypeFields struct {
	// Status is status, [ClearMonitoringStatusEnumType], 1..1 (section 3.22).
	// Spec: "Required. Result of the clear request for this monitor, identified
	// by its Id."
	Status ClearMonitoringStatusEnumType
	// Id is id, integer, 0 <= val, 1..1. Spec: "Required. Id of the monitor of
	// which a clear was requested."
	Id Integer
	// StatusInfo is statusInfo, [StatusInfoType], 0..1 (section 2.93). Spec:
	// "Optional. Element providing more information about the status." Set it
	// to nil to leave the field absent.
	StatusInfo *StatusInfoType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ClearMonitoringResultType is the OCPP 2.1 class ClearMonitoringResultType.
// Section 2.23 gives it no description.
//
// Fields: status ([ClearMonitoringStatusEnumType], 1..1), id (integer, 0 <=
// val, 1..1), statusInfo ([StatusInfoType], 0..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value ClearMonitoringResultType{} is not valid.
//
// Do not compare two ClearMonitoringResultType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.23
// ClearMonitoringResultType.
type ClearMonitoringResultType struct {
	status     ClearMonitoringStatusEnumType
	id         Integer
	statusInfo *StatusInfoType
	customData *CustomDataType
}

// NewClearMonitoringResultType creates a new [ClearMonitoringResultType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Status is "Required" and is a [ClearMonitoringStatusEnumType] value
//     (sections 2.23 and 3.22). An empty value wraps [ErrEmptyValue]; any
//     other value wraps [ErrInvalidValue].
//   - Id is in the range "0 <= val" (section 2.23). A value out of the range
//     wraps [ErrInvalidValue].
func NewClearMonitoringResultType(
	fields ClearMonitoringResultTypeFields,
) (ClearMonitoringResultType, error) {
	clearMonitoringResult := ClearMonitoringResultType{
		status:     fields.Status,
		id:         fields.Id,
		statusInfo: copyPointer(fields.StatusInfo),
		customData: copyPointer(fields.CustomData),
	}

	err := clearMonitoringResult.validate()
	if err != nil {
		return ClearMonitoringResultType{}, err
	}

	return clearMonitoringResult, nil
}

// Status returns status (section 2.23).
func (c ClearMonitoringResultType) Status() ClearMonitoringStatusEnumType {
	return c.status
}

// Id returns id (section 2.23).
func (c ClearMonitoringResultType) Id() Integer {
	return c.id
}

// StatusInfo returns a copy of statusInfo (section 2.23), or nil if the field
// is absent.
func (c ClearMonitoringResultType) StatusInfo() *StatusInfoType {
	return copyPointer(c.statusInfo)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ClearMonitoringResultType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ClearMonitoringResultType] for debugging.
// It lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	ClearMonitoringResultType{status: Accepted, id: 7}
//
// The format may change between releases; do not parse it.
func (c ClearMonitoringResultType) String() string {
	text := newClassText("ClearMonitoringResultType")
	text.add("status", c.status.String())
	text.add("id", c.id.String())
	addOptional(text, "statusInfo", c.statusInfo)
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ClearMonitoringResultType] meets the rules of
// section 2.23 and of the sections of its fields. It returns nil for every
// value from [NewClearMonitoringResultType]. validate never panics.
func (c ClearMonitoringResultType) validate() error {
	return errors.Join(
		requiredEnum(
			"status",
			"ClearMonitoringStatusEnumType",
			c.status,
			clearMonitoringResultStatusRule,
			clearMonitoringResultSection,
			"Enumerations 3.22",
		),
		integerRange(
			"id",
			nonNegativeType,
			nonNegativeRule,
			clearMonitoringResultSection,
			&c.id,
			minNonNegative,
			math.MaxInt32,
		),
	)
}
