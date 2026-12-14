package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*TotalPriceType)(nil)

const (
	// totalPriceSection is the section of Part 2 that defines TotalPriceType.
	totalPriceSection = "Datatypes 2.108"
	// totalPriceTaxRule is the text of section 2.108 that requires exclTax or
	// inclTax.
	totalPriceTaxRule = "Optional. Price/cost excluding tax. Can be absent " +
		"if inclTax is present."
)

// TotalPriceTypeFields holds the validated fields of a [TotalPriceType]
// (section 2.108). Build each field with its own constructor;
// [NewTotalPriceType] checks them.
type TotalPriceTypeFields struct {
	// ExclTax is exclTax, decimal, 0..1. Spec: "Optional. Price/cost excluding
	// tax. Can be absent if inclTax is present." Set it to nil to leave the
	// field absent.
	ExclTax *Decimal
	// InclTax is inclTax, decimal, 0..1. Spec: "Optional. Price/cost including
	// tax. Can be absent if exclTax is present." Set it to nil to leave the
	// field absent.
	InclTax *Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TotalPriceType is the OCPP 2.1 class TotalPriceType: "Total cost with and
// without tax. Contains the total of energy, charging time, idle time, fixed
// and reservation costs including and/or excluding tax."
//
// Fields: exclTax (decimal, 0..1), inclTax (decimal, 0..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value TotalPriceType{} is not valid.
//
// Do not compare two TotalPriceType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.108 TotalPriceType.
type TotalPriceType struct {
	exclTax    *Decimal
	inclTax    *Decimal
	customData *CustomDataType
}

// NewTotalPriceType creates a new [TotalPriceType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - ExclTax or InclTax, or both, are present (section 2.108). When both are
//     absent, the error wraps [ErrEmptyValue] with the Field "exclTax".
func NewTotalPriceType(
	fields TotalPriceTypeFields,
) (TotalPriceType, error) {
	totalPrice := TotalPriceType{
		exclTax:    copyPointer(fields.ExclTax),
		inclTax:    copyPointer(fields.InclTax),
		customData: copyPointer(fields.CustomData),
	}

	err := totalPrice.validate()
	if err != nil {
		return TotalPriceType{}, err
	}

	return totalPrice, nil
}

// ExclTax returns a copy of exclTax (section 2.108), or nil if the field is
// absent.
func (t TotalPriceType) ExclTax() *Decimal {
	return copyPointer(t.exclTax)
}

// InclTax returns a copy of inclTax (section 2.108), or nil if the field is
// absent.
func (t TotalPriceType) InclTax() *Decimal {
	return copyPointer(t.inclTax)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TotalPriceType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TotalPriceType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	TotalPriceType{exclTax: 3.125, inclTax: 3.78}
//
// The format may change between releases; do not parse it.
func (t TotalPriceType) String() string {
	text := newClassText("TotalPriceType")
	addOptional(text, "exclTax", t.exclTax)
	addOptional(text, "inclTax", t.inclTax)
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TotalPriceType] meets the rules of section
// 2.108 and of the sections of its fields. It returns nil for every value from
// [NewTotalPriceType]. validate never panics.
func (t TotalPriceType) validate() error {
	return taxPresent(
		totalPriceTaxRule, totalPriceSection, t.exclTax, t.inclTax,
	)
}
