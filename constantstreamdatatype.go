package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ConstantStreamDataType)(nil)

// constantStreamDataSection is the section of Part 2 that defines
// ConstantStreamDataType.
const constantStreamDataSection = "Datatypes 2.28"

// ConstantStreamDataTypeFields holds the validated fields of a
// [ConstantStreamDataType] (section 2.28). Build each field with its own
// constructor; [NewConstantStreamDataType] checks them.
type ConstantStreamDataTypeFields struct {
	// Id is id, integer, 0 <= val, 1..1. Spec: "Required. Uniquely
	// identifies the stream"
	Id Integer
	// VariableMonitoringId is variableMonitoringId, integer, 0 <= val, 1..1.
	// Spec: "Required. Id of monitor used to report his event. It can be a
	// preconfigured or hardwired monitor."
	VariableMonitoringId Integer
	// Params is params, [PeriodicEventStreamParamsType], 1..1 (section
	// 2.75). Spec: "Required. Max time and items parameters"
	Params PeriodicEventStreamParamsType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ConstantStreamDataType is the OCPP 2.1 class ConstantStreamDataType.
// Section 2.28 gives it no description; it identifies a periodic event
// stream and its parameters.
//
// Fields: id (integer, 0 <= val, 1..1), variableMonitoringId (integer, 0
// <= val, 1..1), params ([PeriodicEventStreamParamsType], 1..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value ConstantStreamDataType{} is valid: id and
// variableMonitoringId are 0, and params has no field set.
//
// Do not compare two ConstantStreamDataType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.28
// ConstantStreamDataType.
type ConstantStreamDataType struct {
	id                   Integer
	variableMonitoringId Integer
	params               PeriodicEventStreamParamsType
	customData           *CustomDataType
}

// NewConstantStreamDataType creates a new [ConstantStreamDataType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Id and VariableMonitoringId are at least 0 ("integer, 0 <= val",
//     section 2.28). A value below 0 wraps [ErrInvalidValue].
//   - Params meets the rules of [PeriodicEventStreamParamsType]. The Field
//     of its error starts with "params.".
func NewConstantStreamDataType(
	fields ConstantStreamDataTypeFields,
) (ConstantStreamDataType, error) {
	stream := ConstantStreamDataType{
		id:                   fields.Id,
		variableMonitoringId: fields.VariableMonitoringId,
		params:               fields.Params,
		customData:           copyPointer(fields.CustomData),
	}

	err := stream.validate()
	if err != nil {
		return ConstantStreamDataType{}, err
	}

	return stream, nil
}

// Id returns id (section 2.28).
func (c ConstantStreamDataType) Id() Integer {
	return c.id
}

// VariableMonitoringId returns variableMonitoringId (section 2.28).
func (c ConstantStreamDataType) VariableMonitoringId() Integer {
	return c.variableMonitoringId
}

// Params returns params (section 2.28).
func (c ConstantStreamDataType) Params() PeriodicEventStreamParamsType {
	return c.params
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ConstantStreamDataType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ConstantStreamDataType] for
// debugging. It lists each field that is set, in spec order, under its
// spec field name. For example:
//
//	ConstantStreamDataType{id: 1, variableMonitoringId: 7,
//		params: PeriodicEventStreamParamsType{interval: 60}}
//
// The format may change between releases; do not parse it.
func (c ConstantStreamDataType) String() string {
	text := newClassText("ConstantStreamDataType")
	text.add("id", c.id.String())
	text.add("variableMonitoringId", c.variableMonitoringId.String())
	text.add("params", c.params.String())
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ConstantStreamDataType] meets the rules of
// section 2.28 and of the sections of its fields. It returns nil for every
// value from [NewConstantStreamDataType] and for the zero value
// ConstantStreamDataType{}. validate never panics.
func (c ConstantStreamDataType) validate() error {
	return errors.Join(
		integerRange(
			"id",
			nonNegativeType,
			nonNegativeRule,
			constantStreamDataSection,
			&c.id,
			minNonNegative,
			math.MaxInt32,
		),
		integerRange(
			"variableMonitoringId",
			nonNegativeType,
			nonNegativeRule,
			constantStreamDataSection,
			&c.variableMonitoringId,
			minNonNegative,
			math.MaxInt32,
		),
		inField("params", c.params.validate()),
	)
}
