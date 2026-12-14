//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*TariffTimePriceType)(nil)

// TariffTimePriceTypeFields holds the validated fields of a
// [TariffTimePriceType] (section 2.102). Build each field with its own
// constructor; [NewTariffTimePriceType] checks them.
type TariffTimePriceTypeFields struct {
	// PriceMinute is priceMinute, decimal, 1..1. Spec: "Required. Price per
	// minute (excl. tax) for this element."
	PriceMinute Decimal
	// Conditions is conditions, [TariffConditionsType], 0..1 (section 2.97).
	// Spec: "Optional. Conditions when this tariff element price is applicable.
	// When absent always applicable," Set it to nil to leave the field absent.
	Conditions *TariffConditionsType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TariffTimePriceType is the OCPP 2.1 class TariffTimePriceType: "Tariff with
// optional conditions for a time duration price."
//
// Fields: priceMinute (decimal, 1..1), conditions ([TariffConditionsType],
// 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value TariffTimePriceType{} is valid.
//
// Do not compare two TariffTimePriceType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.102
// TariffTimePriceType.
type TariffTimePriceType struct {
	priceMinute Decimal
	conditions  *TariffConditionsType
	customData  *CustomDataType
}

// NewTariffTimePriceType creates a new [TariffTimePriceType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Conditions, when set, meets the rules of [TariffConditionsType] (section
//     2.97). The Field of its error starts with "conditions.".
func NewTariffTimePriceType(
	fields TariffTimePriceTypeFields,
) (TariffTimePriceType, error) {
	tariffTimePrice := TariffTimePriceType{
		priceMinute: fields.PriceMinute,
		conditions:  copyPointer(fields.Conditions),
		customData:  copyPointer(fields.CustomData),
	}

	err := tariffTimePrice.validate()
	if err != nil {
		return TariffTimePriceType{}, err
	}

	return tariffTimePrice, nil
}

// PriceMinute returns priceMinute (section 2.102).
func (t TariffTimePriceType) PriceMinute() Decimal {
	return t.priceMinute
}

// Conditions returns a copy of conditions (section 2.102), or nil if the field
// is absent.
func (t TariffTimePriceType) Conditions() *TariffConditionsType {
	return copyPointer(t.conditions)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TariffTimePriceType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TariffTimePriceType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	TariffTimePriceType{priceMinute: 0.10}
//
// The format may change between releases; do not parse it.
func (t TariffTimePriceType) String() string {
	text := newClassText("TariffTimePriceType")
	text.add("priceMinute", t.priceMinute.String())
	addOptional(text, "conditions", t.conditions)
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TariffTimePriceType] meets the rules of
// section 2.102 and of the sections of its fields. It returns nil for every
// value from [NewTariffTimePriceType]. validate never panics.
func (t TariffTimePriceType) validate() error {
	return optionalClass("conditions", t.conditions)
}
