package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TariffFixedType)(nil)

const (
	// tariffFixedSection is the section of Part 2 that defines TariffFixedType.
	tariffFixedSection = "Datatypes 2.101"
	// tariffFixedPricesRule is the description of prices in section 2.101, with
	// its cardinality.
	tariffFixedPricesRule = "Required. [cardinality 1..*]"
	// tariffFixedTaxRatesRule is the description of taxRates in section 2.101,
	// with its cardinality.
	tariffFixedTaxRatesRule = "Optional. Applicable tax percentages for " +
		"this tariff dimension. If omitted, no tax is applicable. Not " +
		"providing a tax is different from 0% tax, which would be a value" +
		" of 0.0 here. [cardinality 0..5]"
	// tariffFixedPricesField is the spec name of the field prices.
	tariffFixedPricesField = "prices"
	// tariffFixedTaxRatesField is the spec name of the field taxRates.
	tariffFixedTaxRatesField = "taxRates"
	// tariffFixedTaxRatesMax is the most items taxRates can hold (cardinality
	// 0..5).
	tariffFixedTaxRatesMax = 5
)

// TariffFixedTypeFields holds the validated fields of a [TariffFixedType]
// (section 2.101). Build each field with its own constructor;
// [NewTariffFixedType] checks them.
type TariffFixedTypeFields struct {
	// Prices is prices, [TariffFixedPriceType], 1..* (section 2.100). Spec:
	// "Required."
	Prices []TariffFixedPriceType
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

// TariffFixedType is the OCPP 2.1 class TariffFixedType. Section 2.101 gives
// it no description.
//
// Fields: prices ([TariffFixedPriceType], 1..*), taxRates ([TaxRateType],
// 0..5) and customData ([CustomDataType], 0..1).
//
// The zero value TariffFixedType{} is not valid.
//
// TariffFixedType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.101 TariffFixedType.
type TariffFixedType struct {
	prices     []TariffFixedPriceType
	taxRates   []TaxRateType
	customData *CustomDataType
}

// NewTariffFixedType creates a new [TariffFixedType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Prices has at least one item (section 2.101, cardinality 1..*). An empty
//     list wraps ErrEmptyValue.
//   - Each item of Prices meets the rules of [TariffFixedPriceType] (section
//     2.100). The Field of each error starts with "prices[i].".
//   - TaxRates has at most 5 items (section 2.101, cardinality 0..5). More
//     items wrap ErrInvalidValue.
//   - Each item of TaxRates meets the rules of [TaxRateType] (section 2.105).
//     The Field of each error starts with "taxRates[i].".
func NewTariffFixedType(
	fields TariffFixedTypeFields,
) (TariffFixedType, error) {
	tariffFixed := TariffFixedType{
		prices:     cloneList(fields.Prices),
		taxRates:   cloneList(fields.TaxRates),
		customData: copyPointer(fields.CustomData),
	}

	err := tariffFixed.validate()
	if err != nil {
		return TariffFixedType{}, err
	}

	return tariffFixed, nil
}

// Prices returns a copy of prices (section 2.101). A change to the returned
// slice does not change the [TariffFixedType].
func (t TariffFixedType) Prices() []TariffFixedPriceType {
	return slices.Clone(t.prices)
}

// TaxRates returns a copy of taxRates (section 2.101), or nil if the field is
// absent. A change to the returned slice does not change the
// [TariffFixedType].
func (t TariffFixedType) TaxRates() []TaxRateType {
	return slices.Clone(t.taxRates)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TariffFixedType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TariffFixedType] for debugging. It lists
// each field that is set, in spec order, under its spec field name, and a list
// only by its length. For example:
//
//	TariffFixedType{prices: [1 item]}
//
// The format may change between releases; do not parse it.
func (t TariffFixedType) String() string {
	text := newClassText("TariffFixedType")
	text.list(tariffFixedPricesField, len(t.prices))
	text.list(tariffFixedTaxRatesField, len(t.taxRates))
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TariffFixedType] meets the rules of section
// 2.101 and of the sections of its fields. It returns nil for every value from
// [NewTariffFixedType]. validate never panics.
func (t TariffFixedType) validate() error {
	return errors.Join(
		t.checkPricesCount(),
		classItems(tariffFixedPricesField, t.prices),
		maxItems(
			tariffFixedTaxRatesField,
			"TaxRateType",
			tariffFixedTaxRatesRule,
			tariffFixedSection,
			len(t.taxRates),
			tariffFixedTaxRatesMax,
		),
		classItems(tariffFixedTaxRatesField, t.taxRates),
	)
}

// checkPricesCount reports whether prices has at least one item (cardinality
// 1..*).
func (t TariffFixedType) checkPricesCount() error {
	count := len(t.prices)
	if count == noLength {
		return emptyValue(
			tariffFixedPricesField,
			"TariffFixedPriceType",
			tariffFixedPricesRule,
			tariffFixedSection,
		)
	}

	return nil
}
