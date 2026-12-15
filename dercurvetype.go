package ocpp21types

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*DERCurveType)(nil)

const (
	// curveStartTimeRule is the description of startTime in section 2.37.
	curveStartTimeRule = "Optional. Point in time when this curve will " +
		"become activated. Only absent when default is true."
	// curveDurationRule is the description of duration in section 2.37.
	curveDurationRule = "Optional. Duration in seconds that this curve " +
		"will be active. Only absent when default is true."
	// derCurveSection is the section of Part 2 that defines DERCurveType.
	derCurveSection = "Datatypes 2.37"
	// yUnitRule is the description of yUnit in section 2.37.
	yUnitRule = "Required. Unit of the Y-axis of DER curve"
	// curveDataRule is the description of curveData in section 2.37, with its
	// cardinality.
	curveDataRule = "Required. Coordinates of the DER curve. X-axis is " +
		"determined by curveType. Y-axis is determined by yUnit. " +
		"[cardinality 1..10]"
	// curveDataField is the spec name of the field curveData.
	curveDataField = "curveData"
	// curveDataMax is the most items curveData can hold (cardinality 1..10).
	curveDataMax = 10
)

// DERCurveTypeFields holds the validated fields of a [DERCurveType] (section
// 2.37). Build each field with its own constructor; [NewDERCurveType] checks
// them.
type DERCurveTypeFields struct {
	// Priority is priority, integer, 0 <= val, 1..1. Spec: "Required. Priority
	// of curve (0=highest)"
	Priority Integer
	// YUnit is yUnit, [DERUnitEnumType], 1..1 (section 3.35). Spec: "Required.
	// Unit of the Y-axis of DER curve"
	YUnit DERUnitEnumType
	// ResponseTime is responseTime, decimal, 0..1. Spec: "Optional. Open loop
	// response time, the time to ramp up to 90% of the new target in response
	// to the change in voltage, in seconds. A value of 0 is used to mean no
	// limit. When not present, the device should follow its default behavior."
	// Set it to nil to leave the field absent.
	ResponseTime *Decimal
	// StartTime is startTime, dateTime, 0..1. Spec: "Optional. Point in time
	// when this curve will become activated. Only absent when default is true."
	// Set it to nil to leave the field absent.
	StartTime *DateTime
	// Duration is duration, decimal, 0..1. Spec: "Optional. Duration in seconds
	// that this curve will be active. Only absent when default is true." Set it
	// to nil to leave the field absent.
	Duration *Decimal
	// Hysteresis is hysteresis, [HysteresisType], 0..1 (section 2.59). Spec:
	// "Optional. Hysteresis parameters for curve." Set it to nil to leave the
	// field absent.
	Hysteresis *HysteresisType
	// VoltageParams is voltageParams, [VoltageParamsType], 0..1 (section
	// 2.120). Spec: "Optional. Additional parameters for voltage curves." Set
	// it to nil to leave the field absent.
	VoltageParams *VoltageParamsType
	// ReactivePowerParams is reactivePowerParams, [ReactivePowerParamsType],
	// 0..1 (section 2.82). Spec: "Optional. Additional parameters for VoltVar
	// curve." Set it to nil to leave the field absent.
	ReactivePowerParams *ReactivePowerParamsType
	// CurveData is curveData, [DERCurvePointsType], 1..10 (section 2.36). Spec:
	// "Required. Coordinates of the DER curve. X-axis is determined by
	// curveType. Y-axis is determined by yUnit."
	CurveData []DERCurvePointsType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// DERCurveType is the OCPP 2.1 class DERCurveType. Section 2.37 gives it no
// description.
//
// Fields: priority (integer, 0 <= val, 1..1), yUnit ([DERUnitEnumType], 1..1),
// responseTime (decimal, 0..1), startTime (dateTime, 0..1), duration (decimal,
// 0..1), hysteresis ([HysteresisType], 0..1), voltageParams
// ([VoltageParamsType], 0..1), reactivePowerParams ([ReactivePowerParamsType],
// 0..1), curveData ([DERCurvePointsType], 1..10) and customData
// ([CustomDataType], 0..1).
//
// The zero value DERCurveType{} is not valid.
//
// DERCurveType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.37 DERCurveType.
type DERCurveType struct {
	priority            Integer
	yUnit               DERUnitEnumType
	responseTime        *Decimal
	startTime           *DateTime
	duration            *Decimal
	hysteresis          *HysteresisType
	voltageParams       *VoltageParamsType
	reactivePowerParams *ReactivePowerParamsType
	curveData           []DERCurvePointsType
	customData          *CustomDataType
}

// NewDERCurveType creates a new [DERCurveType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Priority is in the range "0 <= val" (section 2.37). A value out of the
//     range wraps [ErrInvalidValue].
//   - YUnit is "Required" and is a [DERUnitEnumType] value (sections 2.37 and
//     3.35). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - VoltageParams, when set, meets the rules of [VoltageParamsType] (section
//     2.120). The Field of its error starts with "voltageParams.".
//   - CurveData has 1 to 10 items (section 2.37, cardinality 1..10). An empty
//     list wraps ErrEmptyValue; more items wrap ErrInvalidValue.
func NewDERCurveType(
	fields DERCurveTypeFields,
) (DERCurveType, error) {
	derCurve := DERCurveType{
		priority:            fields.Priority,
		yUnit:               fields.YUnit,
		responseTime:        copyPointer(fields.ResponseTime),
		startTime:           copyPointer(fields.StartTime),
		duration:            copyPointer(fields.Duration),
		hysteresis:          copyPointer(fields.Hysteresis),
		voltageParams:       copyPointer(fields.VoltageParams),
		reactivePowerParams: copyPointer(fields.ReactivePowerParams),
		curveData:           cloneList(fields.CurveData),
		customData:          copyPointer(fields.CustomData),
	}

	err := derCurve.validate()
	if err != nil {
		return DERCurveType{}, err
	}

	return derCurve, nil
}

// Priority returns priority (section 2.37).
func (d DERCurveType) Priority() Integer {
	return d.priority
}

// YUnit returns yUnit (section 2.37).
func (d DERCurveType) YUnit() DERUnitEnumType {
	return d.yUnit
}

// ResponseTime returns a copy of responseTime (section 2.37), or nil if the
// field is absent.
func (d DERCurveType) ResponseTime() *Decimal {
	return copyPointer(d.responseTime)
}

// StartTime returns a copy of startTime (section 2.37), or nil if the field is
// absent.
func (d DERCurveType) StartTime() *DateTime {
	return copyPointer(d.startTime)
}

// Duration returns a copy of duration (section 2.37), or nil if the field is
// absent.
func (d DERCurveType) Duration() *Decimal {
	return copyPointer(d.duration)
}

// Hysteresis returns a copy of hysteresis (section 2.37), or nil if the field
// is absent.
func (d DERCurveType) Hysteresis() *HysteresisType {
	return copyPointer(d.hysteresis)
}

// VoltageParams returns a copy of voltageParams (section 2.37), or nil if the
// field is absent.
func (d DERCurveType) VoltageParams() *VoltageParamsType {
	return copyPointer(d.voltageParams)
}

// ReactivePowerParams returns a copy of reactivePowerParams (section 2.37), or
// nil if the field is absent.
func (d DERCurveType) ReactivePowerParams() *ReactivePowerParamsType {
	return copyPointer(d.reactivePowerParams)
}

// CurveData returns a copy of curveData (section 2.37). A change to the
// returned slice does not change the [DERCurveType].
func (d DERCurveType) CurveData() []DERCurvePointsType {
	return slices.Clone(d.curveData)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (d DERCurveType) CustomData() *CustomDataType {
	return copyPointer(d.customData)
}

// String returns a text form of the [DERCurveType] for debugging. It lists
// each field that is set, in spec order, under its spec field name, and a list
// only by its length. For example:
//
//	DERCurveType{priority: 0, yUnit: PctMaxVar,
//		startTime: 2026-12-14T08:00:00Z, duration: 3600, curveData: [4 items]}
//
// The format may change between releases; do not parse it.
func (d DERCurveType) String() string {
	text := newClassText("DERCurveType")
	text.add("priority", d.priority.String())
	text.add("yUnit", d.yUnit.String())
	addOptional(text, "responseTime", d.responseTime)
	addOptional(text, "startTime", d.startTime)
	addOptional(text, "duration", d.duration)
	addOptional(text, "hysteresis", d.hysteresis)
	addOptional(text, "voltageParams", d.voltageParams)
	addOptional(text, "reactivePowerParams", d.reactivePowerParams)
	text.list(curveDataField, len(d.curveData))
	addOptional(text, "customData", d.customData)

	return text.String()
}

// validate reports whether the [DERCurveType] meets the rules of section 2.37
// and of the sections of its fields. It returns nil for every value from
// [NewDERCurveType]. validate never panics.
func (d DERCurveType) validate() error {
	return errors.Join(
		integerRange(
			"priority",
			nonNegativeType,
			nonNegativeRule,
			derCurveSection,
			&d.priority,
			minNonNegative,
			math.MaxInt32,
		),
		requiredEnum(
			"yUnit",
			"DERUnitEnumType",
			d.yUnit,
			yUnitRule,
			derCurveSection,
			"Enumerations 3.35",
		),
		optionalClass("voltageParams", d.voltageParams),
		d.checkCurveDataCount(),
	)
}

// checkCurveDataCount reports whether curveData has 1 to 10 items (cardinality
// 1..10).
func (d DERCurveType) checkCurveDataCount() error {
	count := len(d.curveData)
	if count == noLength {
		return emptyValue(
			curveDataField,
			"DERCurvePointsType",
			curveDataRule,
			derCurveSection,
		)
	}

	return maxItems(
		curveDataField,
		"DERCurvePointsType",
		curveDataRule,
		derCurveSection,
		count,
		curveDataMax,
	)
}
