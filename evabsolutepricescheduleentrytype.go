//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import (
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*EVAbsolutePriceScheduleEntryType)(nil)

const (
	// evAbsolutePriceScheduleEntrySection is the section of Part 2 that defines
	// EVAbsolutePriceScheduleEntryType.
	evAbsolutePriceScheduleEntrySection = "Datatypes 2.40"
	// evPriceRuleRule is the description of evPriceRule in section 2.40, with
	// its cardinality.
	evPriceRuleRule = "Required. A set of pricing rules for energy costs. " +
		"[cardinality 1..8]"
	// evPriceRuleField is the spec name of the field evPriceRule.
	evPriceRuleField = "evPriceRule"
	// evPriceRuleMax is the most items evPriceRule can hold (cardinality 1..8).
	evPriceRuleMax = 8
)

// EVAbsolutePriceScheduleEntryTypeFields holds the validated fields of an
// [EVAbsolutePriceScheduleEntryType] (section 2.40). Build each field with its
// own constructor; [NewEVAbsolutePriceScheduleEntryType] checks them.
type EVAbsolutePriceScheduleEntryTypeFields struct {
	// Duration is duration, integer, 1..1. Spec: "Required. The amount of
	// seconds of this entry."
	Duration Integer
	// EvPriceRule is evPriceRule, [EVPriceRuleType], 1..8 (section 2.46). Spec:
	// "Required. A set of pricing rules for energy costs."
	EvPriceRule []EVPriceRuleType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// EVAbsolutePriceScheduleEntryType is the OCPP 2.1 class
// EVAbsolutePriceScheduleEntryType: "(2.1) An entry in price schedule over
// time for which EV is willing to discharge."
//
// Fields: duration (integer, 1..1), evPriceRule ([EVPriceRuleType], 1..8) and
// customData ([CustomDataType], 0..1).
//
// The zero value EVAbsolutePriceScheduleEntryType{} is not valid.
//
// EVAbsolutePriceScheduleEntryType holds a list, so == does not compile for
// it. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.40
// EVAbsolutePriceScheduleEntryType.
type EVAbsolutePriceScheduleEntryType struct {
	duration    Integer
	evPriceRule []EVPriceRuleType
	customData  *CustomDataType
}

// NewEVAbsolutePriceScheduleEntryType creates a new
// [EVAbsolutePriceScheduleEntryType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - EvPriceRule has 1 to 8 items (section 2.40, cardinality 1..8). An empty
//     list wraps ErrEmptyValue; more items wrap ErrInvalidValue.
func NewEVAbsolutePriceScheduleEntryType(
	fields EVAbsolutePriceScheduleEntryTypeFields,
) (EVAbsolutePriceScheduleEntryType, error) {
	evAbsolutePriceScheduleEntry := EVAbsolutePriceScheduleEntryType{
		duration:    fields.Duration,
		evPriceRule: cloneList(fields.EvPriceRule),
		customData:  copyPointer(fields.CustomData),
	}

	err := evAbsolutePriceScheduleEntry.validate()
	if err != nil {
		return EVAbsolutePriceScheduleEntryType{}, err
	}

	return evAbsolutePriceScheduleEntry, nil
}

// Duration returns duration (section 2.40).
func (e EVAbsolutePriceScheduleEntryType) Duration() Integer {
	return e.duration
}

// EvPriceRule returns a copy of evPriceRule (section 2.40). A change to the
// returned slice does not change the [EVAbsolutePriceScheduleEntryType].
func (e EVAbsolutePriceScheduleEntryType) EvPriceRule() []EVPriceRuleType {
	return slices.Clone(e.evPriceRule)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (e EVAbsolutePriceScheduleEntryType) CustomData() *CustomDataType {
	return copyPointer(e.customData)
}

// String returns a text form of the [EVAbsolutePriceScheduleEntryType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name, and a list only by its length. For example:
//
//	EVAbsolutePriceScheduleEntryType{duration: 3600, evPriceRule: [2 items]}
//
// The format may change between releases; do not parse it.
func (e EVAbsolutePriceScheduleEntryType) String() string {
	text := newClassText("EVAbsolutePriceScheduleEntryType")
	text.add("duration", e.duration.String())
	text.list(evPriceRuleField, len(e.evPriceRule))
	addOptional(text, "customData", e.customData)

	return text.String()
}

// validate reports whether the [EVAbsolutePriceScheduleEntryType] meets the
// rules of section 2.40 and of the sections of its fields. It returns nil for
// every value from [NewEVAbsolutePriceScheduleEntryType]. validate never
// panics.
func (e EVAbsolutePriceScheduleEntryType) validate() error {
	return e.checkEvPriceRuleCount()
}

// checkEvPriceRuleCount reports whether evPriceRule has 1 to 8 items
// (cardinality 1..8).
func (e EVAbsolutePriceScheduleEntryType) checkEvPriceRuleCount() error {
	count := len(e.evPriceRule)
	if count == noLength {
		return emptyValue(
			evPriceRuleField,
			"EVPriceRuleType",
			evPriceRuleRule,
			evAbsolutePriceScheduleEntrySection,
		)
	}

	return maxItems(
		evPriceRuleField,
		"EVPriceRuleType",
		evPriceRuleRule,
		evAbsolutePriceScheduleEntrySection,
		count,
		evPriceRuleMax,
	)
}
