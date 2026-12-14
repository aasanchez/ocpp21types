package ocpp21types

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*SalesTariffEntryType)(nil)

const (
	// salesTariffEntrySection is the section of Part 2 that defines
	// SalesTariffEntryType.
	salesTariffEntrySection = "Datatypes 2.85"
	// consumptionCostRule is the description of consumptionCost in section
	// 2.85, with its cardinality.
	consumptionCostRule = "Optional. Defines additional means for further " +
		"relative price information and/or alternative costs. " +
		"[cardinality 0..3]"
	// consumptionCostField is the spec name of the field consumptionCost.
	consumptionCostField = "consumptionCost"
	// consumptionCostMax is the most items consumptionCost can hold
	// (cardinality 0..3).
	consumptionCostMax = 3
)

// SalesTariffEntryTypeFields holds the validated fields of a
// [SalesTariffEntryType] (section 2.85). Build each field with its own
// constructor; [NewSalesTariffEntryType] checks them.
type SalesTariffEntryTypeFields struct {
	// EPriceLevel is ePriceLevel, integer, 0 <= val, 0..1. Spec: "Optional.
	// Defines the price level of this SalesTariffEntry (referring to
	// NumEPriceLevels). Small values for the EPriceLevel represent a cheaper
	// TariffEntry. Large values for the EPriceLevel represent a more expensive
	// TariffEntry." Set it to nil to leave the field absent.
	EPriceLevel *Integer
	// RelativeTimeInterval is relativeTimeInterval, [RelativeTimeIntervalType],
	// 1..1 (section 2.83). Spec: "Required. Defines the time interval the
	// SalesTariffEntry is valid for, based upon relative times."
	RelativeTimeInterval RelativeTimeIntervalType
	// ConsumptionCost is consumptionCost, [ConsumptionCostType], 0..3 (section
	// 2.29). Spec: "Optional. Defines additional means for further relative
	// price information and/or alternative costs." Set it to nil to leave the
	// field absent; an empty list also leaves it absent.
	ConsumptionCost []ConsumptionCostType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SalesTariffEntryType is the OCPP 2.1 class SalesTariffEntryType. Section
// 2.85 gives it no description.
//
// Fields: ePriceLevel (integer, 0 <= val, 0..1), relativeTimeInterval
// ([RelativeTimeIntervalType], 1..1), consumptionCost ([ConsumptionCostType],
// 0..3) and customData ([CustomDataType], 0..1).
//
// The zero value SalesTariffEntryType{} is valid.
//
// SalesTariffEntryType holds a list, so == does not compile for it. Compare
// the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.85
// SalesTariffEntryType.
type SalesTariffEntryType struct {
	ePriceLevel          *Integer
	relativeTimeInterval RelativeTimeIntervalType
	consumptionCost      []ConsumptionCostType
	customData           *CustomDataType
}

// NewSalesTariffEntryType creates a new [SalesTariffEntryType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - EPriceLevel, when set, is in the range "0 <= val" (section 2.85). A
//     value out of the range wraps [ErrInvalidValue].
//   - ConsumptionCost has at most 3 items (section 2.85, cardinality 0..3).
//     More items wrap ErrInvalidValue.
//   - Each item of ConsumptionCost meets the rules of [ConsumptionCostType]
//     (section 2.29). The Field of each error starts with
//     "consumptionCost[i].".
func NewSalesTariffEntryType(
	fields SalesTariffEntryTypeFields,
) (SalesTariffEntryType, error) {
	salesTariffEntry := SalesTariffEntryType{
		ePriceLevel:          copyPointer(fields.EPriceLevel),
		relativeTimeInterval: fields.RelativeTimeInterval,
		consumptionCost:      cloneList(fields.ConsumptionCost),
		customData:           copyPointer(fields.CustomData),
	}

	err := salesTariffEntry.validate()
	if err != nil {
		return SalesTariffEntryType{}, err
	}

	return salesTariffEntry, nil
}

// EPriceLevel returns a copy of ePriceLevel (section 2.85), or nil if the
// field is absent.
func (s SalesTariffEntryType) EPriceLevel() *Integer {
	return copyPointer(s.ePriceLevel)
}

// RelativeTimeInterval returns relativeTimeInterval (section 2.85).
func (s SalesTariffEntryType) RelativeTimeInterval() RelativeTimeIntervalType {
	return s.relativeTimeInterval
}

// ConsumptionCost returns a copy of consumptionCost (section 2.85), or nil if
// the field is absent. A change to the returned slice does not change the
// [SalesTariffEntryType].
func (s SalesTariffEntryType) ConsumptionCost() []ConsumptionCostType {
	return slices.Clone(s.consumptionCost)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SalesTariffEntryType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SalesTariffEntryType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	SalesTariffEntryType{ePriceLevel: 1,
//		relativeTimeInterval: RelativeTimeIntervalType{start: 0,
//			duration: 3600}}
//
// The format may change between releases; do not parse it.
func (s SalesTariffEntryType) String() string {
	text := newClassText("SalesTariffEntryType")
	addOptional(text, "ePriceLevel", s.ePriceLevel)
	text.add("relativeTimeInterval", s.relativeTimeInterval.String())
	text.list(consumptionCostField, len(s.consumptionCost))
	addOptional(text, "customData", s.customData)

	return text.String()
}

// validate reports whether the [SalesTariffEntryType] meets the rules of
// section 2.85 and of the sections of its fields. It returns nil for every
// value from [NewSalesTariffEntryType]. validate never panics.
func (s SalesTariffEntryType) validate() error {
	return errors.Join(
		integerRange(
			"ePriceLevel",
			nonNegativeType,
			nonNegativeRule,
			salesTariffEntrySection,
			s.ePriceLevel,
			minNonNegative,
			math.MaxInt32,
		),
		maxItems(
			consumptionCostField,
			"ConsumptionCostType",
			consumptionCostRule,
			salesTariffEntrySection,
			len(s.consumptionCost),
			consumptionCostMax,
		),
		classItems(consumptionCostField, s.consumptionCost),
	)
}
