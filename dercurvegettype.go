package ocpp21types

import (
	"errors"
	"fmt"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*DERCurveGetType)(nil)

const (
	// derCurveGetSection is the section of Part 2 that defines DERCurveGetType.
	derCurveGetSection = "Datatypes 2.35"
	// curveTypeRule is the description of curveType in section 2.35.
	curveTypeRule = "Required. Type of DER curve"
)

// DERCurveGetTypeFields holds the validated fields of a [DERCurveGetType]
// (section 2.35). Build each field with its own constructor;
// [NewDERCurveGetType] checks them.
type DERCurveGetTypeFields struct {
	// Id is id, identifierString[0..36], 1..1. Spec: "Required. Id of DER
	// curve"
	Id IdentifierString36
	// CurveType is curveType, [DERControlEnumType], 1..1 (section 3.33). Spec:
	// "Required. Type of DER curve"
	CurveType DERControlEnumType
	// IsDefault is isDefault, boolean, 1..1. Spec: "Required. True if this is a
	// default curve"
	IsDefault bool
	// IsSuperseded is isSuperseded, boolean, 1..1. Spec: "Required. True if
	// this setting is superseded by a higher priority setting (i.e. lower value
	// of priority)"
	IsSuperseded bool
	// Curve is curve, [DERCurveType], 1..1 (section 2.37). Spec: "Required.
	// Parameters defining the DER curve"
	Curve DERCurveType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// DERCurveGetType is the OCPP 2.1 class DERCurveGetType. Section 2.35 gives it
// no description.
//
// Fields: id (identifierString[0..36], 1..1), curveType ([DERControlEnumType],
// 1..1), isDefault (boolean, 1..1), isSuperseded (boolean, 1..1), curve
// ([DERCurveType], 1..1) and customData ([CustomDataType], 0..1).
//
// The zero value DERCurveGetType{} is not valid.
//
// Do not compare two DERCurveGetType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.35 DERCurveGetType.
type DERCurveGetType struct {
	id           IdentifierString36
	curveType    DERControlEnumType
	isDefault    bool
	isSuperseded bool
	curve        DERCurveType
	customData   *CustomDataType
}

// NewDERCurveGetType creates a new [DERCurveGetType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - CurveType is "Required" and is a [DERControlEnumType] value (sections
//     2.35 and 3.33). An empty value wraps [ErrEmptyValue]; any other value
//     wraps [ErrInvalidValue].
//   - Curve meets the rules of [DERCurveType] (section 2.37). The Field of its
//     error starts with "curve.".
//   - Curve has a StartTime and a Duration unless IsDefault is true (section
//     2.37): "Only absent when default is true". A missing one wraps
//     [ErrEmptyValue], with the Field "curve.startTime" or "curve.duration".
func NewDERCurveGetType(
	fields DERCurveGetTypeFields,
) (DERCurveGetType, error) {
	derCurveGet := DERCurveGetType{
		id:           fields.Id,
		curveType:    fields.CurveType,
		isDefault:    fields.IsDefault,
		isSuperseded: fields.IsSuperseded,
		curve:        fields.Curve,
		customData:   copyPointer(fields.CustomData),
	}

	err := derCurveGet.validate()
	if err != nil {
		return DERCurveGetType{}, err
	}

	return derCurveGet, nil
}

// Id returns id (section 2.35).
func (d DERCurveGetType) Id() IdentifierString36 {
	return d.id
}

// CurveType returns curveType (section 2.35).
func (d DERCurveGetType) CurveType() DERControlEnumType {
	return d.curveType
}

// IsDefault returns isDefault (section 2.35).
func (d DERCurveGetType) IsDefault() bool {
	return d.isDefault
}

// IsSuperseded returns isSuperseded (section 2.35).
func (d DERCurveGetType) IsSuperseded() bool {
	return d.isSuperseded
}

// Curve returns curve (section 2.35).
func (d DERCurveGetType) Curve() DERCurveType {
	return d.curve
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (d DERCurveGetType) CustomData() *CustomDataType {
	return copyPointer(d.customData)
}

// String returns a text form of the [DERCurveGetType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	DERCurveGetType{id: curve-1, curveType: VoltVar, isDefault: false,
//		isSuperseded: false, curve: DERCurveType{priority: 0,
//		yUnit: PctMaxVar, curveData: [4 items]}}
//
// The format may change between releases; do not parse it.
func (d DERCurveGetType) String() string {
	text := newClassText("DERCurveGetType")
	text.add("id", d.id.String())
	text.add("curveType", d.curveType.String())
	text.add("isDefault", strconv.FormatBool(d.isDefault))
	text.add("isSuperseded", strconv.FormatBool(d.isSuperseded))
	text.add("curve", d.curve.String())
	addOptional(text, "customData", d.customData)

	return text.String()
}

// validate reports whether the [DERCurveGetType] meets the rules of section
// 2.35 and of the sections of its fields. It returns nil for every value from
// [NewDERCurveGetType]. validate never panics.
func (d DERCurveGetType) validate() error {
	return errors.Join(
		requiredEnum(
			"curveType",
			"DERControlEnumType",
			d.curveType,
			curveTypeRule,
			derCurveGetSection,
			"Enumerations 3.33",
		),
		inField("curve", d.curve.validate()),
		d.checkActivation(),
	)
}

// checkActivation reports whether the curve of a setting that is not a
// default has a startTime and a duration (section 2.37).
func (d DERCurveGetType) checkActivation() error {
	if d.isDefault {
		return nil
	}

	var startTime, duration error
	if d.curve.startTime == nil {
		startTime = emptyValue(
			"curve.startTime",
			dateTimeType,
			curveStartTimeRule,
			derCurveSection,
		)
	}

	if d.curve.duration == nil {
		duration = emptyValue(
			"curve.duration", decimalType, curveDurationRule, derCurveSection,
		)
	}

	return errors.Join(startTime, duration)
}
