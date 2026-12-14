package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ACChargingParametersType)(nil)

// ACChargingParametersTypeFields holds the validated fields of an
// [ACChargingParametersType] (section 2.2). Build each field with its own
// constructor.
type ACChargingParametersTypeFields struct {
	// EnergyAmount is energyAmount, decimal, 1..1. Spec: "Required. Amount of
	// energy requested (in Wh). This includes energy required for
	// preconditioning. Relates to: ISO 15118-2: AC_EVChargeParameterType:
	// EAmount ISO 15118-20: Dynamic/Scheduled_SEReqControlModeType:
	// EVTargetEnergyRequest"
	EnergyAmount Decimal
	// EvMinCurrent is evMinCurrent, decimal, 1..1. Spec: "Required. Minimum
	// current (amps) supported by the electric vehicle (per phase). Relates to:
	// ISO 15118-2: AC_EVChargeParameterType: EVMinCurrent"
	EvMinCurrent Decimal
	// EvMaxCurrent is evMaxCurrent, decimal, 1..1. Spec: "Required. Maximum
	// current (amps) supported by the electric vehicle (per phase). Includes
	// cable capacity. Relates to: ISO 15118-2: AC_EVChargeParameterType:
	// EVMaxCurrent"
	EvMaxCurrent Decimal
	// EvMaxVoltage is evMaxVoltage, decimal, 1..1. Spec: "Required. Maximum
	// voltage supported by the electric vehicle. Relates to: ISO 15118-2:
	// AC_EVChargeParameterType: EVMaxVoltage"
	EvMaxVoltage Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ACChargingParametersType is the OCPP 2.1 class ACChargingParametersType: "EV
// AC charging parameters for ISO 15118-2"
//
// Fields: energyAmount (decimal, 1..1), evMinCurrent (decimal, 1..1),
// evMaxCurrent (decimal, 1..1), evMaxVoltage (decimal, 1..1) and customData
// ([CustomDataType], 0..1).
//
// Section 2.2 states no rule beyond the field types, so every
// ACChargingParametersType, including the zero value
// ACChargingParametersType{}, is valid.
//
// Do not compare two ACChargingParametersType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.2
// ACChargingParametersType.
type ACChargingParametersType struct {
	energyAmount Decimal
	evMinCurrent Decimal
	evMaxCurrent Decimal
	evMaxVoltage Decimal
	customData   *CustomDataType
}

// NewACChargingParametersType creates a new [ACChargingParametersType] from
// validated fields (section 2.2). It cannot fail: section 2.2 states no rule
// beyond the field types, which the field constructors check.
func NewACChargingParametersType(
	fields ACChargingParametersTypeFields,
) ACChargingParametersType {
	return ACChargingParametersType{
		energyAmount: fields.EnergyAmount,
		evMinCurrent: fields.EvMinCurrent,
		evMaxCurrent: fields.EvMaxCurrent,
		evMaxVoltage: fields.EvMaxVoltage,
		customData:   copyPointer(fields.CustomData),
	}
}

// EnergyAmount returns energyAmount (section 2.2).
func (a ACChargingParametersType) EnergyAmount() Decimal {
	return a.energyAmount
}

// EvMinCurrent returns evMinCurrent (section 2.2).
func (a ACChargingParametersType) EvMinCurrent() Decimal {
	return a.evMinCurrent
}

// EvMaxCurrent returns evMaxCurrent (section 2.2).
func (a ACChargingParametersType) EvMaxCurrent() Decimal {
	return a.evMaxCurrent
}

// EvMaxVoltage returns evMaxVoltage (section 2.2).
func (a ACChargingParametersType) EvMaxVoltage() Decimal {
	return a.evMaxVoltage
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (a ACChargingParametersType) CustomData() *CustomDataType {
	return copyPointer(a.customData)
}

// String returns a text form of the [ACChargingParametersType] for debugging.
// It lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	ACChargingParametersType{energyAmount: 20000, evMinCurrent: 6,
//		evMaxCurrent: 32, evMaxVoltage: 400}
//
// The format may change between releases; do not parse it.
func (a ACChargingParametersType) String() string {
	text := newClassText("ACChargingParametersType")
	text.add("energyAmount", a.energyAmount.String())
	text.add("evMinCurrent", a.evMinCurrent.String())
	text.add("evMaxCurrent", a.evMaxCurrent.String())
	text.add("evMaxVoltage", a.evMaxVoltage.String())
	addOptional(text, "customData", a.customData)

	return text.String()
}
