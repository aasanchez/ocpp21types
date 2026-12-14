package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TariffTimeType)(nil)

const (
	// tariffTimeSection is the section of Part 2 that defines TariffTimeType.
	tariffTimeSection = "Datatypes 2.103"
	// tariffTimePricesRule is the description of prices in section 2.103, with
	// its cardinality.
	tariffTimePricesRule = "Required. Element tariff price and conditions " +
		"[cardinality 1..*]"
	// tariffTimeTaxRatesRule is the description of taxRates in section 2.103,
	// with its cardinality.
	tariffTimeTaxRatesRule = "Optional. Applicable tax percentages for this" +
		" tariff dimension. If omitted, no tax is applicable. Not " +
		"providing a tax is different from 0% tax, which would be a value" +
		" of 0.0 here. [cardinality 0..5]"
	// tariffTimePricesField is the spec name of the field prices.
	tariffTimePricesField = "prices"
	// tariffTimeTaxRatesField is the spec name of the field taxRates.
	tariffTimeTaxRatesField = "taxRates"
	// tariffTimeTaxRatesMax is the most items taxRates can hold (cardinality
	// 0..5).
	tariffTimeTaxRatesMax = 5
)

// TariffTimeTypeFields holds the validated fields of a [TariffTimeType]
// (section 2.103). Build each field with its own constructor;
// [NewTariffTimeType] checks them.
type TariffTimeTypeFields struct {
	// Prices is prices, [TariffTimePriceType], 1..* (section 2.102). Spec:
	// "Required. Element tariff price and conditions"
	Prices []TariffTimePriceType
	// TaxRates is taxRates, [TaxRateType], 0..5 (section 2.105). Spec:
	// "Optional. Applicable tax percentages for this tariff dimension. If
	// omitted, no tax is applicable. Not providing a tax is different from 0%
	// tax, which would be a value of 0.0 here." Set it to nil to leave the
	// field absent; an empty list also leaves it absent.
	TaxRates []TaxRateType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TariffTimeType is the OCPP 2.1 class TariffTimeType: "Price elements and tax
// for time"
//
// Fields: prices ([TariffTimePriceType], 1..*), taxRates ([TaxRateType], 0..5)
// and customData ([CustomDataType], 0..1).
//
// The zero value TariffTimeType{} is not valid.
//
// TariffTimeType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.103 TariffTimeType.
type TariffTimeType struct {
	prices     []TariffTimePriceType
	taxRates   []TaxRateType
	customData *CustomDataType
}

// NewTariffTimeType creates a new [TariffTimeType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Prices has at least one item (section 2.103, cardinality 1..*). An empty
//     list wraps ErrEmptyValue.
//   - Each item of Prices meets the rules of [TariffTimePriceType] (section
//     2.102). The Field of each error starts with "prices[i].".
//   - TaxRates has at most 5 items (section 2.103, cardinality 0..5). More
//     items wrap ErrInvalidValue.
//   - Each item of TaxRates meets the rules of [TaxRateType] (section 2.105).
//     The Field of each error starts with "taxRates[i].".
func NewTariffTimeType(
	fields TariffTimeTypeFields,
) (TariffTimeType, error) {
	tariffTime := TariffTimeType{
		prices:     cloneList(fields.Prices),
		taxRates:   cloneList(fields.TaxRates),
		customData: copyPointer(fields.CustomData),
	}

	err := tariffTime.validate()
	if err != nil {
		return TariffTimeType{}, err
	}

	return tariffTime, nil
}

// Prices returns a copy of prices (section 2.103). A change to the returned
// slice does not change the [TariffTimeType].
func (t TariffTimeType) Prices() []TariffTimePriceType {
	return slices.Clone(t.prices)
}

// TaxRates returns a copy of taxRates (section 2.103), or nil if the field is
// absent. A change to the returned slice does not change the [TariffTimeType].
func (t TariffTimeType) TaxRates() []TaxRateType {
	return slices.Clone(t.taxRates)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TariffTimeType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TariffTimeType] for debugging. It lists
// each field that is set, in spec order, under its spec field name, and a list
// only by its length. For example:
//
//	TariffTimeType{prices: [1 item]}
//
// The format may change between releases; do not parse it.
func (t TariffTimeType) String() string {
	text := newClassText("TariffTimeType")
	text.list(tariffTimePricesField, len(t.prices))
	text.list(tariffTimeTaxRatesField, len(t.taxRates))
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TariffTimeType] meets the rules of section
// 2.103 and of the sections of its fields. It returns nil for every value from
// [NewTariffTimeType]. validate never panics.
func (t TariffTimeType) validate() error {
	return errors.Join(
		t.checkPricesCount(),
		classItems(tariffTimePricesField, t.prices),
		maxItems(
			tariffTimeTaxRatesField,
			"TaxRateType",
			tariffTimeTaxRatesRule,
			tariffTimeSection,
			len(t.taxRates),
			tariffTimeTaxRatesMax,
		),
		classItems(tariffTimeTaxRatesField, t.taxRates),
	)
}

// checkPricesCount reports whether prices has at least one item (cardinality
// 1..*).
func (t TariffTimeType) checkPricesCount() error {
	count := len(t.prices)
	if count == noLength {
		return emptyValue(
			tariffTimePricesField,
			"TariffTimePriceType",
			tariffTimePricesRule,
			tariffTimeSection,
		)
	}

	return nil
}
