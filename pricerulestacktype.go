package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*PriceRuleStackType)(nil)

const (
	// priceRuleStackSection is the section of Part 2 that defines
	// PriceRuleStackType.
	priceRuleStackSection = "Datatypes 2.78"
	// priceRuleRule is the description of priceRule in section 2.78, with its
	// cardinality.
	priceRuleRule = "Required. Contains the price rules. [cardinality 1..8]"
	// priceRuleField is the spec name of the field priceRule.
	priceRuleField = "priceRule"
	// priceRuleMax is the most items priceRule can hold (cardinality 1..8).
	priceRuleMax = 8
)

// PriceRuleStackTypeFields holds the validated fields of a
// [PriceRuleStackType] (section 2.78). Build each field with its own
// constructor; [NewPriceRuleStackType] checks them.
type PriceRuleStackTypeFields struct {
	// Duration is duration, integer, 1..1. Spec: "Required. Duration of the
	// stack of price rules. he amount of seconds that define the duration of
	// the given PriceRule(s)."
	Duration Integer
	// PriceRule is priceRule, [PriceRuleType], 1..8 (section 2.79). Spec:
	// "Required. Contains the price rules."
	PriceRule []PriceRuleType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// PriceRuleStackType is the OCPP 2.1 class PriceRuleStackType: "Part of ISO
// 15118-20 price schedule."
//
// Fields: duration (integer, 1..1), priceRule ([PriceRuleType], 1..8) and
// customData ([CustomDataType], 0..1).
//
// The zero value PriceRuleStackType{} is not valid.
//
// PriceRuleStackType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.78
// PriceRuleStackType.
type PriceRuleStackType struct {
	duration   Integer
	priceRule  []PriceRuleType
	customData *CustomDataType
}

// NewPriceRuleStackType creates a new [PriceRuleStackType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - PriceRule has 1 to 8 items (section 2.78, cardinality 1..8). An empty
//     list wraps ErrEmptyValue; more items wrap ErrInvalidValue.
//   - Each item of PriceRule meets the rules of [PriceRuleType] (section
//     2.79). The Field of each error starts with "priceRule[i].".
func NewPriceRuleStackType(
	fields PriceRuleStackTypeFields,
) (PriceRuleStackType, error) {
	priceRuleStack := PriceRuleStackType{
		duration:   fields.Duration,
		priceRule:  cloneList(fields.PriceRule),
		customData: copyPointer(fields.CustomData),
	}

	err := priceRuleStack.validate()
	if err != nil {
		return PriceRuleStackType{}, err
	}

	return priceRuleStack, nil
}

// Duration returns duration (section 2.78).
func (p PriceRuleStackType) Duration() Integer {
	return p.duration
}

// PriceRule returns a copy of priceRule (section 2.78). A change to the
// returned slice does not change the [PriceRuleStackType].
func (p PriceRuleStackType) PriceRule() []PriceRuleType {
	return slices.Clone(p.priceRule)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (p PriceRuleStackType) CustomData() *CustomDataType {
	return copyPointer(p.customData)
}

// String returns a text form of the [PriceRuleStackType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	PriceRuleStackType{duration: 3600, priceRule: [2 items]}
//
// The format may change between releases; do not parse it.
func (p PriceRuleStackType) String() string {
	text := newClassText("PriceRuleStackType")
	text.add("duration", p.duration.String())
	text.list(priceRuleField, len(p.priceRule))
	addOptional(text, "customData", p.customData)

	return text.String()
}

// validate reports whether the [PriceRuleStackType] meets the rules of section
// 2.78 and of the sections of its fields. It returns nil for every value from
// [NewPriceRuleStackType]. validate never panics.
func (p PriceRuleStackType) validate() error {
	return errors.Join(
		p.checkPriceRuleCount(),
		classItems(priceRuleField, p.priceRule),
	)
}

// checkPriceRuleCount reports whether priceRule has 1 to 8 items (cardinality
// 1..8).
func (p PriceRuleStackType) checkPriceRuleCount() error {
	count := len(p.priceRule)
	if count == noLength {
		return emptyValue(
			priceRuleField,
			"PriceRuleType",
			priceRuleRule,
			priceRuleStackSection,
		)
	}

	return maxItems(
		priceRuleField,
		"PriceRuleType",
		priceRuleRule,
		priceRuleStackSection,
		count,
		priceRuleMax,
	)
}
