package ocpp21types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingScheduleUpdateType)(nil)

// chargingScheduleUpdateSection is the section of Part 2 that defines
// ChargingScheduleUpdateType.
const chargingScheduleUpdateSection = "Datatypes 2.20"

// ChargingScheduleUpdateTypeFields holds the validated fields of a
// [ChargingScheduleUpdateType] (section 2.20). Build each field with its own
// constructor; [NewChargingScheduleUpdateType] checks them.
type ChargingScheduleUpdateTypeFields struct {
	// Limit is limit, decimal, 0..1. Spec: "Optional. Optional only when not
	// required by the operationMode, as in CentralSetpoint, ExternalSetpoint,
	// ExternalLimits, LocalFrequency, LocalLoadBalancing. Charging rate limit
	// during the schedule period, in the applicable chargingRateUnit. This
	// SHOULD be a non- negative value; a negative value is only supported for
	// backwards compatibility with older systems that use a negative value to
	// specify a discharging limit. For AC this field represents the sum of all
	// phases, unless values are provided for L2 and L3, in which case this
	// field represents phase L1." Set it to nil to leave the field absent.
	Limit *Decimal
	// LimitL2 is limit_L2, decimal, 0..1. Spec: "Optional. (2.1) Charging rate
	// limit on phase L2 in the applicable chargingRateUnit." Set it to nil to
	// leave the field absent.
	LimitL2 *Decimal
	// LimitL3 is limit_L3, decimal, 0..1. Spec: "Optional. (2.1) Charging rate
	// limit on phase L3 in the applicable chargingRateUnit." Set it to nil to
	// leave the field absent.
	LimitL3 *Decimal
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
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingScheduleUpdateType is the OCPP 2.1 class ChargingScheduleUpdateType:
// "Updates to a ChargingSchedulePeriodType for dynamic charging profiles."
//
// Fields: limit (decimal, 0..1), limit_L2 (decimal, 0..1), limit_L3 (decimal,
// 0..1), dischargeLimit (decimal, val <= 0, 0..1), dischargeLimit_L2 (decimal,
// val <= 0, 0..1), dischargeLimit_L3 (decimal, val <= 0, 0..1), setpoint
// (decimal, 0..1), setpoint_L2 (decimal, 0..1), setpoint_L3 (decimal, 0..1),
// setpointReactive (decimal, 0..1), setpointReactive_L2 (decimal, 0..1),
// setpointReactive_L3 (decimal, 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value ChargingScheduleUpdateType{} is valid.
//
// Do not compare two ChargingScheduleUpdateType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.20
// ChargingScheduleUpdateType.
type ChargingScheduleUpdateType struct {
	limit              *Decimal
	limitL2            *Decimal
	limitL3            *Decimal
	dischargeLimit     *Decimal
	dischargeLimitL2   *Decimal
	dischargeLimitL3   *Decimal
	setpoint           *Decimal
	setpointL2         *Decimal
	setpointL3         *Decimal
	setpointReactive   *Decimal
	setpointReactiveL2 *Decimal
	setpointReactiveL3 *Decimal
	customData         *CustomDataType
}

// NewChargingScheduleUpdateType creates a new [ChargingScheduleUpdateType]
// from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - DischargeLimit, when set, is in the range "val <= 0" (section 2.20). A
//     value out of the range wraps [ErrInvalidValue].
//   - DischargeLimitL2, when set, is in the range "val <= 0" (section 2.20). A
//     value out of the range wraps [ErrInvalidValue].
//   - DischargeLimitL3, when set, is in the range "val <= 0" (section 2.20). A
//     value out of the range wraps [ErrInvalidValue].
func NewChargingScheduleUpdateType(
	fields ChargingScheduleUpdateTypeFields,
) (ChargingScheduleUpdateType, error) {
	chargingScheduleUpdate := ChargingScheduleUpdateType{
		limit:              copyPointer(fields.Limit),
		limitL2:            copyPointer(fields.LimitL2),
		limitL3:            copyPointer(fields.LimitL3),
		dischargeLimit:     copyPointer(fields.DischargeLimit),
		dischargeLimitL2:   copyPointer(fields.DischargeLimitL2),
		dischargeLimitL3:   copyPointer(fields.DischargeLimitL3),
		setpoint:           copyPointer(fields.Setpoint),
		setpointL2:         copyPointer(fields.SetpointL2),
		setpointL3:         copyPointer(fields.SetpointL3),
		setpointReactive:   copyPointer(fields.SetpointReactive),
		setpointReactiveL2: copyPointer(fields.SetpointReactiveL2),
		setpointReactiveL3: copyPointer(fields.SetpointReactiveL3),
		customData:         copyPointer(fields.CustomData),
	}

	err := chargingScheduleUpdate.validate()
	if err != nil {
		return ChargingScheduleUpdateType{}, err
	}

	return chargingScheduleUpdate, nil
}

// Limit returns a copy of limit (section 2.20), or nil if the field is absent.
func (c ChargingScheduleUpdateType) Limit() *Decimal {
	return copyPointer(c.limit)
}

// LimitL2 returns a copy of limit_L2 (section 2.20), or nil if the field is
// absent.
func (c ChargingScheduleUpdateType) LimitL2() *Decimal {
	return copyPointer(c.limitL2)
}

// LimitL3 returns a copy of limit_L3 (section 2.20), or nil if the field is
// absent.
func (c ChargingScheduleUpdateType) LimitL3() *Decimal {
	return copyPointer(c.limitL3)
}

// DischargeLimit returns a copy of dischargeLimit (section 2.20), or nil if
// the field is absent.
func (c ChargingScheduleUpdateType) DischargeLimit() *Decimal {
	return copyPointer(c.dischargeLimit)
}

// DischargeLimitL2 returns a copy of dischargeLimit_L2 (section 2.20), or nil
// if the field is absent.
func (c ChargingScheduleUpdateType) DischargeLimitL2() *Decimal {
	return copyPointer(c.dischargeLimitL2)
}

// DischargeLimitL3 returns a copy of dischargeLimit_L3 (section 2.20), or nil
// if the field is absent.
func (c ChargingScheduleUpdateType) DischargeLimitL3() *Decimal {
	return copyPointer(c.dischargeLimitL3)
}

// Setpoint returns a copy of setpoint (section 2.20), or nil if the field is
// absent.
func (c ChargingScheduleUpdateType) Setpoint() *Decimal {
	return copyPointer(c.setpoint)
}

// SetpointL2 returns a copy of setpoint_L2 (section 2.20), or nil if the field
// is absent.
func (c ChargingScheduleUpdateType) SetpointL2() *Decimal {
	return copyPointer(c.setpointL2)
}

// SetpointL3 returns a copy of setpoint_L3 (section 2.20), or nil if the field
// is absent.
func (c ChargingScheduleUpdateType) SetpointL3() *Decimal {
	return copyPointer(c.setpointL3)
}

// SetpointReactive returns a copy of setpointReactive (section 2.20), or nil
// if the field is absent.
func (c ChargingScheduleUpdateType) SetpointReactive() *Decimal {
	return copyPointer(c.setpointReactive)
}

// SetpointReactiveL2 returns a copy of setpointReactive_L2 (section 2.20), or
// nil if the field is absent.
func (c ChargingScheduleUpdateType) SetpointReactiveL2() *Decimal {
	return copyPointer(c.setpointReactiveL2)
}

// SetpointReactiveL3 returns a copy of setpointReactive_L3 (section 2.20), or
// nil if the field is absent.
func (c ChargingScheduleUpdateType) SetpointReactiveL3() *Decimal {
	return copyPointer(c.setpointReactiveL3)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingScheduleUpdateType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingScheduleUpdateType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name. For example:
//
//	ChargingScheduleUpdateType{limit: 16, setpoint: 11}
//
// The format may change between releases; do not parse it.
func (c ChargingScheduleUpdateType) String() string {
	text := newClassText("ChargingScheduleUpdateType")
	addOptional(text, "limit", c.limit)
	addOptional(text, "limit_L2", c.limitL2)
	addOptional(text, "limit_L3", c.limitL3)
	addOptional(text, "dischargeLimit", c.dischargeLimit)
	addOptional(text, "dischargeLimit_L2", c.dischargeLimitL2)
	addOptional(text, "dischargeLimit_L3", c.dischargeLimitL3)
	addOptional(text, "setpoint", c.setpoint)
	addOptional(text, "setpoint_L2", c.setpointL2)
	addOptional(text, "setpoint_L3", c.setpointL3)
	addOptional(text, "setpointReactive", c.setpointReactive)
	addOptional(text, "setpointReactive_L2", c.setpointReactiveL2)
	addOptional(text, "setpointReactive_L3", c.setpointReactiveL3)
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ChargingScheduleUpdateType] meets the rules of
// section 2.20 and of the sections of its fields. It returns nil for every
// value from [NewChargingScheduleUpdateType]. validate never panics.
func (c ChargingScheduleUpdateType) validate() error {
	return errors.Join(
		decimalRange(
			"dischargeLimit",
			nonPositiveDecimalType,
			nonPositiveRule,
			chargingScheduleUpdateSection,
			c.dischargeLimit,
			"",
			decimalZero,
		),
		decimalRange(
			"dischargeLimit_L2",
			nonPositiveDecimalType,
			nonPositiveRule,
			chargingScheduleUpdateSection,
			c.dischargeLimitL2,
			"",
			decimalZero,
		),
		decimalRange(
			"dischargeLimit_L3",
			nonPositiveDecimalType,
			nonPositiveRule,
			chargingScheduleUpdateSection,
			c.dischargeLimitL3,
			"",
			decimalZero,
		),
	)
}
