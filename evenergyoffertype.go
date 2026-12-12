package ocpp21types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*EVEnergyOfferType)(nil)

// EVEnergyOfferTypeFields holds the validated fields of an [EVEnergyOfferType]
// (section 2.42). Build each field with its own constructor;
// [NewEVEnergyOfferType] checks them.
type EVEnergyOfferTypeFields struct {
	// EvPowerSchedule is evPowerSchedule, [EVPowerScheduleType], 1..1 (section
	// 2.45). Spec: "Required. Power schedule offered for discharging."
	EvPowerSchedule EVPowerScheduleType
	// EvAbsolutePriceSchedule is evAbsolutePriceSchedule,
	// [EVAbsolutePriceScheduleType], 0..1 (section 2.41). Spec: "Optional.
	// Price schedule for which EV is willing to discharge." Set it to nil to
	// leave the field absent.
	EvAbsolutePriceSchedule *EVAbsolutePriceScheduleType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// EVEnergyOfferType is the OCPP 2.1 class EVEnergyOfferType: "(2.1) A schedule
// of the energy amount over time that EV is willing to discharge. A negative
// value indicates the willingness to discharge under specific conditions, a
// positive value indicates that the EV currently is not able to offer energy
// to discharge."
//
// Fields: evPowerSchedule ([EVPowerScheduleType], 1..1),
// evAbsolutePriceSchedule ([EVAbsolutePriceScheduleType], 0..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value EVEnergyOfferType{} is not valid.
//
// Do not compare two EVEnergyOfferType values with ==: each optional field is
// a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.42 EVEnergyOfferType.
type EVEnergyOfferType struct {
	evPowerSchedule         EVPowerScheduleType
	evAbsolutePriceSchedule *EVAbsolutePriceScheduleType
	customData              *CustomDataType
}

// NewEVEnergyOfferType creates a new [EVEnergyOfferType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - EvPowerSchedule meets the rules of [EVPowerScheduleType] (section 2.45).
//     The Field of its error starts with "evPowerSchedule.".
//   - EvAbsolutePriceSchedule, when set, meets the rules of
//     [EVAbsolutePriceScheduleType] (section 2.41). The Field of its error
//     starts with "evAbsolutePriceSchedule.".
func NewEVEnergyOfferType(
	fields EVEnergyOfferTypeFields,
) (EVEnergyOfferType, error) {
	evEnergyOffer := EVEnergyOfferType{
		evPowerSchedule:         fields.EvPowerSchedule,
		evAbsolutePriceSchedule: copyPointer(fields.EvAbsolutePriceSchedule),
		customData:              copyPointer(fields.CustomData),
	}

	err := evEnergyOffer.validate()
	if err != nil {
		return EVEnergyOfferType{}, err
	}

	return evEnergyOffer, nil
}

// EvPowerSchedule returns evPowerSchedule (section 2.42).
func (e EVEnergyOfferType) EvPowerSchedule() EVPowerScheduleType {
	return e.evPowerSchedule
}

// EvAbsolutePriceSchedule returns a copy of evAbsolutePriceSchedule (section
// 2.42), or nil if the field is absent.
func (e EVEnergyOfferType) EvAbsolutePriceSchedule() *EVAbsolutePriceScheduleType {
	return copyPointer(e.evAbsolutePriceSchedule)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (e EVEnergyOfferType) CustomData() *CustomDataType {
	return copyPointer(e.customData)
}

// String returns a text form of the [EVEnergyOfferType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	EVEnergyOfferType{evPowerSchedule: EVPowerScheduleType{
//		timeAnchor: 2026-01-02T03:04:05Z, evPowerScheduleEntries: [2 items]}}
//
// The format may change between releases; do not parse it.
func (e EVEnergyOfferType) String() string {
	text := newClassText("EVEnergyOfferType")
	text.add("evPowerSchedule", e.evPowerSchedule.String())
	addOptional(text, "evAbsolutePriceSchedule", e.evAbsolutePriceSchedule)
	addOptional(text, "customData", e.customData)

	return text.String()
}

// validate reports whether the [EVEnergyOfferType] meets the rules of section
// 2.42 and of the sections of its fields. It returns nil for every value from
// [NewEVEnergyOfferType]. validate never panics.
func (e EVEnergyOfferType) validate() error {
	return errors.Join(
		inField("evPowerSchedule", e.evPowerSchedule.validate()),
		optionalClass("evAbsolutePriceSchedule", e.evAbsolutePriceSchedule),
	)
}
