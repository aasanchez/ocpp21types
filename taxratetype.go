package ocpp21types

import (
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TaxRateType)(nil)

// taxRateSection is the section of Part 2 that defines TaxRateType.
const taxRateSection = "Datatypes 2.105"

// TaxRateTypeFields holds the validated fields of a [TaxRateType] (section
// 2.105). Build each field with its own constructor; [NewTaxRateType] checks
// them.
type TaxRateTypeFields struct {
	// Type is type, string[0..20], 1..1. Spec: "Required. Type of this tax,
	// e.g. "Federal ", "State", for information on receipt."
	Type String20
	// Tax is tax, decimal, 1..1. Spec: "Required. Tax percentage"
	Tax Decimal
	// Stack is stack, integer, 0 <= val, 0..1. Spec: "Optional. Stack level for
	// this type of tax. Default value, when absent, is 0. stack = 0: tax on net
	// price; stack = 1: tax added on top of stack 0; stack = 2: tax added on
	// top of stack 1, etc." Set it to nil to leave the field absent.
	Stack *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TaxRateType is the OCPP 2.1 class TaxRateType: "Tax percentage"
//
// Fields: type (string[0..20], 1..1), tax (decimal, 1..1), stack (integer, 0
// <= val, 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value TaxRateType{} is valid.
//
// Do not compare two TaxRateType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.105 TaxRateType.
type TaxRateType struct {
	typ        String20
	tax        Decimal
	stack      *Integer
	customData *CustomDataType
}

// NewTaxRateType creates a new [TaxRateType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Stack, when set, is in the range "0 <= val" (section 2.105). A value out
//     of the range wraps [ErrInvalidValue].
func NewTaxRateType(
	fields TaxRateTypeFields,
) (TaxRateType, error) {
	taxRate := TaxRateType{
		typ:        fields.Type,
		tax:        fields.Tax,
		stack:      copyPointer(fields.Stack),
		customData: copyPointer(fields.CustomData),
	}

	err := taxRate.validate()
	if err != nil {
		return TaxRateType{}, err
	}

	return taxRate, nil
}

// Type returns type (section 2.105).
func (t TaxRateType) Type() String20 {
	return t.typ
}

// Tax returns tax (section 2.105).
func (t TaxRateType) Tax() Decimal {
	return t.tax
}

// Stack returns a copy of stack (section 2.105), or nil if the field is
// absent.
func (t TaxRateType) Stack() *Integer {
	return copyPointer(t.stack)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TaxRateType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TaxRateType] for debugging. It lists each
// field that is set, in spec order, under its spec field name. For example:
//
//	TaxRateType{type: VAT, tax: 21}
//
// The format may change between releases; do not parse it.
func (t TaxRateType) String() string {
	text := newClassText("TaxRateType")
	text.add("type", t.typ.String())
	text.add("tax", t.tax.String())
	addOptional(text, "stack", t.stack)
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TaxRateType] meets the rules of section 2.105
// and of the sections of its fields. It returns nil for every value from
// [NewTaxRateType]. validate never panics.
func (t TaxRateType) validate() error {
	return integerRange(
		"stack",
		nonNegativeType,
		nonNegativeRule,
		taxRateSection,
		t.stack,
		minNonNegative,
		math.MaxInt32,
	)
}
