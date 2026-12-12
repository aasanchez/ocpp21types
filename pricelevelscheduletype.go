package ocpp21types

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*PriceLevelScheduleType)(nil)

const (
	// priceLevelScheduleSection is the section of Part 2 that defines
	// PriceLevelScheduleType.
	priceLevelScheduleSection = "Datatypes 2.77"
	// priceLevelScheduleEntriesRule is the description of
	// priceLevelScheduleEntries in section 2.77, with its cardinality.
	priceLevelScheduleEntriesRule = "Required. List of entries of the " +
		"schedule. [cardinality 1..100]"
	// priceLevelScheduleEntriesField is the spec name of the field
	// priceLevelScheduleEntries.
	priceLevelScheduleEntriesField = "priceLevelScheduleEntries"
	// priceLevelScheduleEntriesMax is the most items priceLevelScheduleEntries
	// can hold (cardinality 1..100).
	priceLevelScheduleEntriesMax = 100
)

// PriceLevelScheduleTypeFields holds the validated fields of a
// [PriceLevelScheduleType] (section 2.77). Build each field with its own
// constructor; [NewPriceLevelScheduleType] checks them.
type PriceLevelScheduleTypeFields struct {
	// TimeAnchor is timeAnchor, dateTime, 1..1. Spec: "Required. Starting point
	// of this price schedule."
	TimeAnchor DateTime
	// PriceScheduleId is priceScheduleId, integer, 0 <= val, 1..1. Spec:
	// "Required. Unique ID of this price schedule."
	PriceScheduleId Integer
	// PriceScheduleDescription is priceScheduleDescription, string[0..32],
	// 0..1. Spec: "Optional. Description of the price schedule." Set it to nil
	// to leave the field absent.
	PriceScheduleDescription *String32
	// NumberOfPriceLevels is numberOfPriceLevels, integer, 0 <= val, 1..1.
	// Spec: "Required. Defines the overall number of distinct price level
	// elements used across all PriceLevelSchedules."
	NumberOfPriceLevels Integer
	// PriceLevelScheduleEntries is priceLevelScheduleEntries,
	// [PriceLevelScheduleEntryType], 1..100 (section 2.76). Spec: "Required.
	// List of entries of the schedule."
	PriceLevelScheduleEntries []PriceLevelScheduleEntryType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// PriceLevelScheduleType is the OCPP 2.1 class PriceLevelScheduleType: "The
// PriceLevelScheduleType is modeled after the same type that is defined in ISO
// 15118-20, such that if it is supplied by an EMSP as a signed EXI message,
// the conversion from EXI to JSON (in OCPP) and back to EXI (for ISO 15118-20)
// does not change the digest and therefore does not invalidate the signature."
//
// Fields: timeAnchor (dateTime, 1..1), priceScheduleId (integer, 0 <= val,
// 1..1), priceScheduleDescription (string[0..32], 0..1), numberOfPriceLevels
// (integer, 0 <= val, 1..1), priceLevelScheduleEntries
// ([PriceLevelScheduleEntryType], 1..100) and customData ([CustomDataType],
// 0..1).
//
// The zero value PriceLevelScheduleType{} is not valid.
//
// PriceLevelScheduleType holds a list, so == does not compile for it. Compare
// the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.77
// PriceLevelScheduleType.
type PriceLevelScheduleType struct {
	timeAnchor                DateTime
	priceScheduleId           Integer
	priceScheduleDescription  *String32
	numberOfPriceLevels       Integer
	priceLevelScheduleEntries []PriceLevelScheduleEntryType
	customData                *CustomDataType
}

// NewPriceLevelScheduleType creates a new [PriceLevelScheduleType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - PriceScheduleId is in the range "0 <= val" (section 2.77). A value out
//     of the range wraps [ErrInvalidValue].
//   - NumberOfPriceLevels is in the range "0 <= val" (section 2.77). A value
//     out of the range wraps [ErrInvalidValue].
//   - PriceLevelScheduleEntries has 1 to 100 items (section 2.77, cardinality
//     1..100). An empty list wraps ErrEmptyValue; more items wrap
//     ErrInvalidValue.
//   - Each item of PriceLevelScheduleEntries meets the rules of
//     [PriceLevelScheduleEntryType] (section 2.76). The Field of each error
//     starts with "priceLevelScheduleEntries[i].".
func NewPriceLevelScheduleType(
	fields PriceLevelScheduleTypeFields,
) (PriceLevelScheduleType, error) {
	priceLevelSchedule := PriceLevelScheduleType{
		timeAnchor:                fields.TimeAnchor,
		priceScheduleId:           fields.PriceScheduleId,
		priceScheduleDescription:  copyPointer(fields.PriceScheduleDescription),
		numberOfPriceLevels:       fields.NumberOfPriceLevels,
		priceLevelScheduleEntries: cloneList(fields.PriceLevelScheduleEntries),
		customData:                copyPointer(fields.CustomData),
	}

	err := priceLevelSchedule.validate()
	if err != nil {
		return PriceLevelScheduleType{}, err
	}

	return priceLevelSchedule, nil
}

// TimeAnchor returns timeAnchor (section 2.77).
func (p PriceLevelScheduleType) TimeAnchor() DateTime {
	return p.timeAnchor
}

// PriceScheduleId returns priceScheduleId (section 2.77).
func (p PriceLevelScheduleType) PriceScheduleId() Integer {
	return p.priceScheduleId
}

// PriceScheduleDescription returns a copy of priceScheduleDescription (section
// 2.77), or nil if the field is absent.
func (p PriceLevelScheduleType) PriceScheduleDescription() *String32 {
	return copyPointer(p.priceScheduleDescription)
}

// NumberOfPriceLevels returns numberOfPriceLevels (section 2.77).
func (p PriceLevelScheduleType) NumberOfPriceLevels() Integer {
	return p.numberOfPriceLevels
}

// PriceLevelScheduleEntries returns a copy of priceLevelScheduleEntries
// (section 2.77). A change to the returned slice does not change the
// [PriceLevelScheduleType].
func (p PriceLevelScheduleType) PriceLevelScheduleEntries() []PriceLevelScheduleEntryType {
	return slices.Clone(p.priceLevelScheduleEntries)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (p PriceLevelScheduleType) CustomData() *CustomDataType {
	return copyPointer(p.customData)
}

// String returns a text form of the [PriceLevelScheduleType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	PriceLevelScheduleType{timeAnchor: 2026-01-02T03:04:05Z,
//		priceScheduleId: 1, numberOfPriceLevels: 3,
//		priceLevelScheduleEntries: [4 items]}
//
// The format may change between releases; do not parse it.
func (p PriceLevelScheduleType) String() string {
	text := newClassText("PriceLevelScheduleType")
	text.add("timeAnchor", p.timeAnchor.String())
	text.add("priceScheduleId", p.priceScheduleId.String())
	addOptional(text, "priceScheduleDescription", p.priceScheduleDescription)
	text.add("numberOfPriceLevels", p.numberOfPriceLevels.String())
	text.list(priceLevelScheduleEntriesField, len(p.priceLevelScheduleEntries))
	addOptional(text, "customData", p.customData)

	return text.String()
}

// validate reports whether the [PriceLevelScheduleType] meets the rules of
// section 2.77 and of the sections of its fields. It returns nil for every
// value from [NewPriceLevelScheduleType]. validate never panics.
func (p PriceLevelScheduleType) validate() error {
	return errors.Join(
		integerRange(
			"priceScheduleId",
			nonNegativeType,
			nonNegativeRule,
			priceLevelScheduleSection,
			&p.priceScheduleId,
			minNonNegative,
			math.MaxInt32,
		),
		integerRange(
			"numberOfPriceLevels",
			nonNegativeType,
			nonNegativeRule,
			priceLevelScheduleSection,
			&p.numberOfPriceLevels,
			minNonNegative,
			math.MaxInt32,
		),
		p.checkPriceLevelScheduleEntriesCount(),
		classItems(priceLevelScheduleEntriesField, p.priceLevelScheduleEntries),
	)
}

// checkPriceLevelScheduleEntriesCount reports whether
// priceLevelScheduleEntries has 1 to 100 items (cardinality 1..100).
func (p PriceLevelScheduleType) checkPriceLevelScheduleEntriesCount() error {
	count := len(p.priceLevelScheduleEntries)
	if count == noLength {
		return emptyValue(
			priceLevelScheduleEntriesField,
			"PriceLevelScheduleEntryType",
			priceLevelScheduleEntriesRule,
			priceLevelScheduleSection,
		)
	}

	return maxItems(
		priceLevelScheduleEntriesField,
		"PriceLevelScheduleEntryType",
		priceLevelScheduleEntriesRule,
		priceLevelScheduleSection,
		count,
		priceLevelScheduleEntriesMax,
	)
}
