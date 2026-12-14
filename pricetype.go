package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*PriceType)(nil)

const (
	// priceSection is the section of Part 2 that defines PriceType.
	priceSection = "Datatypes 2.80"
	// taxRatesRule is the description of taxRates in section 2.80, with its
	// cardinality.
	taxRatesRule = "Optional. Tax percentages that were used to calculate " +
		"inclTax from exclTax (for displaying/printing on invoices). " +
		"[cardinality 0..5]"
	// priceTaxRule is the text of section 2.80 that requires exclTax or
	// inclTax.
	priceTaxRule = "At least one of exclTax, inclTax must be present."
	// taxRatesField is the spec name of the field taxRates.
	taxRatesField = "taxRates"
	// taxRatesMax is the most items taxRates can hold (cardinality 0..5).
	taxRatesMax = 5
)

// PriceTypeFields holds the validated fields of a [PriceType] (section 2.80).
// Build each field with its own constructor; [NewPriceType] checks them.
type PriceTypeFields struct {
	// ExclTax is exclTax, decimal, 0..1. Spec: "Optional. Price/cost excluding
	// tax. Can be absent if inclTax is present." Set it to nil to leave the
	// field absent.
	ExclTax *Decimal
	// InclTax is inclTax, decimal, 0..1. Spec: "Optional. Price/cost including
	// tax. Can be absent if exclTax is present." Set it to nil to leave the
	// field absent.
	InclTax *Decimal
	// TaxRates is taxRates, [TaxRateType], 0..5 (section 2.105). Spec:
	// "Optional. Tax percentages that were used to calculate inclTax from
	// exclTax (for displaying/printing on invoices)." Set it to nil to leave
	// the field absent; an empty list also leaves it absent.
	TaxRates []TaxRateType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// PriceType is the OCPP 2.1 class PriceType: "Price with and without tax. At
// least one of exclTax, inclTax must be present."
//
// Fields: exclTax (decimal, 0..1), inclTax (decimal, 0..1), taxRates
// ([TaxRateType], 0..5) and customData ([CustomDataType], 0..1).
//
// The zero value PriceType{} is not valid.
//
// PriceType holds a list, so == does not compile for it. Compare the accessors
// one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.80 PriceType.
type PriceType struct {
	exclTax    *Decimal
	inclTax    *Decimal
	taxRates   []TaxRateType
	customData *CustomDataType
}

// NewPriceType creates a new [PriceType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - TaxRates has at most 5 items (section 2.80, cardinality 0..5). More
//     items wrap ErrInvalidValue.
//   - Each item of TaxRates meets the rules of [TaxRateType] (section 2.105).
//     The Field of each error starts with "taxRates[i].".
//   - ExclTax or InclTax, or both, are present (section 2.80). When both are
//     absent, the error wraps [ErrEmptyValue] with the Field "exclTax".
func NewPriceType(
	fields PriceTypeFields,
) (PriceType, error) {
	price := PriceType{
		exclTax:    copyPointer(fields.ExclTax),
		inclTax:    copyPointer(fields.InclTax),
		taxRates:   cloneList(fields.TaxRates),
		customData: copyPointer(fields.CustomData),
	}

	err := price.validate()
	if err != nil {
		return PriceType{}, err
	}

	return price, nil
}

// ExclTax returns a copy of exclTax (section 2.80), or nil if the field is
// absent.
func (p PriceType) ExclTax() *Decimal {
	return copyPointer(p.exclTax)
}

// InclTax returns a copy of inclTax (section 2.80), or nil if the field is
// absent.
func (p PriceType) InclTax() *Decimal {
	return copyPointer(p.inclTax)
}

// TaxRates returns a copy of taxRates (section 2.80), or nil if the field is
// absent. A change to the returned slice does not change the [PriceType].
func (p PriceType) TaxRates() []TaxRateType {
	return slices.Clone(p.taxRates)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (p PriceType) CustomData() *CustomDataType {
	return copyPointer(p.customData)
}

// String returns a text form of the [PriceType] for debugging. It lists each
// field that is set, in spec order, under its spec field name, and a list only
// by its length. For example:
//
//	PriceType{exclTax: 0.25, inclTax: 0.3025, taxRates: [1 item]}
//
// The format may change between releases; do not parse it.
func (p PriceType) String() string {
	text := newClassText("PriceType")
	addOptional(text, "exclTax", p.exclTax)
	addOptional(text, "inclTax", p.inclTax)
	text.list(taxRatesField, len(p.taxRates))
	addOptional(text, "customData", p.customData)

	return text.String()
}

// validate reports whether the [PriceType] meets the rules of section 2.80 and
// of the sections of its fields. It returns nil for every value from
// [NewPriceType]. validate never panics.
func (p PriceType) validate() error {
	return errors.Join(
		maxItems(
			taxRatesField,
			"TaxRateType",
			taxRatesRule,
			priceSection,
			len(p.taxRates),
			taxRatesMax,
		),
		classItems(taxRatesField, p.taxRates),
		taxPresent(priceTaxRule, priceSection, p.exclTax, p.inclTax),
	)
}
