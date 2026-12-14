package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TariffEnergyType)(nil)

const (
	// tariffEnergySection is the section of Part 2 that defines
	// TariffEnergyType.
	tariffEnergySection = "Datatypes 2.99"
	// tariffEnergyTaxRatesRule is the description of taxRates in section 2.99,
	// with its cardinality.
	tariffEnergyTaxRatesRule = "Optional. Applicable tax percentages for " +
		"this tariff dimension. If omitted, no tax is applicable. Not " +
		"providing a tax is different from 0% tax, which would be a value" +
		" of 0.0 here. [cardinality 0..5]"
	// pricesRule is the description of prices in section 2.99, with its
	// cardinality.
	pricesRule = "Required. Element tariff price and conditions " +
		"[cardinality 1..*]"
	// tariffEnergyTaxRatesField is the spec name of the field taxRates.
	tariffEnergyTaxRatesField = "taxRates"
	// tariffEnergyTaxRatesMax is the most items taxRates can hold (cardinality
	// 0..5).
	tariffEnergyTaxRatesMax = 5
	// pricesField is the spec name of the field prices.
	pricesField = "prices"
)

// TariffEnergyTypeFields holds the validated fields of a [TariffEnergyType]
// (section 2.99). Build each field with its own constructor;
// [NewTariffEnergyType] checks them.
type TariffEnergyTypeFields struct {
	// TaxRates is taxRates, [TaxRateType], 0..5 (section 2.105). Spec:
	// "Optional. Applicable tax percentages for this tariff dimension. If
	// omitted, no tax is applicable. Not providing a tax is different from 0%
	// tax, which would be a value of 0.0 here." Set it to nil to leave the
	// field absent; an empty list also leaves it absent.
	TaxRates []TaxRateType
	// Prices is prices, [TariffEnergyPriceType], 1..* (section 2.98). Spec:
	// "Required. Element tariff price and conditions"
	Prices []TariffEnergyPriceType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TariffEnergyType is the OCPP 2.1 class TariffEnergyType: "Price elements and
// tax for energy"
//
// Fields: taxRates ([TaxRateType], 0..5), prices ([TariffEnergyPriceType],
// 1..*) and customData ([CustomDataType], 0..1).
//
// The zero value TariffEnergyType{} is not valid.
//
// TariffEnergyType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.99 TariffEnergyType.
type TariffEnergyType struct {
	taxRates   []TaxRateType
	prices     []TariffEnergyPriceType
	customData *CustomDataType
}

// NewTariffEnergyType creates a new [TariffEnergyType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - TaxRates has at most 5 items (section 2.99, cardinality 0..5). More
//     items wrap ErrInvalidValue.
//   - Each item of TaxRates meets the rules of [TaxRateType] (section 2.105).
//     The Field of each error starts with "taxRates[i].".
//   - Prices has at least one item (section 2.99, cardinality 1..*). An empty
//     list wraps ErrEmptyValue.
//   - Each item of Prices meets the rules of [TariffEnergyPriceType] (section
//     2.98). The Field of each error starts with "prices[i].".
func NewTariffEnergyType(
	fields TariffEnergyTypeFields,
) (TariffEnergyType, error) {
	tariffEnergy := TariffEnergyType{
		taxRates:   cloneList(fields.TaxRates),
		prices:     cloneList(fields.Prices),
		customData: copyPointer(fields.CustomData),
	}

	err := tariffEnergy.validate()
	if err != nil {
		return TariffEnergyType{}, err
	}

	return tariffEnergy, nil
}

// TaxRates returns a copy of taxRates (section 2.99), or nil if the field is
// absent. A change to the returned slice does not change the
// [TariffEnergyType].
func (t TariffEnergyType) TaxRates() []TaxRateType {
	return slices.Clone(t.taxRates)
}

// Prices returns a copy of prices (section 2.99). A change to the returned
// slice does not change the [TariffEnergyType].
func (t TariffEnergyType) Prices() []TariffEnergyPriceType {
	return slices.Clone(t.prices)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TariffEnergyType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TariffEnergyType] for debugging. It lists
// each field that is set, in spec order, under its spec field name, and a list
// only by its length. For example:
//
//	TariffEnergyType{taxRates: [1 item], prices: [1 item]}
//
// The format may change between releases; do not parse it.
func (t TariffEnergyType) String() string {
	text := newClassText("TariffEnergyType")
	text.list(tariffEnergyTaxRatesField, len(t.taxRates))
	text.list(pricesField, len(t.prices))
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TariffEnergyType] meets the rules of section
// 2.99 and of the sections of its fields. It returns nil for every value from
// [NewTariffEnergyType]. validate never panics.
func (t TariffEnergyType) validate() error {
	return errors.Join(
		maxItems(
			tariffEnergyTaxRatesField,
			"TaxRateType",
			tariffEnergyTaxRatesRule,
			tariffEnergySection,
			len(t.taxRates),
			tariffEnergyTaxRatesMax,
		),
		classItems(tariffEnergyTaxRatesField, t.taxRates),
		t.checkPricesCount(),
		classItems(pricesField, t.prices),
	)
}

// checkPricesCount reports whether prices has at least one item (cardinality
// 1..*).
func (t TariffEnergyType) checkPricesCount() error {
	count := len(t.prices)
	if count == noLength {
		return emptyValue(
			pricesField,
			"TariffEnergyPriceType",
			pricesRule,
			tariffEnergySection,
		)
	}

	return nil
}
