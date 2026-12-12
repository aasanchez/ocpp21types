package ocpp21types

import (
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*PriceLevelScheduleEntryType)(nil)

// priceLevelScheduleEntrySection is the section of Part 2 that defines
// PriceLevelScheduleEntryType.
const priceLevelScheduleEntrySection = "Datatypes 2.76"

// PriceLevelScheduleEntryTypeFields holds the validated fields of a
// [PriceLevelScheduleEntryType] (section 2.76). Build each field with its own
// constructor; [NewPriceLevelScheduleEntryType] checks them.
type PriceLevelScheduleEntryTypeFields struct {
	// Duration is duration, integer, 1..1. Spec: "Required. The amount of
	// seconds that define the duration of this given PriceLevelScheduleEntry."
	Duration Integer
	// PriceLevel is priceLevel, integer, 0 <= val, 1..1. Spec: "Required.
	// Defines the price level of this PriceLevelScheduleEntry (referring to
	// NumberOfPriceLevels). Small values for the PriceLevel represent a cheaper
	// PriceLevelScheduleEntry. Large values for the PriceLevel represent a more
	// expensive PriceLevelScheduleEntry."
	PriceLevel Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// PriceLevelScheduleEntryType is the OCPP 2.1 class
// PriceLevelScheduleEntryType: "Part of ISO 15118-20 price schedule."
//
// Fields: duration (integer, 1..1), priceLevel (integer, 0 <= val, 1..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value PriceLevelScheduleEntryType{} is valid.
//
// Do not compare two PriceLevelScheduleEntryType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.76
// PriceLevelScheduleEntryType.
type PriceLevelScheduleEntryType struct {
	duration   Integer
	priceLevel Integer
	customData *CustomDataType
}

// NewPriceLevelScheduleEntryType creates a new [PriceLevelScheduleEntryType]
// from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - PriceLevel is in the range "0 <= val" (section 2.76). A value out of the
//     range wraps [ErrInvalidValue].
func NewPriceLevelScheduleEntryType(
	fields PriceLevelScheduleEntryTypeFields,
) (PriceLevelScheduleEntryType, error) {
	priceLevelScheduleEntry := PriceLevelScheduleEntryType{
		duration:   fields.Duration,
		priceLevel: fields.PriceLevel,
		customData: copyPointer(fields.CustomData),
	}

	err := priceLevelScheduleEntry.validate()
	if err != nil {
		return PriceLevelScheduleEntryType{}, err
	}

	return priceLevelScheduleEntry, nil
}

// Duration returns duration (section 2.76).
func (p PriceLevelScheduleEntryType) Duration() Integer {
	return p.duration
}

// PriceLevel returns priceLevel (section 2.76).
func (p PriceLevelScheduleEntryType) PriceLevel() Integer {
	return p.priceLevel
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (p PriceLevelScheduleEntryType) CustomData() *CustomDataType {
	return copyPointer(p.customData)
}

// String returns a text form of the [PriceLevelScheduleEntryType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name. For example:
//
//	PriceLevelScheduleEntryType{duration: 3600, priceLevel: 2}
//
// The format may change between releases; do not parse it.
func (p PriceLevelScheduleEntryType) String() string {
	text := newClassText("PriceLevelScheduleEntryType")
	text.add("duration", p.duration.String())
	text.add("priceLevel", p.priceLevel.String())
	addOptional(text, "customData", p.customData)

	return text.String()
}

// validate reports whether the [PriceLevelScheduleEntryType] meets the rules
// of section 2.76 and of the sections of its fields. It returns nil for every
// value from [NewPriceLevelScheduleEntryType]. validate never panics.
func (p PriceLevelScheduleEntryType) validate() error {
	return integerRange(
		"priceLevel",
		nonNegativeType,
		nonNegativeRule,
		priceLevelScheduleEntrySection,
		&p.priceLevel,
		minNonNegative,
		math.MaxInt32,
	)
}
