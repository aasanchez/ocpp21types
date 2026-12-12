//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*EVPriceRuleType)(nil)

// EVPriceRuleTypeFields holds the validated fields of an [EVPriceRuleType]
// (section 2.46). Build each field with its own constructor.
type EVPriceRuleTypeFields struct {
	// EnergyFee is energyFee, decimal, 1..1. Spec: "Required. Cost per kWh."
	EnergyFee Decimal
	// PowerRangeStart is powerRangeStart, decimal, 1..1. Spec: "Required. The
	// EnergyFee applies between this value and the value of the PowerRangeStart
	// of the subsequent EVPriceRule. If the power is below this value, the
	// EnergyFee of the previous EVPriceRule applies. Negative values are used
	// for discharging."
	PowerRangeStart Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// EVPriceRuleType is the OCPP 2.1 class EVPriceRuleType: "(2.1) An entry in
// price schedule over time for which EV is willing to discharge."
//
// Fields: energyFee (decimal, 1..1), powerRangeStart (decimal, 1..1) and
// customData ([CustomDataType], 0..1).
//
// Section 2.46 states no rule beyond the field types, so every
// EVPriceRuleType, including the zero value EVPriceRuleType{}, is valid.
//
// Do not compare two EVPriceRuleType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.46 EVPriceRuleType.
type EVPriceRuleType struct {
	energyFee       Decimal
	powerRangeStart Decimal
	customData      *CustomDataType
}

// NewEVPriceRuleType creates a new [EVPriceRuleType] from validated fields
// (section 2.46). It cannot fail: section 2.46 states no rule beyond the field
// types, which the field constructors check.
func NewEVPriceRuleType(fields EVPriceRuleTypeFields) EVPriceRuleType {
	return EVPriceRuleType{
		energyFee:       fields.EnergyFee,
		powerRangeStart: fields.PowerRangeStart,
		customData:      copyPointer(fields.CustomData),
	}
}

// EnergyFee returns energyFee (section 2.46).
func (e EVPriceRuleType) EnergyFee() Decimal {
	return e.energyFee
}

// PowerRangeStart returns powerRangeStart (section 2.46).
func (e EVPriceRuleType) PowerRangeStart() Decimal {
	return e.powerRangeStart
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (e EVPriceRuleType) CustomData() *CustomDataType {
	return copyPointer(e.customData)
}

// String returns a text form of the [EVPriceRuleType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	EVPriceRuleType{energyFee: 0.25, powerRangeStart: 0}
//
// The format may change between releases; do not parse it.
func (e EVPriceRuleType) String() string {
	text := newClassText("EVPriceRuleType")
	text.add("energyFee", e.energyFee.String())
	text.add("powerRangeStart", e.powerRangeStart.String())
	addOptional(text, "customData", e.customData)

	return text.String()
}
