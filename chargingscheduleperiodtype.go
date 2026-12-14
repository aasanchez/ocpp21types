package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingSchedulePeriodType)(nil)

const (
	// chargingSchedulePeriodSection is the section of Part 2 that defines
	// ChargingSchedulePeriodType.
	chargingSchedulePeriodSection = "Datatypes 2.18"
	// v2xFreqWattPointTypeName is the spec type of v2xFreqWattCurve.
	v2xFreqWattPointTypeName = "V2XFreqWattPointType"
	// localFrequencyUnitRule is the sentence of section 2.18 that ties
	// operationMode LocalFrequency to the chargingRateUnit of the schedule.
	localFrequencyUnitRule = "chargingRateUnit must be W for LocalFrequency " +
		"control"
	// numberPhasesType is the field type of numberPhases in section 2.18.
	numberPhasesType = "integer, 0 <= val <= 3"
	// numberPhasesRange is the range of numberPhases.
	numberPhasesRange = "0 <= val <= 3"
	// numberPhasesMax is the highest value of numberPhases.
	numberPhasesMax = 3
	// phaseToUseType is the field type of phaseToUse in section 2.18.
	phaseToUseType = "integer, 0 <= val <= 3"
	// phaseToUseRule is the description of phaseToUse in section 2.18. It
	// states the values 1 to 3 and that phaseToUse is only allowed when
	// numberPhases is 1.
	phaseToUseRule = "Optional. Values: 1..3, Used if numberPhases=1 and if " +
		"the EVSE is capable of switching the phase connected to the EV, " +
		"i.e. ACPhaseSwitchingSupported is defined and true. It’s not " +
		"allowed unless both conditions above are true. If both conditions " +
		"are true, and phaseToUse is omitted, the Charging Station / EVSE " +
		"will make the selection on its own."
	// phaseToUseField is the spec name of the field phaseToUse.
	phaseToUseField = "phaseToUse"
	// minPhaseToUse is the lowest value of phaseToUse: "Values: 1..3".
	minPhaseToUse = 1
	// singlePhase is the numberPhases that phaseToUse needs.
	singlePhase = 1
	// minCurvePoints is the fewest coordinates of a curve that is used:
	// "When used it must contain at least two coordinates".
	minCurvePoints = 2
	// phaseToUseMax is the highest value of phaseToUse.
	phaseToUseMax = 3
	// v2xFreqWattCurveRule is the description of v2xFreqWattCurve in section
	// 2.18, with its cardinality.
	v2xFreqWattCurveRule = "Optional. (2.1) Only required when " +
		"operationMode = LocalFrequency. When used it must contain at " +
		"least two coordinates to specify a power-frequency table to use " +
		"during this period. The table determines the value of setpoint " +
		"power for a given frequency. chargingRateUnit must be W for " +
		"LocalFrequency control. [cardinality 0..20]"
	// v2xSignalWattCurveRule is the description of v2xSignalWattCurve in
	// section 2.18, with its cardinality.
	v2xSignalWattCurveRule = "Optional. (2.1) Only used, but not required, " +
		"when operationMode = LocalFrequency. When used it must contain " +
		"at least two coordinates to specify a signal- frequency curve to" +
		" use during this period. The curve determines the value of " +
		"setpoint power for a given signal. chargingRateUnit must be W " +
		"for LocalFrequency control. [cardinality 0..20]"
	// v2xFreqWattCurveField is the spec name of the field v2xFreqWattCurve.
	v2xFreqWattCurveField = "v2xFreqWattCurve"
	// v2xFreqWattCurveMax is the most items v2xFreqWattCurve can hold
	// (cardinality 0..20).
	v2xFreqWattCurveMax = 20
	// v2xSignalWattCurveField is the spec name of the field v2xSignalWattCurve.
	v2xSignalWattCurveField = "v2xSignalWattCurve"
	// v2xSignalWattCurveMax is the most items v2xSignalWattCurve can hold
	// (cardinality 0..20).
	v2xSignalWattCurveMax = 20
)

// ChargingSchedulePeriodTypeFields holds the validated fields of a
// [ChargingSchedulePeriodType] (section 2.18). Build each field with its own
// constructor; [NewChargingSchedulePeriodType] checks them.
type ChargingSchedulePeriodTypeFields struct {
	// StartPeriod is startPeriod, integer, 1..1. Spec: "Required. Start of the
	// period, in seconds from the start of schedule. The value of StartPeriod
	// also defines the stop time of the previous period."
	StartPeriod Integer
	// Limit is limit, decimal, 0..1. Spec: "Optional. Optional only when not
	// required by the operationMode, as in CentralSetpoint, ExternalSetpoint,
	// ExternalLimits, LocalFrequency, LocalLoadBalancing. Charging rate limit
	// during the schedule period, in the applicable chargingRateUnit. This
	// SHOULD be a non- negative value; a negative value is only supported for
	// backwards compatibility with older systems that use a negative value to
	// specify a discharging limit. When using chargingRateUnit = W, this field
	// represents the sum of the power of all phases, unless values are provided
	// for L2 and L3, in which case this field represents phase L1." Set it to
	// nil to leave the field absent.
	Limit *Decimal
	// LimitL2 is limit_L2, decimal, 0..1. Spec: "Optional. (2.1) Charging rate
	// limit on phase L2 in the applicable chargingRateUnit." Set it to nil to
	// leave the field absent.
	LimitL2 *Decimal
	// LimitL3 is limit_L3, decimal, 0..1. Spec: "Optional. (2.1) Charging rate
	// limit on phase L3 in the applicable chargingRateUnit." Set it to nil to
	// leave the field absent.
	LimitL3 *Decimal
	// NumberPhases is numberPhases, integer, 0 <= val <= 3, 0..1. Spec:
	// "Optional. The number of phases that can be used for charging. For a DC
	// EVSE this field should be omitted. For an AC EVSE a default value of
	// numberPhases = 3 will be assumed if the field is absent." Set it to nil
	// to leave the field absent.
	NumberPhases *Integer
	// PhaseToUse is phaseToUse, integer, 0 <= val <= 3, 0..1. Spec: "Optional.
	// Values: 1..3, Used if numberPhases=1 and if the EVSE is capable of
	// switching the phase connected to the EV, i.e. ACPhaseSwitchingSupported
	// is defined and true. It’s not allowed unless both conditions above are
	// true. If both conditions are true, and phaseToUse is omitted, the
	// Charging Station / EVSE will make the selection on its own." Set it to
	// nil to leave the field absent.
	PhaseToUse *Integer
	// DischargeLimit is dischargeLimit, decimal, val <= 0, 0..1. Spec:
	// "Optional. (2.1) Limit in chargingRateUnit that the EV is allowed to
	// discharge with. Note, these are negative values in order to be consistent
	// with setpoint, which can be positive and negative. For AC this field
	// represents the sum of all phases, unless values are provided for L2 and
	// L3, in which case this field represents phase L1." Set it to nil to leave
	// the field absent.
	DischargeLimit *Decimal
	// DischargeLimitL2 is dischargeLimit_L2, decimal, val <= 0, 0..1. Spec:
	// "Optional. (2.1) Limit in chargingRateUnit on phase L2 that the EV is
	// allowed to discharge with." Set it to nil to leave the field absent.
	DischargeLimitL2 *Decimal
	// DischargeLimitL3 is dischargeLimit_L3, decimal, val <= 0, 0..1. Spec:
	// "Optional. (2.1) Limit in chargingRateUnit on phase L3 that the EV is
	// allowed to discharge with." Set it to nil to leave the field absent.
	DischargeLimitL3 *Decimal
	// Setpoint is setpoint, decimal, 0..1. Spec: "Optional. (2.1) Setpoint in
	// chargingRateUnit that the EV should follow as close as possible. Use
	// negative values for discharging. When a limit and/or dischargeLimit are
	// given the overshoot when following setpoint must remain within these
	// values. This field represents the sum of all phases, unless values are
	// provided for L2 and L3, in which case this field represents phase L1."
	// Set it to nil to leave the field absent.
	Setpoint *Decimal
	// SetpointL2 is setpoint_L2, decimal, 0..1. Spec: "Optional. (2.1) Setpoint
	// in chargingRateUnit that the EV should follow on phase L2 as close as
	// possible." Set it to nil to leave the field absent.
	SetpointL2 *Decimal
	// SetpointL3 is setpoint_L3, decimal, 0..1. Spec: "Optional. (2.1) Setpoint
	// in chargingRateUnit that the EV should follow on phase L3 as close as
	// possible." Set it to nil to leave the field absent.
	SetpointL3 *Decimal
	// SetpointReactive is setpointReactive, decimal, 0..1. Spec: "Optional.
	// (2.1) Setpoint for reactive power (or current) in chargingRateUnit that
	// the EV should follow as closely as possible. Positive values for
	// inductive, negative for capacitive reactive power or current. This field
	// represents the sum of all phases, unless values are provided for L2 and
	// L3, in which case this field represents phase L1." Set it to nil to leave
	// the field absent.
	SetpointReactive *Decimal
	// SetpointReactiveL2 is setpointReactive_L2, decimal, 0..1. Spec:
	// "Optional. (2.1) Setpoint for reactive power (or current) in
	// chargingRateUnit that the EV should follow on phase L2 as closely as
	// possible." Set it to nil to leave the field absent.
	SetpointReactiveL2 *Decimal
	// SetpointReactiveL3 is setpointReactive_L3, decimal, 0..1. Spec:
	// "Optional. (2.1) Setpoint for reactive power (or current) in
	// chargingRateUnit that the EV should follow on phase L3 as closely as
	// possible." Set it to nil to leave the field absent.
	SetpointReactiveL3 *Decimal
	// PreconditioningRequest is preconditioningRequest, boolean, 0..1. Spec:
	// "Optional. (2.1) If true, the EV should attempt to keep the BMS
	// preconditioned for this time interval." Set it to nil to leave the field
	// absent.
	PreconditioningRequest *bool
	// EvseSleep is evseSleep, boolean, 0..1. Spec: "Optional. (2.1) If true,
	// the EVSE must turn off power electronics/modules associated with this
	// transaction. Default value when absent is false." Set it to nil to leave
	// the field absent.
	EvseSleep *bool
	// V2xBaseline is v2xBaseline, decimal, 0..1. Spec: "Optional. (2.1) Power
	// value that, when present, is used as a baseline on top of which values
	// from v2xFreqWattCurve and v2xSignalWattCurve are added." Set it to nil to
	// leave the field absent.
	V2xBaseline *Decimal
	// OperationMode is operationMode, [OperationModeEnumType], 0..1 (section
	// 3.75). Spec: "Optional. (2.1) Charging operation mode to use during this
	// time interval. When absent defaults to ChargingOnly." Set it to nil to
	// leave the field absent.
	OperationMode *OperationModeEnumType
	// V2xFreqWattCurve is v2xFreqWattCurve, [V2XFreqWattPointType], 0..20
	// (section 2.114). Spec: "Optional. (2.1) Only required when operationMode
	// = LocalFrequency. When used it must contain at least two coordinates to
	// specify a power-frequency table to use during this period. The table
	// determines the value of setpoint power for a given frequency.
	// chargingRateUnit must be W for LocalFrequency control." Set it to nil to
	// leave the field absent; an empty list also leaves it absent.
	V2xFreqWattCurve []V2XFreqWattPointType
	// V2xSignalWattCurve is v2xSignalWattCurve, [V2XSignalWattPointType], 0..20
	// (section 2.115). Spec: "Optional. (2.1) Only used, but not required, when
	// operationMode = LocalFrequency. When used it must contain at least two
	// coordinates to specify a signal- frequency curve to use during this
	// period. The curve determines the value of setpoint power for a given
	// signal. chargingRateUnit must be W for LocalFrequency control." Set it to
	// nil to leave the field absent; an empty list also leaves it absent.
	V2xSignalWattCurve []V2XSignalWattPointType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingSchedulePeriodType is the OCPP 2.1 class ChargingSchedulePeriodType:
// "Charging schedule period structure defines a time period in a charging
// schedule. It is used in: CompositeScheduleType and in ChargingScheduleType.
// When used in a NotifyEVChargingScheduleRequest only startPeriod, limit,
// limit_L2, limit_L3 are relevant."
//
// Fields: startPeriod (integer, 1..1), limit (decimal, 0..1), limit_L2
// (decimal, 0..1), limit_L3 (decimal, 0..1), numberPhases (integer, 0 <= val
// <= 3, 0..1), phaseToUse (integer, 0 <= val <= 3, 0..1), dischargeLimit
// (decimal, val <= 0, 0..1), dischargeLimit_L2 (decimal, val <= 0, 0..1),
// dischargeLimit_L3 (decimal, val <= 0, 0..1), setpoint (decimal, 0..1),
// setpoint_L2 (decimal, 0..1), setpoint_L3 (decimal, 0..1), setpointReactive
// (decimal, 0..1), setpointReactive_L2 (decimal, 0..1), setpointReactive_L3
// (decimal, 0..1), preconditioningRequest (boolean, 0..1), evseSleep (boolean,
// 0..1), v2xBaseline (decimal, 0..1), operationMode ([OperationModeEnumType],
// 0..1), v2xFreqWattCurve ([V2XFreqWattPointType], 0..20), v2xSignalWattCurve
// ([V2XSignalWattPointType], 0..20) and customData ([CustomDataType], 0..1).
//
// The zero value ChargingSchedulePeriodType{} is valid.
//
// ChargingSchedulePeriodType holds a list, so == does not compile for it.
// Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.18
// ChargingSchedulePeriodType.
type ChargingSchedulePeriodType struct {
	startPeriod            Integer
	limit                  *Decimal
	limitL2                *Decimal
	limitL3                *Decimal
	numberPhases           *Integer
	phaseToUse             *Integer
	dischargeLimit         *Decimal
	dischargeLimitL2       *Decimal
	dischargeLimitL3       *Decimal
	setpoint               *Decimal
	setpointL2             *Decimal
	setpointL3             *Decimal
	setpointReactive       *Decimal
	setpointReactiveL2     *Decimal
	setpointReactiveL3     *Decimal
	preconditioningRequest *bool
	evseSleep              *bool
	v2xBaseline            *Decimal
	operationMode          *OperationModeEnumType
	v2xFreqWattCurve       []V2XFreqWattPointType
	v2xSignalWattCurve     []V2XSignalWattPointType
	customData             *CustomDataType
}

// NewChargingSchedulePeriodType creates a new [ChargingSchedulePeriodType]
// from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - NumberPhases, when set, is in the range "0 <= val <= 3" (section 2.18).
//     A value out of the range wraps [ErrInvalidValue].
//   - PhaseToUse, when set, is 1 to 3 (section 2.18): "Values: 1..3". A
//     value out of the range wraps [ErrInvalidValue].
//   - PhaseToUse, when set, comes with NumberPhases set to 1: "Used if
//     numberPhases=1 [...] It’s not allowed unless both conditions above are
//     true." Otherwise the error wraps [ErrInvalidValue].
//   - DischargeLimit, when set, is in the range "val <= 0" (section 2.18). A
//     value out of the range wraps [ErrInvalidValue].
//   - DischargeLimitL2, when set, is in the range "val <= 0" (section 2.18). A
//     value out of the range wraps [ErrInvalidValue].
//   - DischargeLimitL3, when set, is in the range "val <= 0" (section 2.18). A
//     value out of the range wraps [ErrInvalidValue].
//   - OperationMode, when set, is an [OperationModeEnumType] value (section
//     3.75). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - V2xFreqWattCurve has at most 20 items (section 2.18, cardinality 0..20).
//     More items wrap ErrInvalidValue.
//   - V2xSignalWattCurve has at most 20 items (section 2.18, cardinality
//     0..20). More items wrap ErrInvalidValue.
//   - V2xFreqWattCurve and V2xSignalWattCurve, when used, have at least two
//     items: "When used it must contain at least two coordinates". One item
//     wraps [ErrInvalidValue].
//   - V2xFreqWattCurve is present when OperationMode is LocalFrequency: "Only
//     required when operationMode = LocalFrequency". Otherwise the error
//     wraps [ErrEmptyValue].
func NewChargingSchedulePeriodType(
	fields ChargingSchedulePeriodTypeFields,
) (ChargingSchedulePeriodType, error) {
	chargingSchedulePeriod := ChargingSchedulePeriodType{
		startPeriod:            fields.StartPeriod,
		limit:                  copyPointer(fields.Limit),
		limitL2:                copyPointer(fields.LimitL2),
		limitL3:                copyPointer(fields.LimitL3),
		numberPhases:           copyPointer(fields.NumberPhases),
		phaseToUse:             copyPointer(fields.PhaseToUse),
		dischargeLimit:         copyPointer(fields.DischargeLimit),
		dischargeLimitL2:       copyPointer(fields.DischargeLimitL2),
		dischargeLimitL3:       copyPointer(fields.DischargeLimitL3),
		setpoint:               copyPointer(fields.Setpoint),
		setpointL2:             copyPointer(fields.SetpointL2),
		setpointL3:             copyPointer(fields.SetpointL3),
		setpointReactive:       copyPointer(fields.SetpointReactive),
		setpointReactiveL2:     copyPointer(fields.SetpointReactiveL2),
		setpointReactiveL3:     copyPointer(fields.SetpointReactiveL3),
		preconditioningRequest: copyPointer(fields.PreconditioningRequest),
		evseSleep:              copyPointer(fields.EvseSleep),
		v2xBaseline:            copyPointer(fields.V2xBaseline),
		operationMode:          copyPointer(fields.OperationMode),
		v2xFreqWattCurve:       cloneList(fields.V2xFreqWattCurve),
		v2xSignalWattCurve:     cloneList(fields.V2xSignalWattCurve),
		customData:             copyPointer(fields.CustomData),
	}

	err := chargingSchedulePeriod.validate()
	if err != nil {
		return ChargingSchedulePeriodType{}, err
	}

	return chargingSchedulePeriod, nil
}

// StartPeriod returns startPeriod (section 2.18).
func (c ChargingSchedulePeriodType) StartPeriod() Integer {
	return c.startPeriod
}

// Limit returns a copy of limit (section 2.18), or nil if the field is absent.
func (c ChargingSchedulePeriodType) Limit() *Decimal {
	return copyPointer(c.limit)
}

// LimitL2 returns a copy of limit_L2 (section 2.18), or nil if the field is
// absent.
func (c ChargingSchedulePeriodType) LimitL2() *Decimal {
	return copyPointer(c.limitL2)
}

// LimitL3 returns a copy of limit_L3 (section 2.18), or nil if the field is
// absent.
func (c ChargingSchedulePeriodType) LimitL3() *Decimal {
	return copyPointer(c.limitL3)
}

// NumberPhases returns a copy of numberPhases (section 2.18), or nil if the
// field is absent.
func (c ChargingSchedulePeriodType) NumberPhases() *Integer {
	return copyPointer(c.numberPhases)
}

// PhaseToUse returns a copy of phaseToUse (section 2.18), or nil if the field
// is absent.
func (c ChargingSchedulePeriodType) PhaseToUse() *Integer {
	return copyPointer(c.phaseToUse)
}

// DischargeLimit returns a copy of dischargeLimit (section 2.18), or nil if
// the field is absent.
func (c ChargingSchedulePeriodType) DischargeLimit() *Decimal {
	return copyPointer(c.dischargeLimit)
}

// DischargeLimitL2 returns a copy of dischargeLimit_L2 (section 2.18), or nil
// if the field is absent.
func (c ChargingSchedulePeriodType) DischargeLimitL2() *Decimal {
	return copyPointer(c.dischargeLimitL2)
}

// DischargeLimitL3 returns a copy of dischargeLimit_L3 (section 2.18), or nil
// if the field is absent.
func (c ChargingSchedulePeriodType) DischargeLimitL3() *Decimal {
	return copyPointer(c.dischargeLimitL3)
}

// Setpoint returns a copy of setpoint (section 2.18), or nil if the field is
// absent.
func (c ChargingSchedulePeriodType) Setpoint() *Decimal {
	return copyPointer(c.setpoint)
}

// SetpointL2 returns a copy of setpoint_L2 (section 2.18), or nil if the field
// is absent.
func (c ChargingSchedulePeriodType) SetpointL2() *Decimal {
	return copyPointer(c.setpointL2)
}

// SetpointL3 returns a copy of setpoint_L3 (section 2.18), or nil if the field
// is absent.
func (c ChargingSchedulePeriodType) SetpointL3() *Decimal {
	return copyPointer(c.setpointL3)
}

// SetpointReactive returns a copy of setpointReactive (section 2.18), or nil
// if the field is absent.
func (c ChargingSchedulePeriodType) SetpointReactive() *Decimal {
	return copyPointer(c.setpointReactive)
}

// SetpointReactiveL2 returns a copy of setpointReactive_L2 (section 2.18), or
// nil if the field is absent.
func (c ChargingSchedulePeriodType) SetpointReactiveL2() *Decimal {
	return copyPointer(c.setpointReactiveL2)
}

// SetpointReactiveL3 returns a copy of setpointReactive_L3 (section 2.18), or
// nil if the field is absent.
func (c ChargingSchedulePeriodType) SetpointReactiveL3() *Decimal {
	return copyPointer(c.setpointReactiveL3)
}

// PreconditioningRequest returns a copy of preconditioningRequest (section
// 2.18), or nil if the field is absent.
func (c ChargingSchedulePeriodType) PreconditioningRequest() *bool {
	return copyPointer(c.preconditioningRequest)
}

// EvseSleep returns a copy of evseSleep (section 2.18), or nil if the field is
// absent.
func (c ChargingSchedulePeriodType) EvseSleep() *bool {
	return copyPointer(c.evseSleep)
}

// V2xBaseline returns a copy of v2xBaseline (section 2.18), or nil if the
// field is absent.
func (c ChargingSchedulePeriodType) V2xBaseline() *Decimal {
	return copyPointer(c.v2xBaseline)
}

// OperationMode returns a copy of operationMode (section 2.18), or nil if the
// field is absent.
func (c ChargingSchedulePeriodType) OperationMode() *OperationModeEnumType {
	return copyPointer(c.operationMode)
}

// V2xFreqWattCurve returns a copy of v2xFreqWattCurve (section 2.18), or nil
// if the field is absent. A change to the returned slice does not change the
// [ChargingSchedulePeriodType].
func (c ChargingSchedulePeriodType) V2xFreqWattCurve() []V2XFreqWattPointType {
	return slices.Clone(c.v2xFreqWattCurve)
}

// V2xSignalWattCurve returns a copy of v2xSignalWattCurve (section 2.18), or
// nil if the field is absent. A change to the returned slice does not change
// the [ChargingSchedulePeriodType].
func (c ChargingSchedulePeriodType) V2xSignalWattCurve() []V2XSignalWattPointType {
	return slices.Clone(c.v2xSignalWattCurve)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingSchedulePeriodType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingSchedulePeriodType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name, and a list only by its length. For example:
//
//	ChargingSchedulePeriodType{startPeriod: 0, limit: 16, numberPhases: 1,
//		phaseToUse: 2}
//
// The format may change between releases; do not parse it.
func (c ChargingSchedulePeriodType) String() string {
	text := newClassText("ChargingSchedulePeriodType")
	text.add("startPeriod", c.startPeriod.String())
	addOptional(text, "limit", c.limit)
	addOptional(text, "limit_L2", c.limitL2)
	addOptional(text, "limit_L3", c.limitL3)
	addOptional(text, "numberPhases", c.numberPhases)
	addOptional(text, phaseToUseField, c.phaseToUse)
	addOptional(text, "dischargeLimit", c.dischargeLimit)
	addOptional(text, "dischargeLimit_L2", c.dischargeLimitL2)
	addOptional(text, "dischargeLimit_L3", c.dischargeLimitL3)
	addOptional(text, "setpoint", c.setpoint)
	addOptional(text, "setpoint_L2", c.setpointL2)
	addOptional(text, "setpoint_L3", c.setpointL3)
	addOptional(text, "setpointReactive", c.setpointReactive)
	addOptional(text, "setpointReactive_L2", c.setpointReactiveL2)
	addOptional(text, "setpointReactive_L3", c.setpointReactiveL3)
	addOptionalBool(text, "preconditioningRequest", c.preconditioningRequest)
	addOptionalBool(text, "evseSleep", c.evseSleep)
	addOptional(text, "v2xBaseline", c.v2xBaseline)
	addOptional(text, "operationMode", c.operationMode)
	text.list(v2xFreqWattCurveField, len(c.v2xFreqWattCurve))
	text.list(v2xSignalWattCurveField, len(c.v2xSignalWattCurve))
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ChargingSchedulePeriodType] meets the rules of
// section 2.18 and of the sections of its fields. It returns nil for every
// value from [NewChargingSchedulePeriodType]. validate never panics.
//
//nolint:funlen,revive // One line for each field of the class.
func (c ChargingSchedulePeriodType) validate() error {
	return errors.Join(
		integerRange(
			"numberPhases",
			numberPhasesType,
			numberPhasesRange,
			chargingSchedulePeriodSection,
			c.numberPhases,
			minNonNegative,
			numberPhasesMax,
		),
		integerRange(
			phaseToUseField,
			phaseToUseType,
			phaseToUseRule,
			chargingSchedulePeriodSection,
			c.phaseToUse,
			minPhaseToUse,
			phaseToUseMax,
		),
		checkPhaseToUse(c.phaseToUse, c.numberPhases),
		decimalRange(
			"dischargeLimit",
			nonPositiveDecimalType,
			nonPositiveRule,
			chargingSchedulePeriodSection,
			c.dischargeLimit,
			"",
			decimalZero,
		),
		decimalRange(
			"dischargeLimit_L2",
			nonPositiveDecimalType,
			nonPositiveRule,
			chargingSchedulePeriodSection,
			c.dischargeLimitL2,
			"",
			decimalZero,
		),
		decimalRange(
			"dischargeLimit_L3",
			nonPositiveDecimalType,
			nonPositiveRule,
			chargingSchedulePeriodSection,
			c.dischargeLimitL3,
			"",
			decimalZero,
		),
		optionalEnum(
			"operationMode",
			"OperationModeEnumType",
			c.operationMode,
			"Enumerations 3.75",
		),
		maxItems(
			v2xFreqWattCurveField,
			v2xFreqWattPointTypeName,
			v2xFreqWattCurveRule,
			chargingSchedulePeriodSection,
			len(c.v2xFreqWattCurve),
			v2xFreqWattCurveMax,
		),
		curvePoints(
			v2xFreqWattCurveField,
			v2xFreqWattPointTypeName,
			v2xFreqWattCurveRule,
			len(c.v2xFreqWattCurve),
		),
		checkFreqWattCurve(c.operationMode, len(c.v2xFreqWattCurve)),
		maxItems(
			v2xSignalWattCurveField,
			"V2XSignalWattPointType",
			v2xSignalWattCurveRule,
			chargingSchedulePeriodSection,
			len(c.v2xSignalWattCurve),
			v2xSignalWattCurveMax,
		),
		curvePoints(
			v2xSignalWattCurveField,
			"V2XSignalWattPointType",
			v2xSignalWattCurveRule,
			len(c.v2xSignalWattCurve),
		),
	)
}

// checkPhaseToUse reports whether phaseToUse, when set, comes with
// numberPhases set to 1 (section 2.18). The other condition of the spec,
// ACPhaseSwitchingSupported, is a device model variable that a type cannot
// see.
func checkPhaseToUse(phaseToUse, numberPhases *Integer) error {
	if phaseToUse == nil ||
		(numberPhases != nil && numberPhases.Value() == singlePhase) {
		return nil
	}

	return invalidValue(
		phaseToUseField,
		phaseToUseType,
		phaseToUse.String(),
		phaseToUseRule,
		chargingSchedulePeriodSection,
	)
}

// checkFreqWattCurve reports whether v2xFreqWattCurve is present when
// operationMode is LocalFrequency (section 2.18).
func checkFreqWattCurve(mode *OperationModeEnumType, count int) error {
	if count != noLength || mode == nil ||
		*mode != OperationModeEnumTypeLocalFrequency {
		return nil
	}

	return emptyValue(
		v2xFreqWattCurveField,
		v2xFreqWattPointTypeName,
		v2xFreqWattCurveRule,
		chargingSchedulePeriodSection,
	)
}

// localFrequencyUnit reports whether a schedule with a period of
// operationMode LocalFrequency has chargingRateUnit W (section 2.18). It
// checks only the valid unit A: requiredEnum reports any other value.
func localFrequencyUnit(
	unit ChargingRateUnitEnumType,
	periods []ChargingSchedulePeriodType,
) error {
	if unit != ChargingRateUnitEnumTypeA {
		return nil
	}

	for _, period := range periods {
		mode := period.operationMode
		if mode != nil && *mode == OperationModeEnumTypeLocalFrequency {
			return invalidValue(
				"chargingRateUnit",
				"ChargingRateUnitEnumType",
				unit.String(),
				localFrequencyUnitRule,
				chargingSchedulePeriodSection,
			)
		}
	}

	return nil
}

// curvePoints reports whether a curve field that is used holds at least
// two coordinates (section 2.18). An empty curve is not used.
func curvePoints(field, ocppType, rule string, count int) error {
	if count == noLength || count >= minCurvePoints {
		return nil
	}

	return invalidValue(
		field,
		ocppType,
		itemCount(count),
		rule,
		chargingSchedulePeriodSection,
	)
}
