package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*EVAbsolutePriceScheduleType)(nil)

const (
	// evAbsolutePriceScheduleSection is the section of Part 2 that defines
	// EVAbsolutePriceScheduleType.
	evAbsolutePriceScheduleSection = "Datatypes 2.41"
	// evAbsolutePriceScheduleEntriesRule is the description of
	// evAbsolutePriceScheduleEntries in section 2.41, with its cardinality.
	evAbsolutePriceScheduleEntriesRule = "Required. Schedule of prices for " +
		"which EV is willing to discharge. [cardinality 1..1024]"
	// evAbsolutePriceScheduleEntriesField is the spec name of the field
	// evAbsolutePriceScheduleEntries.
	evAbsolutePriceScheduleEntriesField = "evAbsolutePriceScheduleEntries"
	// evAbsolutePriceScheduleEntriesMax is the most items
	// evAbsolutePriceScheduleEntries can hold (cardinality 1..1024).
	evAbsolutePriceScheduleEntriesMax = 1024
)

// EVAbsolutePriceScheduleTypeFields holds the validated fields of an
// [EVAbsolutePriceScheduleType] (section 2.41). Build each field with its own
// constructor; [NewEVAbsolutePriceScheduleType] checks them.
type EVAbsolutePriceScheduleTypeFields struct {
	// TimeAnchor is timeAnchor, dateTime, 1..1. Spec: "Required. Starting point
	// in time of the EVEnergyOffer."
	TimeAnchor DateTime
	// Currency is currency, string[0..3], 1..1. Spec: "Required. Currency code
	// according to ISO 4217."
	Currency String3
	// PriceAlgorithm is priceAlgorithm, string[0..2000], 1..1. Spec: "Required.
	// ISO 15118-20 URN of price algorithm: Power, PeakPower, StackedEnergy."
	PriceAlgorithm String2000
	// EvAbsolutePriceScheduleEntries is evAbsolutePriceScheduleEntries,
	// [EVAbsolutePriceScheduleEntryType], 1..1024 (section 2.40). Spec:
	// "Required. Schedule of prices for which EV is willing to discharge."
	EvAbsolutePriceScheduleEntries []EVAbsolutePriceScheduleEntryType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// EVAbsolutePriceScheduleType is the OCPP 2.1 class
// EVAbsolutePriceScheduleType: "(2.1) Price schedule of EV energy offer."
//
// Fields: timeAnchor (dateTime, 1..1), currency (string[0..3], 1..1),
// priceAlgorithm (string[0..2000], 1..1), evAbsolutePriceScheduleEntries
// ([EVAbsolutePriceScheduleEntryType], 1..1024) and customData
// ([CustomDataType], 0..1).
//
// The zero value EVAbsolutePriceScheduleType{} is not valid.
//
// EVAbsolutePriceScheduleType holds a list, so == does not compile for it.
// Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.41
// EVAbsolutePriceScheduleType.
type EVAbsolutePriceScheduleType struct {
	timeAnchor                     DateTime
	currency                       String3
	priceAlgorithm                 String2000
	evAbsolutePriceScheduleEntries []EVAbsolutePriceScheduleEntryType
	customData                     *CustomDataType
}

// NewEVAbsolutePriceScheduleType creates a new [EVAbsolutePriceScheduleType]
// from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - EvAbsolutePriceScheduleEntries has 1 to 1024 items (section 2.41,
//     cardinality 1..1024). An empty list wraps ErrEmptyValue; more items wrap
//     ErrInvalidValue.
//   - Each item of EvAbsolutePriceScheduleEntries meets the rules of
//     [EVAbsolutePriceScheduleEntryType] (section 2.40). The Field of each
//     error starts with "evAbsolutePriceScheduleEntries[i].".
func NewEVAbsolutePriceScheduleType(
	fields EVAbsolutePriceScheduleTypeFields,
) (EVAbsolutePriceScheduleType, error) {
	evAbsolutePriceSchedule := EVAbsolutePriceScheduleType{
		timeAnchor:     fields.TimeAnchor,
		currency:       fields.Currency,
		priceAlgorithm: fields.PriceAlgorithm,
		evAbsolutePriceScheduleEntries: cloneList(
			fields.EvAbsolutePriceScheduleEntries,
		),
		customData: copyPointer(fields.CustomData),
	}

	err := evAbsolutePriceSchedule.validate()
	if err != nil {
		return EVAbsolutePriceScheduleType{}, err
	}

	return evAbsolutePriceSchedule, nil
}

// TimeAnchor returns timeAnchor (section 2.41).
func (e EVAbsolutePriceScheduleType) TimeAnchor() DateTime {
	return e.timeAnchor
}

// Currency returns currency (section 2.41).
func (e EVAbsolutePriceScheduleType) Currency() String3 {
	return e.currency
}

// PriceAlgorithm returns priceAlgorithm (section 2.41).
func (e EVAbsolutePriceScheduleType) PriceAlgorithm() String2000 {
	return e.priceAlgorithm
}

// EvAbsolutePriceScheduleEntries returns a copy of
// evAbsolutePriceScheduleEntries (section 2.41). A change to the returned
// slice does not change the [EVAbsolutePriceScheduleType].
func (e EVAbsolutePriceScheduleType) EvAbsolutePriceScheduleEntries() []EVAbsolutePriceScheduleEntryType {
	return slices.Clone(e.evAbsolutePriceScheduleEntries)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (e EVAbsolutePriceScheduleType) CustomData() *CustomDataType {
	return copyPointer(e.customData)
}

// String returns a text form of the [EVAbsolutePriceScheduleType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name, and a list only by its length. For example:
//
//	EVAbsolutePriceScheduleType{timeAnchor: 2026-01-02T03:04:05Z,
//		currency: EUR, priceAlgorithm: urn:example:price-algorithm,
//		evAbsolutePriceScheduleEntries: [1 item]}
//
// The format may change between releases; do not parse it.
func (e EVAbsolutePriceScheduleType) String() string {
	text := newClassText("EVAbsolutePriceScheduleType")
	text.add("timeAnchor", e.timeAnchor.String())
	text.add("currency", e.currency.String())
	text.add("priceAlgorithm", e.priceAlgorithm.String())
	text.list(
		evAbsolutePriceScheduleEntriesField,
		len(e.evAbsolutePriceScheduleEntries),
	)
	addOptional(text, "customData", e.customData)

	return text.String()
}

// validate reports whether the [EVAbsolutePriceScheduleType] meets the rules
// of section 2.41 and of the sections of its fields. It returns nil for every
// value from [NewEVAbsolutePriceScheduleType]. validate never panics.
func (e EVAbsolutePriceScheduleType) validate() error {
	return errors.Join(
		e.checkEvAbsolutePriceScheduleEntriesCount(),
		classItems(
			evAbsolutePriceScheduleEntriesField,
			e.evAbsolutePriceScheduleEntries,
		),
	)
}

// checkEvAbsolutePriceScheduleEntriesCount reports whether
// evAbsolutePriceScheduleEntries has 1 to 1024 items (cardinality 1..1024).
func (e EVAbsolutePriceScheduleType) checkEvAbsolutePriceScheduleEntriesCount() error {
	count := len(e.evAbsolutePriceScheduleEntries)
	if count == noLength {
		return emptyValue(
			evAbsolutePriceScheduleEntriesField,
			"EVAbsolutePriceScheduleEntryType",
			evAbsolutePriceScheduleEntriesRule,
			evAbsolutePriceScheduleSection,
		)
	}

	return maxItems(
		evAbsolutePriceScheduleEntriesField,
		"EVAbsolutePriceScheduleEntryType",
		evAbsolutePriceScheduleEntriesRule,
		evAbsolutePriceScheduleSection,
		count,
		evAbsolutePriceScheduleEntriesMax,
	)
}
