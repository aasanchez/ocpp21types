package ocpp21types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*SampledValueType)(nil)

// SampledValueTypeFields holds the validated fields of a
// [SampledValueType] (section 2.87). Build each field with its own
// constructor; [NewSampledValueType] checks them.
type SampledValueTypeFields struct {
	// Value is value, decimal, 1..1. Spec: "Required. Indicates the
	// measured value."
	Value Decimal
	// Measurand is measurand, [MeasurandEnumType], 0..1 (section 3.59).
	// Spec: "Optional. Type of measurement. Default =
	// "Energy.Active.Import.Register"" Set it to nil to leave the field
	// absent.
	Measurand *MeasurandEnumType
	// Context is context, [ReadingContextEnumType], 0..1 (section 3.82).
	// Spec: "Optional. Type of detail value: start, end or sample. Default
	// = "Sample.Periodic"" Set it to nil to leave the field absent.
	Context *ReadingContextEnumType
	// Phase is phase, [PhaseEnumType], 0..1 (section 3.77). Spec:
	// "Optional. Indicates how the measured value is to be interpreted. For
	// instance between L1 and neutral (L1-N) Please note that not all
	// values of phase are applicable to all Measurands. When phase is
	// absent, the measured value is interpreted as an overall value." Set
	// it to nil to leave the field absent.
	Phase *PhaseEnumType
	// Location is location, [LocationEnumType], 0..1 (section 3.56). Spec:
	// "Optional. Indicates where the measured value has been sampled.
	// Default = "Outlet"" Set it to nil to leave the field absent.
	Location *LocationEnumType
	// SignedMeterValue is signedMeterValue, [SignedMeterValueType], 0..1
	// (section 2.92). Spec: "Optional. Contains the MeterValueSignature
	// with sign/encoding method information." Set it to nil to leave the
	// field absent.
	SignedMeterValue *SignedMeterValueType
	// UnitOfMeasure is unitOfMeasure, [UnitOfMeasureType], 0..1 (section
	// 2.112). Spec: "Optional. Represents a UnitOfMeasure including a
	// multiplier" Set it to nil to leave the field absent.
	UnitOfMeasure *UnitOfMeasureType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SampledValueType is the OCPP 2.1 class SampledValueType: "Single
// sampled value in MeterValues. Each value can be accompanied by optional
// fields."
//
// Fields: value (decimal, 1..1), measurand ([MeasurandEnumType], 0..1),
// context ([ReadingContextEnumType], 0..1), phase ([PhaseEnumType], 0..1),
// location ([LocationEnumType], 0..1), signedMeterValue
// ([SignedMeterValueType], 0..1), unitOfMeasure ([UnitOfMeasureType],
// 0..1) and customData ([CustomDataType], 0..1).
//
// Section 2.87: "The value without any additional fields will be
// interpreted, as a register reading of active import energy in Wh
// (Watt-hour) units."
//
// Not checked, because section 2.87 names no pairs: "not all values of
// phase are applicable to all Measurands".
//
// Do not compare two SampledValueType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.87
// SampledValueType.
type SampledValueType struct {
	value            Decimal
	measurand        *MeasurandEnumType
	context          *ReadingContextEnumType
	phase            *PhaseEnumType
	location         *LocationEnumType
	signedMeterValue *SignedMeterValueType
	unitOfMeasure    *UnitOfMeasureType
	customData       *CustomDataType
}

// NewSampledValueType creates a new [SampledValueType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Measurand, when set, is a [MeasurandEnumType] value (section 3.59).
//   - Context, when set, is a [ReadingContextEnumType] value (section
//     3.82).
//   - Phase, when set, is a [PhaseEnumType] value (section 3.77).
//   - Location, when set, is a [LocationEnumType] value (section 3.56).
//
// An empty value wraps [ErrEmptyValue]; any other value that is not in the
// enumeration wraps [ErrInvalidValue].
func NewSampledValueType(
	fields SampledValueTypeFields,
) (SampledValueType, error) {
	sample := SampledValueType{
		value:            fields.Value,
		measurand:        copyPointer(fields.Measurand),
		context:          copyPointer(fields.Context),
		phase:            copyPointer(fields.Phase),
		location:         copyPointer(fields.Location),
		signedMeterValue: copyPointer(fields.SignedMeterValue),
		unitOfMeasure:    copyPointer(fields.UnitOfMeasure),
		customData:       copyPointer(fields.CustomData),
	}

	err := sample.validate()
	if err != nil {
		return SampledValueType{}, err
	}

	return sample, nil
}

// Value returns value (section 2.87).
func (s SampledValueType) Value() Decimal {
	return s.value
}

// Measurand returns a copy of measurand (section 2.87), or nil if the field
// is absent. The spec default is Energy.Active.Import.Register.
func (s SampledValueType) Measurand() *MeasurandEnumType {
	return copyPointer(s.measurand)
}

// Context returns a copy of context (section 2.87), or nil if the field is
// absent. The spec default is Sample.Periodic.
func (s SampledValueType) Context() *ReadingContextEnumType {
	return copyPointer(s.context)
}

// Phase returns a copy of phase (section 2.87), or nil if the field is
// absent. An absent phase means an overall value.
func (s SampledValueType) Phase() *PhaseEnumType {
	return copyPointer(s.phase)
}

// Location returns a copy of location (section 2.87), or nil if the field
// is absent. The spec default is Outlet.
func (s SampledValueType) Location() *LocationEnumType {
	return copyPointer(s.location)
}

// SignedMeterValue returns a copy of signedMeterValue (section 2.87), or
// nil if the field is absent.
func (s SampledValueType) SignedMeterValue() *SignedMeterValueType {
	return copyPointer(s.signedMeterValue)
}

// UnitOfMeasure returns a copy of unitOfMeasure (section 2.87), or nil if
// the field is absent.
func (s SampledValueType) UnitOfMeasure() *UnitOfMeasureType {
	return copyPointer(s.unitOfMeasure)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SampledValueType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SampledValueType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	SampledValueType{value: 230.1, measurand: Voltage, phase: L1-N}
//
// The format may change between releases; do not parse it.
func (s SampledValueType) String() string {
	text := newClassText("SampledValueType")
	text.add("value", s.value.String())
	addOptional(text, "measurand", s.measurand)
	addOptional(text, "context", s.context)
	addOptional(text, "phase", s.phase)
	addOptional(text, "location", s.location)
	addOptional(text, "signedMeterValue", s.signedMeterValue)
	addOptional(text, "unitOfMeasure", s.unitOfMeasure)
	addOptional(text, "customData", s.customData)

	return text.String()
}

// validate reports whether the [SampledValueType] meets the rules of
// section 2.87 and of its enumerations. It returns nil for every value
// from [NewSampledValueType] and for the zero value SampledValueType{}.
// validate never panics.
func (s SampledValueType) validate() error {
	return errors.Join(
		optionalEnum(
			"measurand",
			"MeasurandEnumType",
			s.measurand,
			"Enumerations 3.59",
		),
		optionalEnum(
			"context",
			"ReadingContextEnumType",
			s.context,
			"Enumerations 3.82",
		),
		optionalEnum("phase", "PhaseEnumType", s.phase, "Enumerations 3.77"),
		optionalEnum(
			"location",
			"LocationEnumType",
			s.location,
			"Enumerations 3.56",
		),
	)
}
