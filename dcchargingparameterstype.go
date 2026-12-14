package ocpp21types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*DCChargingParametersType)(nil)

// dcChargingParametersSection is the section of Part 2 that defines
// DCChargingParametersType.
const dcChargingParametersSection = "Datatypes 2.33"

// DCChargingParametersTypeFields holds the validated fields of a
// [DCChargingParametersType] (section 2.33). Build each field with its own
// constructor; [NewDCChargingParametersType] checks them.
type DCChargingParametersTypeFields struct {
	// EvMaxCurrent is evMaxCurrent, decimal, 1..1. Spec: "Required. Maximum
	// current (in A) supported by the electric vehicle. Includes cable
	// capacity. Relates to: ISO 15118-2:
	// DC_EVChargeParameterType:EVMaximumCurrentLimit"
	EvMaxCurrent Decimal
	// EvMaxVoltage is evMaxVoltage, decimal, 1..1. Spec: "Required. Maximum
	// voltage supported by the electric vehicle. Relates to: ISO 15118-2:
	// DC_EVChargeParameterType: EVMaximumVoltageLimit"
	EvMaxVoltage Decimal
	// EvMaxPower is evMaxPower, decimal, 0..1. Spec: "Optional. Maximum power
	// (in W) supported by the electric vehicle. Required for DC charging.
	// Relates to: ISO 15118-2: DC_EVChargeParameterType: EVMaximumPowerLimit"
	// Set it to nil to leave the field absent.
	EvMaxPower *Decimal
	// EvEnergyCapacity is evEnergyCapacity, decimal, 0..1. Spec: "Optional.
	// Capacity of the electric vehicle battery (in Wh). Relates to: ISO
	// 15118-2: DC_EVChargeParameterType: EVEnergyCapacity" Set it to nil to
	// leave the field absent.
	EvEnergyCapacity *Decimal
	// EnergyAmount is energyAmount, decimal, 0..1. Spec: "Optional. Amount of
	// energy requested (in Wh). This inludes energy required for
	// preconditioning. Relates to: ISO 15118-2: DC_EVChargeParameterType:
	// EVEnergyRequest" Set it to nil to leave the field absent.
	EnergyAmount *Decimal
	// StateOfCharge is stateOfCharge, integer, 0 <= val <= 100, 0..1. Spec:
	// "Optional. Energy available in the battery (in percent of the battery
	// capacity) Relates to: ISO 15118-2: DC_EVChargeParameterType: DC_EVStatus:
	// EVRESSSOC" Set it to nil to leave the field absent.
	StateOfCharge *Integer
	// FullSoC is fullSoC, integer, 0 <= val <= 100, 0..1. Spec: "Optional.
	// Percentage of SoC at which the EV considers the battery fully charged.
	// (possible values: 0 - 100) Relates to: ISO 15118-2:
	// DC_EVChargeParameterType: FullSOC" Set it to nil to leave the field
	// absent.
	FullSoC *Integer
	// BulkSoC is bulkSoC, integer, 0 <= val <= 100, 0..1. Spec: "Optional.
	// Percentage of SoC at which the EV considers a fast charging process to
	// end. (possible values: 0 - 100) Relates to: ISO 15118-2:
	// DC_EVChargeParameterType: BulkSOC" Set it to nil to leave the field
	// absent.
	BulkSoC *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// DCChargingParametersType is the OCPP 2.1 class DCChargingParametersType: "EV
// DC charging parameters for ISO 15118-2"
//
// Fields: evMaxCurrent (decimal, 1..1), evMaxVoltage (decimal, 1..1),
// evMaxPower (decimal, 0..1), evEnergyCapacity (decimal, 0..1), energyAmount
// (decimal, 0..1), stateOfCharge (integer, 0 <= val <= 100, 0..1), fullSoC
// (integer, 0 <= val <= 100, 0..1), bulkSoC (integer, 0 <= val <= 100, 0..1)
// and customData ([CustomDataType], 0..1).
//
// The zero value DCChargingParametersType{} is valid.
//
// Do not compare two DCChargingParametersType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.33
// DCChargingParametersType.
type DCChargingParametersType struct {
	evMaxCurrent     Decimal
	evMaxVoltage     Decimal
	evMaxPower       *Decimal
	evEnergyCapacity *Decimal
	energyAmount     *Decimal
	stateOfCharge    *Integer
	fullSoC          *Integer
	bulkSoC          *Integer
	customData       *CustomDataType
}

// NewDCChargingParametersType creates a new [DCChargingParametersType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - StateOfCharge, when set, is in the range "0 <= val <= 100" (section
//     2.33). A value out of the range wraps [ErrInvalidValue].
//   - FullSoC, when set, is in the range "0 <= val <= 100" (section 2.33). A
//     value out of the range wraps [ErrInvalidValue].
//   - BulkSoC, when set, is in the range "0 <= val <= 100" (section 2.33). A
//     value out of the range wraps [ErrInvalidValue].
func NewDCChargingParametersType(
	fields DCChargingParametersTypeFields,
) (DCChargingParametersType, error) {
	dcChargingParameters := DCChargingParametersType{
		evMaxCurrent:     fields.EvMaxCurrent,
		evMaxVoltage:     fields.EvMaxVoltage,
		evMaxPower:       copyPointer(fields.EvMaxPower),
		evEnergyCapacity: copyPointer(fields.EvEnergyCapacity),
		energyAmount:     copyPointer(fields.EnergyAmount),
		stateOfCharge:    copyPointer(fields.StateOfCharge),
		fullSoC:          copyPointer(fields.FullSoC),
		bulkSoC:          copyPointer(fields.BulkSoC),
		customData:       copyPointer(fields.CustomData),
	}

	err := dcChargingParameters.validate()
	if err != nil {
		return DCChargingParametersType{}, err
	}

	return dcChargingParameters, nil
}

// EvMaxCurrent returns evMaxCurrent (section 2.33).
func (d DCChargingParametersType) EvMaxCurrent() Decimal {
	return d.evMaxCurrent
}

// EvMaxVoltage returns evMaxVoltage (section 2.33).
func (d DCChargingParametersType) EvMaxVoltage() Decimal {
	return d.evMaxVoltage
}

// EvMaxPower returns a copy of evMaxPower (section 2.33), or nil if the field
// is absent.
func (d DCChargingParametersType) EvMaxPower() *Decimal {
	return copyPointer(d.evMaxPower)
}

// EvEnergyCapacity returns a copy of evEnergyCapacity (section 2.33), or nil
// if the field is absent.
func (d DCChargingParametersType) EvEnergyCapacity() *Decimal {
	return copyPointer(d.evEnergyCapacity)
}

// EnergyAmount returns a copy of energyAmount (section 2.33), or nil if the
// field is absent.
func (d DCChargingParametersType) EnergyAmount() *Decimal {
	return copyPointer(d.energyAmount)
}

// StateOfCharge returns a copy of stateOfCharge (section 2.33), or nil if the
// field is absent.
func (d DCChargingParametersType) StateOfCharge() *Integer {
	return copyPointer(d.stateOfCharge)
}

// FullSoC returns a copy of fullSoC (section 2.33), or nil if the field is
// absent.
func (d DCChargingParametersType) FullSoC() *Integer {
	return copyPointer(d.fullSoC)
}

// BulkSoC returns a copy of bulkSoC (section 2.33), or nil if the field is
// absent.
func (d DCChargingParametersType) BulkSoC() *Integer {
	return copyPointer(d.bulkSoC)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (d DCChargingParametersType) CustomData() *CustomDataType {
	return copyPointer(d.customData)
}

// String returns a text form of the [DCChargingParametersType] for debugging.
// It lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	DCChargingParametersType{evMaxCurrent: 200, evMaxVoltage: 800,
//		evMaxPower: 150000, stateOfCharge: 35}
//
// The format may change between releases; do not parse it.
func (d DCChargingParametersType) String() string {
	text := newClassText("DCChargingParametersType")
	text.add("evMaxCurrent", d.evMaxCurrent.String())
	text.add("evMaxVoltage", d.evMaxVoltage.String())
	addOptional(text, "evMaxPower", d.evMaxPower)
	addOptional(text, "evEnergyCapacity", d.evEnergyCapacity)
	addOptional(text, "energyAmount", d.energyAmount)
	addOptional(text, "stateOfCharge", d.stateOfCharge)
	addOptional(text, "fullSoC", d.fullSoC)
	addOptional(text, "bulkSoC", d.bulkSoC)
	addOptional(text, "customData", d.customData)

	return text.String()
}

// validate reports whether the [DCChargingParametersType] meets the rules of
// section 2.33 and of the sections of its fields. It returns nil for every
// value from [NewDCChargingParametersType]. validate never panics.
func (d DCChargingParametersType) validate() error {
	return errors.Join(
		integerRange(
			"stateOfCharge",
			percentType,
			percentRule,
			dcChargingParametersSection,
			d.stateOfCharge,
			minNonNegative,
			maxPercent,
		),
		integerRange(
			"fullSoC",
			percentType,
			percentRule,
			dcChargingParametersSection,
			d.fullSoC,
			minNonNegative,
			maxPercent,
		),
		integerRange(
			"bulkSoC",
			percentType,
			percentRule,
			dcChargingParametersSection,
			d.bulkSoC,
			minNonNegative,
			maxPercent,
		),
	)
}
