package ocpp21types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CostType)(nil)

const (
	// costSection is the section of Part 2 that defines CostType.
	costSection = "Datatypes 2.32"
	// amountMultiplierRule is the description of amountMultiplier in
	// section 2.32.
	amountMultiplierRule = "Optional. Values: -3..3, The amountMultiplier " +
		"defines the exponent to base 10 (dec). The final value is " +
		"determined by: amount * 10 ^ amountMultiplier"
	// minAmountMultiplier and maxAmountMultiplier are the range of
	// amountMultiplier (section 2.32).
	minAmountMultiplier = -3
	maxAmountMultiplier = 3
	// costKindRule is the description of costKind in section 2.32.
	costKindRule = "Required. The kind of cost referred to in the message " +
		"element amount"
)

// CostTypeFields holds the validated fields of a [CostType] (section 2.32).
// Build each field with its own constructor; [NewCostType] checks them.
type CostTypeFields struct {
	// CostKind is costKind, [CostKindEnumType], 1..1 (section 3.27). Spec:
	// "Required. The kind of cost referred to in the message element amount"
	CostKind CostKindEnumType
	// Amount is amount, integer, 1..1. Spec: "Required. The estimated or actual
	// cost per kWh"
	Amount Integer
	// AmountMultiplier is amountMultiplier, integer, 0..1. Spec: "Optional.
	// Values: -3..3, The amountMultiplier defines the exponent to base 10
	// (dec). The final value is determined by: amount * 10 ^ amountMultiplier"
	// Set it to nil to leave the field absent.
	AmountMultiplier *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// CostType is the OCPP 2.1 class CostType. Section 2.32 gives it no
// description.
//
// Fields: costKind ([CostKindEnumType], 1..1), amount (integer, 1..1),
// amountMultiplier (integer, 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value CostType{} is not valid.
//
// Do not compare two CostType values with ==: each optional field is a pointer
// to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.32 CostType.
type CostType struct {
	costKind         CostKindEnumType
	amount           Integer
	amountMultiplier *Integer
	customData       *CustomDataType
}

// NewCostType creates a new [CostType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - CostKind is "Required" and is a [CostKindEnumType] value (sections 2.32
//     and 3.27). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - AmountMultiplier, when set, is -3 to 3 (section 2.32): "Values: -3..3".
//     Any other value wraps [ErrInvalidValue].
func NewCostType(
	fields CostTypeFields,
) (CostType, error) {
	cost := CostType{
		costKind:         fields.CostKind,
		amount:           fields.Amount,
		amountMultiplier: copyPointer(fields.AmountMultiplier),
		customData:       copyPointer(fields.CustomData),
	}

	err := cost.validate()
	if err != nil {
		return CostType{}, err
	}

	return cost, nil
}

// CostKind returns costKind (section 2.32).
func (c CostType) CostKind() CostKindEnumType {
	return c.costKind
}

// Amount returns amount (section 2.32).
func (c CostType) Amount() Integer {
	return c.amount
}

// AmountMultiplier returns a copy of amountMultiplier (section 2.32), or nil
// if the field is absent.
func (c CostType) AmountMultiplier() *Integer {
	return copyPointer(c.amountMultiplier)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c CostType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [CostType] for debugging. It lists each
// field that is set, in spec order, under its spec field name. For example:
//
//	CostType{costKind: RelativePricePercentage, amount: 120}
//
// The format may change between releases; do not parse it.
func (c CostType) String() string {
	text := newClassText("CostType")
	text.add("costKind", c.costKind.String())
	text.add("amount", c.amount.String())
	addOptional(text, "amountMultiplier", c.amountMultiplier)
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [CostType] meets the rules of section 2.32 and
// of the sections of its fields. It returns nil for every value from
// [NewCostType]. validate never panics.
func (c CostType) validate() error {
	return errors.Join(
		requiredEnum(
			"costKind",
			"CostKindEnumType",
			c.costKind,
			costKindRule,
			costSection,
			"Enumerations 3.27",
		),
		integerRange(
			"amountMultiplier",
			integerType,
			amountMultiplierRule,
			costSection,
			c.amountMultiplier,
			minAmountMultiplier,
			maxAmountMultiplier,
		),
	)
}
