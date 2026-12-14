//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*TariffEnergyPriceType)(nil)

// TariffEnergyPriceTypeFields holds the validated fields of a
// [TariffEnergyPriceType] (section 2.98). Build each field with its own
// constructor; [NewTariffEnergyPriceType] checks them.
type TariffEnergyPriceTypeFields struct {
	// PriceKwh is priceKwh, decimal, 1..1. Spec: "Required. Price per kWh
	// (excl. tax) for this element."
	PriceKwh Decimal
	// Conditions is conditions, [TariffConditionsType], 0..1 (section 2.97).
	// Spec: "Optional. Conditions when this tariff element price is applicable.
	// When absent always applicable," Set it to nil to leave the field absent.
	Conditions *TariffConditionsType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TariffEnergyPriceType is the OCPP 2.1 class TariffEnergyPriceType: "Tariff
// with optional conditions for an energy price."
//
// Fields: priceKwh (decimal, 1..1), conditions ([TariffConditionsType], 0..1)
// and customData ([CustomDataType], 0..1).
//
// The zero value TariffEnergyPriceType{} is valid.
//
// Do not compare two TariffEnergyPriceType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.98
// TariffEnergyPriceType.
type TariffEnergyPriceType struct {
	priceKwh   Decimal
	conditions *TariffConditionsType
	customData *CustomDataType
}

// NewTariffEnergyPriceType creates a new [TariffEnergyPriceType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Conditions, when set, meets the rules of [TariffConditionsType] (section
//     2.97). The Field of its error starts with "conditions.".
func NewTariffEnergyPriceType(
	fields TariffEnergyPriceTypeFields,
) (TariffEnergyPriceType, error) {
	tariffEnergyPrice := TariffEnergyPriceType{
		priceKwh:   fields.PriceKwh,
		conditions: copyPointer(fields.Conditions),
		customData: copyPointer(fields.CustomData),
	}

	err := tariffEnergyPrice.validate()
	if err != nil {
		return TariffEnergyPriceType{}, err
	}

	return tariffEnergyPrice, nil
}

// PriceKwh returns priceKwh (section 2.98).
func (t TariffEnergyPriceType) PriceKwh() Decimal {
	return t.priceKwh
}

// Conditions returns a copy of conditions (section 2.98), or nil if the field
// is absent.
func (t TariffEnergyPriceType) Conditions() *TariffConditionsType {
	return copyPointer(t.conditions)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TariffEnergyPriceType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TariffEnergyPriceType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	TariffEnergyPriceType{priceKwh: 0.25}
//
// The format may change between releases; do not parse it.
func (t TariffEnergyPriceType) String() string {
	text := newClassText("TariffEnergyPriceType")
	text.add("priceKwh", t.priceKwh.String())
	addOptional(text, "conditions", t.conditions)
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TariffEnergyPriceType] meets the rules of
// section 2.98 and of the sections of its fields. It returns nil for every
// value from [NewTariffEnergyPriceType]. validate never panics.
func (t TariffEnergyPriceType) validate() error {
	return optionalClass("conditions", t.conditions)
}
