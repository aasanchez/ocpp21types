//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*TariffFixedPriceType)(nil)

// TariffFixedPriceTypeFields holds the validated fields of a
// [TariffFixedPriceType] (section 2.100). Build each field with its own
// constructor; [NewTariffFixedPriceType] checks them.
type TariffFixedPriceTypeFields struct {
	// PriceFixed is priceFixed, decimal, 1..1. Spec: "Required. Fixed price for
	// this element e.g. a start fee."
	PriceFixed Decimal
	// Conditions is conditions, [TariffConditionsFixedType], 0..1 (section
	// 2.96). Spec: "Optional. Conditions when this tariff element price is
	// applicable. When absent always applicable," Set it to nil to leave the
	// field absent.
	Conditions *TariffConditionsFixedType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TariffFixedPriceType is the OCPP 2.1 class TariffFixedPriceType: "Tariff
// with optional conditions for a fixed price."
//
// Fields: priceFixed (decimal, 1..1), conditions ([TariffConditionsFixedType],
// 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value TariffFixedPriceType{} is valid.
//
// Do not compare two TariffFixedPriceType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.100
// TariffFixedPriceType.
type TariffFixedPriceType struct {
	priceFixed Decimal
	conditions *TariffConditionsFixedType
	customData *CustomDataType
}

// NewTariffFixedPriceType creates a new [TariffFixedPriceType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Conditions, when set, meets the rules of [TariffConditionsFixedType]
//     (section 2.96). The Field of its error starts with "conditions.".
func NewTariffFixedPriceType(
	fields TariffFixedPriceTypeFields,
) (TariffFixedPriceType, error) {
	tariffFixedPrice := TariffFixedPriceType{
		priceFixed: fields.PriceFixed,
		conditions: copyPointer(fields.Conditions),
		customData: copyPointer(fields.CustomData),
	}

	err := tariffFixedPrice.validate()
	if err != nil {
		return TariffFixedPriceType{}, err
	}

	return tariffFixedPrice, nil
}

// PriceFixed returns priceFixed (section 2.100).
func (t TariffFixedPriceType) PriceFixed() Decimal {
	return t.priceFixed
}

// Conditions returns a copy of conditions (section 2.100), or nil if the field
// is absent.
func (t TariffFixedPriceType) Conditions() *TariffConditionsFixedType {
	return copyPointer(t.conditions)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TariffFixedPriceType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TariffFixedPriceType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	TariffFixedPriceType{priceFixed: 1.50}
//
// The format may change between releases; do not parse it.
func (t TariffFixedPriceType) String() string {
	text := newClassText("TariffFixedPriceType")
	text.add("priceFixed", t.priceFixed.String())
	addOptional(text, "conditions", t.conditions)
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TariffFixedPriceType] meets the rules of
// section 2.100 and of the sections of its fields. It returns nil for every
// value from [NewTariffFixedPriceType]. validate never panics.
func (t TariffFixedPriceType) validate() error {
	return optionalClass("conditions", t.conditions)
}
