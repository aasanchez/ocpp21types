package ocpp21types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*V2XChargingParametersType)(nil)

const (
	// v2xChargingParametersSection is the section of Part 2 that defines
	// V2XChargingParametersType.
	v2xChargingParametersSection = "Datatypes 2.113"
	// v2xChargingParametersNonNegativeRule is the text of section 2.113 that
	// sets the decimal fields to zero or more.
	v2xChargingParametersNonNegativeRule = "All values are greater or equal" +
		" to zero, with the exception of EVMinEnergyRequest, " +
		"EVMaxEnergyRequest, EVTargetEnergyRequest, EVMinV2XEnergyRequest" +
		" and EVMaxV2XEnergyRequest."
)

// V2XChargingParametersTypeFields holds the validated fields of a
// [V2XChargingParametersType] (section 2.113). Build each field with its own
// constructor; [NewV2XChargingParametersType] checks them.
type V2XChargingParametersTypeFields struct {
	// MinChargePower is minChargePower, decimal, 0..1. Spec: "Optional. Minimum
	// charge power in W, defined by max(EV, EVSE). This field represents the
	// sum of all phases, unless values are provided for L2 and L3, in which
	// case this field represents phase L1. Relates to: ISO 15118-20:
	// BPT_AC/DC_CPDReqEnergyTransferModeType: EVMinimumChargePower" Set it to
	// nil to leave the field absent.
	MinChargePower *Decimal
	// MinChargePowerL2 is minChargePower_L2, decimal, 0..1. Spec: "Optional.
	// Minimum charge power on phase L2 in W, defined by max(EV, EVSE). Relates
	// to: ISO 15118-20: BPT_AC/DC_CPDReqEnergyTransferModeType:
	// EVMinimumChargePower_L2" Set it to nil to leave the field absent.
	MinChargePowerL2 *Decimal
	// MinChargePowerL3 is minChargePower_L3, decimal, 0..1. Spec: "Optional.
	// Minimum charge power on phase L3 in W, defined by max(EV, EVSE). Relates
	// to: ISO 15118-20: BPT_AC/DC_CPDReqEnergyTransferModeType:
	// EVMinimumChargePower_L3" Set it to nil to leave the field absent.
	MinChargePowerL3 *Decimal
	// MaxChargePower is maxChargePower, decimal, 0..1. Spec: "Optional. Maximum
	// charge (absorbed) power in W, defined by min(EV, EVSE) at unity power
	// factor. This field represents the sum of all phases, unless values are
	// provided for L2 and L3, in which case this field represents phase L1. It
	// corresponds to the ChaWMax attribute in the IEC 61850. It is usually
	// equivalent to the rated apparent power of the EV when discharging
	// (ChaVAMax) in IEC 61850. Relates to: ISO 15118-20:
	// BPT_AC/DC_CPDReqEnergyTransferModeType: EVMaximumChargePower" Set it to
	// nil to leave the field absent.
	MaxChargePower *Decimal
	// MaxChargePowerL2 is maxChargePower_L2, decimal, 0..1. Spec: "Optional.
	// Maximum charge power on phase L2 in W, defined by min(EV, EVSE) Relates
	// to: ISO 15118-20: BPT_AC/DC_CPDReqEnergyTransferModeType:
	// EVMaximumChargePower_L2" Set it to nil to leave the field absent.
	MaxChargePowerL2 *Decimal
	// MaxChargePowerL3 is maxChargePower_L3, decimal, 0..1. Spec: "Optional.
	// Maximum charge power on phase L3 in W, defined by min(EV, EVSE) Relates
	// to: ISO 15118-20: BPT_AC/DC_CPDReqEnergyTransferModeType:
	// EVMaximumChargePower_L3" Set it to nil to leave the field absent.
	MaxChargePowerL3 *Decimal
	// MinDischargePower is minDischargePower, decimal, 0..1. Spec: "Optional.
	// Minimum discharge (injected) power in W, defined by max(EV, EVSE) at
	// unity power factor. Value >= 0. This field represents the sum of all
	// phases, unless values are provided for L2 and L3, in which case this
	// field represents phase L1. It corresponds to the WMax attribute in the
	// IEC 61850. It is usually equivalent to the rated apparent power of the EV
	// when discharging (VAMax attribute in the IEC 61850). Relates to: ISO
	// 15118-20: BPT_AC/DC_CPDReqEnergyTransferModeType:
	// EVMinimumDischargePower" Set it to nil to leave the field absent.
	MinDischargePower *Decimal
	// MinDischargePowerL2 is minDischargePower_L2, decimal, 0..1. Spec:
	// "Optional. Minimum discharge power on phase L2 in W, defined by max(EV,
	// EVSE). Value >= 0. Relates to: ISO 15118-20:
	// BPT_AC/DC_CPDReqEnergyTransferModeType: EVMinimumDischargePower_L2" Set
	// it to nil to leave the field absent.
	MinDischargePowerL2 *Decimal
	// MinDischargePowerL3 is minDischargePower_L3, decimal, 0..1. Spec:
	// "Optional. Minimum discharge power on phase L3 in W, defined by max(EV,
	// EVSE). Value >= 0. Relates to: ISO 15118-20:
	// BPT_AC/DC_CPDReqEnergyTransferModeType: EVMinimumDischargePower_L3" Set
	// it to nil to leave the field absent.
	MinDischargePowerL3 *Decimal
	// MaxDischargePower is maxDischargePower, decimal, 0..1. Spec: "Optional.
	// Maximum discharge (injected) power in W, defined by min(EV, EVSE) at
	// unity power factor. Value >= 0. This field represents the sum of all
	// phases, unless values are provided for L2 and L3, in which case this
	// field represents phase L1. Relates to: ISO 15118-20:
	// BPT_AC/DC_CPDReqEnergyTransferModeType: EVMaximumDischargePower" Set it
	// to nil to leave the field absent.
	MaxDischargePower *Decimal
	// MaxDischargePowerL2 is maxDischargePower_L2, decimal, 0..1. Spec:
	// "Optional. Maximum discharge power on phase L2 in W, defined by min(EV,
	// EVSE). Value >= 0. Relates to: ISO 15118-20:
	// BPT_AC/DC_CPDReqEnergyTransferModeType: EVMaximumDischargePowe_L2" Set it
	// to nil to leave the field absent.
	MaxDischargePowerL2 *Decimal
	// MaxDischargePowerL3 is maxDischargePower_L3, decimal, 0..1. Spec:
	// "Optional. Maximum discharge power on phase L3 in W, defined by min(EV,
	// EVSE). Value >= 0. Relates to: ISO 15118-20:
	// BPT_AC/DC_CPDReqEnergyTransferModeType: EVMaximumDischargePower_L3" Set
	// it to nil to leave the field absent.
	MaxDischargePowerL3 *Decimal
	// MinChargeCurrent is minChargeCurrent, decimal, 0..1. Spec: "Optional.
	// Minimum charge current in A, defined by max(EV, EVSE) Relates to: ISO
	// 15118-20: BPT_DC_CPDReqEnergyTransferModeType: EVMinimumChargeCurrent"
	// Set it to nil to leave the field absent.
	MinChargeCurrent *Decimal
	// MaxChargeCurrent is maxChargeCurrent, decimal, 0..1. Spec: "Optional.
	// Maximum charge current in A, defined by min(EV, EVSE) Relates to: ISO
	// 15118-20: BPT_DC_CPDReqEnergyTransferModeType: EVMaximumChargeCurrent"
	// Set it to nil to leave the field absent.
	MaxChargeCurrent *Decimal
	// MinDischargeCurrent is minDischargeCurrent, decimal, 0..1. Spec:
	// "Optional. Minimum discharge current in A, defined by max(EV, EVSE).
	// Value >= 0. Relates to: ISO 15118-20:
	// BPT_DC_CPDReqEnergyTransferModeType: EVMinimumDischargeCurrent" Set it to
	// nil to leave the field absent.
	MinDischargeCurrent *Decimal
	// MaxDischargeCurrent is maxDischargeCurrent, decimal, 0..1. Spec:
	// "Optional. Maximum discharge current in A, defined by min(EV, EVSE).
	// Value >= 0. Relates to: ISO 15118-20:
	// BPT_DC_CPDReqEnergyTransferModeType: EVMaximumDischargeCurrent" Set it to
	// nil to leave the field absent.
	MaxDischargeCurrent *Decimal
	// MinVoltage is minVoltage, decimal, 0..1. Spec: "Optional. Minimum voltage
	// in V, defined by max(EV, EVSE) Relates to: ISO 15118-20:
	// BPT_DC_CPDReqEnergyTransferModeType: EVMinimumVoltage" Set it to nil to
	// leave the field absent.
	MinVoltage *Decimal
	// MaxVoltage is maxVoltage, decimal, 0..1. Spec: "Optional. Maximum voltage
	// in V, defined by min(EV, EVSE) Relates to: ISO 15118-20:
	// BPT_DC_CPDReqEnergyTransferModeType: EVMaximumVoltage" Set it to nil to
	// leave the field absent.
	MaxVoltage *Decimal
	// EvTargetEnergyRequest is evTargetEnergyRequest, decimal, 0..1. Spec:
	// "Optional. Energy to requested state of charge in Wh Relates to: ISO
	// 15118-20: Dynamic/Scheduled_SEReqControlModeType: EVTargetEnergyRequest"
	// Set it to nil to leave the field absent.
	EvTargetEnergyRequest *Decimal
	// EvMinEnergyRequest is evMinEnergyRequest, decimal, 0..1. Spec: "Optional.
	// Energy to minimum allowed state of charge in Wh Relates to: ISO 15118-20:
	// Dynamic/Scheduled_SEReqControlModeType: EVMinimumEnergyRequest" Set it to
	// nil to leave the field absent.
	EvMinEnergyRequest *Decimal
	// EvMaxEnergyRequest is evMaxEnergyRequest, decimal, 0..1. Spec: "Optional.
	// Energy to maximum state of charge in Wh Relates to: ISO 15118-20:
	// Dynamic/Scheduled_SEReqControlModeType: EVMaximumEnergyRequest" Set it to
	// nil to leave the field absent.
	EvMaxEnergyRequest *Decimal
	// EvMinV2XEnergyRequest is evMinV2XEnergyRequest, decimal, 0..1. Spec:
	// "Optional. Energy (in Wh) to minimum state of charge for cycling (V2X)
	// activity. Positive value means that current state of charge is below V2X
	// range. Relates to: ISO 15118-20: Dynamic_SEReqControlModeType:
	// EVMinimumV2XEnergyRequest" Set it to nil to leave the field absent.
	EvMinV2XEnergyRequest *Decimal
	// EvMaxV2XEnergyRequest is evMaxV2XEnergyRequest, decimal, 0..1. Spec:
	// "Optional. Energy (in Wh) to maximum state of charge for cycling (V2X)
	// activity. Negative value indicates that current state of charge is above
	// V2X range. Relates to: ISO 15118-20: Dynamic_SEReqControlModeType:
	// EVMaximumV2XEnergyRequest" Set it to nil to leave the field absent.
	EvMaxV2XEnergyRequest *Decimal
	// TargetSoC is targetSoC, integer, 0 <= val <= 100, 0..1. Spec: "Optional.
	// Target state of charge at departure as percentage. Relates to: ISO
	// 15118-20: BPT_DC_CPDReqEnergyTransferModeType: TargetSOC" Set it to nil
	// to leave the field absent.
	TargetSoC *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// V2XChargingParametersType is the OCPP 2.1 class V2XChargingParametersType:
// "Charging parameters for ISO 15118-20, also supporting V2X
// charging/discharging.+ All values are greater or equal to zero, with the
// exception of EVMinEnergyRequest, EVMaxEnergyRequest, EVTargetEnergyRequest,
// EVMinV2XEnergyRequest and EVMaxV2XEnergyRequest."
//
// Fields: minChargePower (decimal, 0..1), minChargePower_L2 (decimal, 0..1),
// minChargePower_L3 (decimal, 0..1), maxChargePower (decimal, 0..1),
// maxChargePower_L2 (decimal, 0..1), maxChargePower_L3 (decimal, 0..1),
// minDischargePower (decimal, 0..1), minDischargePower_L2 (decimal, 0..1),
// minDischargePower_L3 (decimal, 0..1), maxDischargePower (decimal, 0..1),
// maxDischargePower_L2 (decimal, 0..1), maxDischargePower_L3 (decimal, 0..1),
// minChargeCurrent (decimal, 0..1), maxChargeCurrent (decimal, 0..1),
// minDischargeCurrent (decimal, 0..1), maxDischargeCurrent (decimal, 0..1),
// minVoltage (decimal, 0..1), maxVoltage (decimal, 0..1),
// evTargetEnergyRequest (decimal, 0..1), evMinEnergyRequest (decimal, 0..1),
// evMaxEnergyRequest (decimal, 0..1), evMinV2XEnergyRequest (decimal, 0..1),
// evMaxV2XEnergyRequest (decimal, 0..1), targetSoC (integer, 0 <= val <= 100,
// 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value V2XChargingParametersType{} is valid.
//
// Do not compare two V2XChargingParametersType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.113
// V2XChargingParametersType.
type V2XChargingParametersType struct {
	minChargePower        *Decimal
	minChargePowerL2      *Decimal
	minChargePowerL3      *Decimal
	maxChargePower        *Decimal
	maxChargePowerL2      *Decimal
	maxChargePowerL3      *Decimal
	minDischargePower     *Decimal
	minDischargePowerL2   *Decimal
	minDischargePowerL3   *Decimal
	maxDischargePower     *Decimal
	maxDischargePowerL2   *Decimal
	maxDischargePowerL3   *Decimal
	minChargeCurrent      *Decimal
	maxChargeCurrent      *Decimal
	minDischargeCurrent   *Decimal
	maxDischargeCurrent   *Decimal
	minVoltage            *Decimal
	maxVoltage            *Decimal
	evTargetEnergyRequest *Decimal
	evMinEnergyRequest    *Decimal
	evMaxEnergyRequest    *Decimal
	evMinV2XEnergyRequest *Decimal
	evMaxV2XEnergyRequest *Decimal
	targetSoC             *Integer
	customData            *CustomDataType
}

// NewV2XChargingParametersType creates a new [V2XChargingParametersType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - TargetSoC, when set, is in the range "0 <= val <= 100" (section 2.113).
//     A value out of the range wraps [ErrInvalidValue].
//   - Each decimal field other than EvMinEnergyRequest, EvMaxEnergyRequest,
//     EvTargetEnergyRequest, EvMinV2XEnergyRequest and EvMaxV2XEnergyRequest,
//     when set, is greater than or equal to zero (section 2.113). A negative
//     value wraps [ErrInvalidValue].
func NewV2XChargingParametersType(
	fields V2XChargingParametersTypeFields,
) (V2XChargingParametersType, error) {
	v2xChargingParameters := V2XChargingParametersType{
		minChargePower:        copyPointer(fields.MinChargePower),
		minChargePowerL2:      copyPointer(fields.MinChargePowerL2),
		minChargePowerL3:      copyPointer(fields.MinChargePowerL3),
		maxChargePower:        copyPointer(fields.MaxChargePower),
		maxChargePowerL2:      copyPointer(fields.MaxChargePowerL2),
		maxChargePowerL3:      copyPointer(fields.MaxChargePowerL3),
		minDischargePower:     copyPointer(fields.MinDischargePower),
		minDischargePowerL2:   copyPointer(fields.MinDischargePowerL2),
		minDischargePowerL3:   copyPointer(fields.MinDischargePowerL3),
		maxDischargePower:     copyPointer(fields.MaxDischargePower),
		maxDischargePowerL2:   copyPointer(fields.MaxDischargePowerL2),
		maxDischargePowerL3:   copyPointer(fields.MaxDischargePowerL3),
		minChargeCurrent:      copyPointer(fields.MinChargeCurrent),
		maxChargeCurrent:      copyPointer(fields.MaxChargeCurrent),
		minDischargeCurrent:   copyPointer(fields.MinDischargeCurrent),
		maxDischargeCurrent:   copyPointer(fields.MaxDischargeCurrent),
		minVoltage:            copyPointer(fields.MinVoltage),
		maxVoltage:            copyPointer(fields.MaxVoltage),
		evTargetEnergyRequest: copyPointer(fields.EvTargetEnergyRequest),
		evMinEnergyRequest:    copyPointer(fields.EvMinEnergyRequest),
		evMaxEnergyRequest:    copyPointer(fields.EvMaxEnergyRequest),
		evMinV2XEnergyRequest: copyPointer(fields.EvMinV2XEnergyRequest),
		evMaxV2XEnergyRequest: copyPointer(fields.EvMaxV2XEnergyRequest),
		targetSoC:             copyPointer(fields.TargetSoC),
		customData:            copyPointer(fields.CustomData),
	}

	err := v2xChargingParameters.validate()
	if err != nil {
		return V2XChargingParametersType{}, err
	}

	return v2xChargingParameters, nil
}

// MinChargePower returns a copy of minChargePower (section 2.113), or nil if
// the field is absent.
func (v V2XChargingParametersType) MinChargePower() *Decimal {
	return copyPointer(v.minChargePower)
}

// MinChargePowerL2 returns a copy of minChargePower_L2 (section 2.113), or nil
// if the field is absent.
func (v V2XChargingParametersType) MinChargePowerL2() *Decimal {
	return copyPointer(v.minChargePowerL2)
}

// MinChargePowerL3 returns a copy of minChargePower_L3 (section 2.113), or nil
// if the field is absent.
func (v V2XChargingParametersType) MinChargePowerL3() *Decimal {
	return copyPointer(v.minChargePowerL3)
}

// MaxChargePower returns a copy of maxChargePower (section 2.113), or nil if
// the field is absent.
func (v V2XChargingParametersType) MaxChargePower() *Decimal {
	return copyPointer(v.maxChargePower)
}

// MaxChargePowerL2 returns a copy of maxChargePower_L2 (section 2.113), or nil
// if the field is absent.
func (v V2XChargingParametersType) MaxChargePowerL2() *Decimal {
	return copyPointer(v.maxChargePowerL2)
}

// MaxChargePowerL3 returns a copy of maxChargePower_L3 (section 2.113), or nil
// if the field is absent.
func (v V2XChargingParametersType) MaxChargePowerL3() *Decimal {
	return copyPointer(v.maxChargePowerL3)
}

// MinDischargePower returns a copy of minDischargePower (section 2.113), or
// nil if the field is absent.
func (v V2XChargingParametersType) MinDischargePower() *Decimal {
	return copyPointer(v.minDischargePower)
}

// MinDischargePowerL2 returns a copy of minDischargePower_L2 (section 2.113),
// or nil if the field is absent.
func (v V2XChargingParametersType) MinDischargePowerL2() *Decimal {
	return copyPointer(v.minDischargePowerL2)
}

// MinDischargePowerL3 returns a copy of minDischargePower_L3 (section 2.113),
// or nil if the field is absent.
func (v V2XChargingParametersType) MinDischargePowerL3() *Decimal {
	return copyPointer(v.minDischargePowerL3)
}

// MaxDischargePower returns a copy of maxDischargePower (section 2.113), or
// nil if the field is absent.
func (v V2XChargingParametersType) MaxDischargePower() *Decimal {
	return copyPointer(v.maxDischargePower)
}

// MaxDischargePowerL2 returns a copy of maxDischargePower_L2 (section 2.113),
// or nil if the field is absent.
func (v V2XChargingParametersType) MaxDischargePowerL2() *Decimal {
	return copyPointer(v.maxDischargePowerL2)
}

// MaxDischargePowerL3 returns a copy of maxDischargePower_L3 (section 2.113),
// or nil if the field is absent.
func (v V2XChargingParametersType) MaxDischargePowerL3() *Decimal {
	return copyPointer(v.maxDischargePowerL3)
}

// MinChargeCurrent returns a copy of minChargeCurrent (section 2.113), or nil
// if the field is absent.
func (v V2XChargingParametersType) MinChargeCurrent() *Decimal {
	return copyPointer(v.minChargeCurrent)
}

// MaxChargeCurrent returns a copy of maxChargeCurrent (section 2.113), or nil
// if the field is absent.
func (v V2XChargingParametersType) MaxChargeCurrent() *Decimal {
	return copyPointer(v.maxChargeCurrent)
}

// MinDischargeCurrent returns a copy of minDischargeCurrent (section 2.113),
// or nil if the field is absent.
func (v V2XChargingParametersType) MinDischargeCurrent() *Decimal {
	return copyPointer(v.minDischargeCurrent)
}

// MaxDischargeCurrent returns a copy of maxDischargeCurrent (section 2.113),
// or nil if the field is absent.
func (v V2XChargingParametersType) MaxDischargeCurrent() *Decimal {
	return copyPointer(v.maxDischargeCurrent)
}

// MinVoltage returns a copy of minVoltage (section 2.113), or nil if the field
// is absent.
func (v V2XChargingParametersType) MinVoltage() *Decimal {
	return copyPointer(v.minVoltage)
}

// MaxVoltage returns a copy of maxVoltage (section 2.113), or nil if the field
// is absent.
func (v V2XChargingParametersType) MaxVoltage() *Decimal {
	return copyPointer(v.maxVoltage)
}

// EvTargetEnergyRequest returns a copy of evTargetEnergyRequest (section
// 2.113), or nil if the field is absent.
func (v V2XChargingParametersType) EvTargetEnergyRequest() *Decimal {
	return copyPointer(v.evTargetEnergyRequest)
}

// EvMinEnergyRequest returns a copy of evMinEnergyRequest (section 2.113), or
// nil if the field is absent.
func (v V2XChargingParametersType) EvMinEnergyRequest() *Decimal {
	return copyPointer(v.evMinEnergyRequest)
}

// EvMaxEnergyRequest returns a copy of evMaxEnergyRequest (section 2.113), or
// nil if the field is absent.
func (v V2XChargingParametersType) EvMaxEnergyRequest() *Decimal {
	return copyPointer(v.evMaxEnergyRequest)
}

// EvMinV2XEnergyRequest returns a copy of evMinV2XEnergyRequest (section
// 2.113), or nil if the field is absent.
func (v V2XChargingParametersType) EvMinV2XEnergyRequest() *Decimal {
	return copyPointer(v.evMinV2XEnergyRequest)
}

// EvMaxV2XEnergyRequest returns a copy of evMaxV2XEnergyRequest (section
// 2.113), or nil if the field is absent.
func (v V2XChargingParametersType) EvMaxV2XEnergyRequest() *Decimal {
	return copyPointer(v.evMaxV2XEnergyRequest)
}

// TargetSoC returns a copy of targetSoC (section 2.113), or nil if the field
// is absent.
func (v V2XChargingParametersType) TargetSoC() *Integer {
	return copyPointer(v.targetSoC)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (v V2XChargingParametersType) CustomData() *CustomDataType {
	return copyPointer(v.customData)
}

// String returns a text form of the [V2XChargingParametersType] for debugging.
// It lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	V2XChargingParametersType{maxChargePower: 11000,
//		maxDischargePower: 11000, evMinV2XEnergyRequest: -5000, targetSoC: 80}
//
// The format may change between releases; do not parse it.
func (v V2XChargingParametersType) String() string {
	text := newClassText("V2XChargingParametersType")
	addOptional(text, "minChargePower", v.minChargePower)
	addOptional(text, "minChargePower_L2", v.minChargePowerL2)
	addOptional(text, "minChargePower_L3", v.minChargePowerL3)
	addOptional(text, "maxChargePower", v.maxChargePower)
	addOptional(text, "maxChargePower_L2", v.maxChargePowerL2)
	addOptional(text, "maxChargePower_L3", v.maxChargePowerL3)
	addOptional(text, "minDischargePower", v.minDischargePower)
	addOptional(text, "minDischargePower_L2", v.minDischargePowerL2)
	addOptional(text, "minDischargePower_L3", v.minDischargePowerL3)
	addOptional(text, "maxDischargePower", v.maxDischargePower)
	addOptional(text, "maxDischargePower_L2", v.maxDischargePowerL2)
	addOptional(text, "maxDischargePower_L3", v.maxDischargePowerL3)
	addOptional(text, "minChargeCurrent", v.minChargeCurrent)
	addOptional(text, "maxChargeCurrent", v.maxChargeCurrent)
	addOptional(text, "minDischargeCurrent", v.minDischargeCurrent)
	addOptional(text, "maxDischargeCurrent", v.maxDischargeCurrent)
	addOptional(text, "minVoltage", v.minVoltage)
	addOptional(text, "maxVoltage", v.maxVoltage)
	addOptional(text, "evTargetEnergyRequest", v.evTargetEnergyRequest)
	addOptional(text, "evMinEnergyRequest", v.evMinEnergyRequest)
	addOptional(text, "evMaxEnergyRequest", v.evMaxEnergyRequest)
	addOptional(text, "evMinV2XEnergyRequest", v.evMinV2XEnergyRequest)
	addOptional(text, "evMaxV2XEnergyRequest", v.evMaxV2XEnergyRequest)
	addOptional(text, "targetSoC", v.targetSoC)
	addOptional(text, "customData", v.customData)

	return text.String()
}

// validate reports whether the [V2XChargingParametersType] meets the rules of
// section 2.113 and of the sections of its fields. It returns nil for every
// value from [NewV2XChargingParametersType]. validate never panics.
func (v V2XChargingParametersType) validate() error {
	return errors.Join(
		integerRange(
			"targetSoC",
			percentType,
			percentRule,
			v2xChargingParametersSection,
			v.targetSoC,
			minNonNegative,
			maxPercent,
		),
		nonNegativeDecimals(
			v2xChargingParametersNonNegativeRule,
			v2xChargingParametersSection,
			decimalField{"minChargePower", v.minChargePower},
			decimalField{"minChargePower_L2", v.minChargePowerL2},
			decimalField{"minChargePower_L3", v.minChargePowerL3},
			decimalField{"maxChargePower", v.maxChargePower},
			decimalField{"maxChargePower_L2", v.maxChargePowerL2},
			decimalField{"maxChargePower_L3", v.maxChargePowerL3},
			decimalField{"minDischargePower", v.minDischargePower},
			decimalField{"minDischargePower_L2", v.minDischargePowerL2},
			decimalField{"minDischargePower_L3", v.minDischargePowerL3},
			decimalField{"maxDischargePower", v.maxDischargePower},
			decimalField{"maxDischargePower_L2", v.maxDischargePowerL2},
			decimalField{"maxDischargePower_L3", v.maxDischargePowerL3},
			decimalField{"minChargeCurrent", v.minChargeCurrent},
			decimalField{"maxChargeCurrent", v.maxChargeCurrent},
			decimalField{"minDischargeCurrent", v.minDischargeCurrent},
			decimalField{"maxDischargeCurrent", v.maxDischargeCurrent},
			decimalField{"minVoltage", v.minVoltage},
			decimalField{"maxVoltage", v.maxVoltage},
		),
	)
}
