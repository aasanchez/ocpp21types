//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import (
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*EVPowerScheduleType)(nil)

const (
	// evPowerScheduleSection is the section of Part 2 that defines
	// EVPowerScheduleType.
	evPowerScheduleSection = "Datatypes 2.45"
	// evPowerScheduleEntriesRule is the description of evPowerScheduleEntries
	// in section 2.45, with its cardinality.
	evPowerScheduleEntriesRule = "Required. List of EVPowerScheduleEntries." +
		" [cardinality 1..1024]"
	// evPowerScheduleEntriesField is the spec name of the field
	// evPowerScheduleEntries.
	evPowerScheduleEntriesField = "evPowerScheduleEntries"
	// evPowerScheduleEntriesMax is the most items evPowerScheduleEntries can
	// hold (cardinality 1..1024).
	evPowerScheduleEntriesMax = 1024
)

// EVPowerScheduleTypeFields holds the validated fields of an
// [EVPowerScheduleType] (section 2.45). Build each field with its own
// constructor; [NewEVPowerScheduleType] checks them.
type EVPowerScheduleTypeFields struct {
	// TimeAnchor is timeAnchor, dateTime, 1..1. Spec: "Required. The time that
	// defines the starting point for the EVEnergyOffer."
	TimeAnchor DateTime
	// EvPowerScheduleEntries is evPowerScheduleEntries,
	// [EVPowerScheduleEntryType], 1..1024 (section 2.44). Spec: "Required. List
	// of EVPowerScheduleEntries."
	EvPowerScheduleEntries []EVPowerScheduleEntryType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// EVPowerScheduleType is the OCPP 2.1 class EVPowerScheduleType: "(2.1)
// Schedule of EV energy offer."
//
// Fields: timeAnchor (dateTime, 1..1), evPowerScheduleEntries
// ([EVPowerScheduleEntryType], 1..1024) and customData ([CustomDataType],
// 0..1).
//
// The zero value EVPowerScheduleType{} is not valid.
//
// EVPowerScheduleType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.45
// EVPowerScheduleType.
type EVPowerScheduleType struct {
	timeAnchor             DateTime
	evPowerScheduleEntries []EVPowerScheduleEntryType
	customData             *CustomDataType
}

// NewEVPowerScheduleType creates a new [EVPowerScheduleType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - EvPowerScheduleEntries has 1 to 1024 items (section 2.45, cardinality
//     1..1024). An empty list wraps ErrEmptyValue; more items wrap
//     ErrInvalidValue.
func NewEVPowerScheduleType(
	fields EVPowerScheduleTypeFields,
) (EVPowerScheduleType, error) {
	evPowerSchedule := EVPowerScheduleType{
		timeAnchor:             fields.TimeAnchor,
		evPowerScheduleEntries: cloneList(fields.EvPowerScheduleEntries),
		customData:             copyPointer(fields.CustomData),
	}

	err := evPowerSchedule.validate()
	if err != nil {
		return EVPowerScheduleType{}, err
	}

	return evPowerSchedule, nil
}

// TimeAnchor returns timeAnchor (section 2.45).
func (e EVPowerScheduleType) TimeAnchor() DateTime {
	return e.timeAnchor
}

// EvPowerScheduleEntries returns a copy of evPowerScheduleEntries (section
// 2.45). A change to the returned slice does not change the
// [EVPowerScheduleType].
func (e EVPowerScheduleType) EvPowerScheduleEntries() []EVPowerScheduleEntryType {
	return slices.Clone(e.evPowerScheduleEntries)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (e EVPowerScheduleType) CustomData() *CustomDataType {
	return copyPointer(e.customData)
}

// String returns a text form of the [EVPowerScheduleType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	EVPowerScheduleType{timeAnchor: 2026-01-02T03:04:05Z,
//		evPowerScheduleEntries: [2 items]}
//
// The format may change between releases; do not parse it.
func (e EVPowerScheduleType) String() string {
	text := newClassText("EVPowerScheduleType")
	text.add("timeAnchor", e.timeAnchor.String())
	text.list(evPowerScheduleEntriesField, len(e.evPowerScheduleEntries))
	addOptional(text, "customData", e.customData)

	return text.String()
}

// validate reports whether the [EVPowerScheduleType] meets the rules of
// section 2.45 and of the sections of its fields. It returns nil for every
// value from [NewEVPowerScheduleType]. validate never panics.
func (e EVPowerScheduleType) validate() error {
	return e.checkEvPowerScheduleEntriesCount()
}

// checkEvPowerScheduleEntriesCount reports whether evPowerScheduleEntries has
// 1 to 1024 items (cardinality 1..1024).
func (e EVPowerScheduleType) checkEvPowerScheduleEntriesCount() error {
	count := len(e.evPowerScheduleEntries)
	if count == noLength {
		return emptyValue(
			evPowerScheduleEntriesField,
			"EVPowerScheduleEntryType",
			evPowerScheduleEntriesRule,
			evPowerScheduleSection,
		)
	}

	return maxItems(
		evPowerScheduleEntriesField,
		"EVPowerScheduleEntryType",
		evPowerScheduleEntriesRule,
		evPowerScheduleSection,
		count,
		evPowerScheduleEntriesMax,
	)
}
