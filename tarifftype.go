package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TariffType)(nil)

const (
	// tariffSection is the section of Part 2 that defines TariffType.
	tariffSection = "Datatypes 2.104"
	// descriptionRule is the description of description in section 2.104, with
	// its cardinality.
	descriptionRule = "Optional. List of multi-language tariff information " +
		"texts to be shown to the user. [cardinality 0..10]"
	// descriptionField is the spec name of the field description.
	descriptionField = "description"
	// descriptionMax is the most items description can hold (cardinality
	// 0..10).
	descriptionMax = 10
)

// TariffTypeFields holds the validated fields of a [TariffType] (section
// 2.104). Build each field with its own constructor; [NewTariffType] checks
// them.
type TariffTypeFields struct {
	// TariffId is tariffId, string[0..60], 1..1. Spec: "Required. Unique id of
	// tariff"
	TariffId String60
	// Currency is currency, string[0..3], 1..1. Spec: "Required. Currency code
	// according to ISO 4217"
	Currency String3
	// ValidFrom is validFrom, dateTime, 0..1. Spec: "Optional. Time when this
	// tariff becomes active. When absent, it is immediately active." Set it to
	// nil to leave the field absent.
	ValidFrom *DateTime
	// Description is description, [MessageContentType], 0..10 (section 2.66).
	// Spec: "Optional. List of multi-language tariff information texts to be
	// shown to the user." Set it to nil to leave the field absent; an empty
	// list also leaves it absent.
	Description []MessageContentType
	// Energy is energy, [TariffEnergyType], 0..1 (section 2.99). Spec:
	// "Optional. Energy tariff" Set it to nil to leave the field absent.
	Energy *TariffEnergyType
	// ChargingTime is chargingTime, [TariffTimeType], 0..1 (section 2.103).
	// Spec: "Optional. Charging time tariff" Set it to nil to leave the field
	// absent.
	ChargingTime *TariffTimeType
	// IdleTime is idleTime, [TariffTimeType], 0..1 (section 2.103). Spec:
	// "Optional. Idle time tariff" Set it to nil to leave the field absent.
	IdleTime *TariffTimeType
	// FixedFee is fixedFee, [TariffFixedType], 0..1 (section 2.101). Spec:
	// "Optional. Fixed fee tariff" Set it to nil to leave the field absent.
	FixedFee *TariffFixedType
	// MinCost is minCost, [PriceType], 0..1 (section 2.80). Spec: "Optional.
	// The minimal cost for a transaction with this tariff including and
	// excluding taxes. Minimum can be including tax or excluding tax, or both."
	// Set it to nil to leave the field absent.
	MinCost *PriceType
	// MaxCost is maxCost, [PriceType], 0..1 (section 2.80). Spec: "Optional.
	// The maximum cost for a transaction with this tariff. Maximum can be
	// including tax or excluding tax, or both." Set it to nil to leave the
	// field absent.
	MaxCost *PriceType
	// ReservationTime is reservationTime, [TariffTimeType], 0..1 (section
	// 2.103). Spec: "Optional. Reservation time tariff" Set it to nil to leave
	// the field absent.
	ReservationTime *TariffTimeType
	// ReservationFixed is reservationFixed, [TariffFixedType], 0..1 (section
	// 2.101). Spec: "Optional. Fixed fee for a reservation" Set it to nil to
	// leave the field absent.
	ReservationFixed *TariffFixedType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TariffType is the OCPP 2.1 class TariffType: "A tariff is described by
// fields with prices for: energy, charging time, idle time, fixed fee,
// reservation time, reservation fixed fee. Each of these fields may have
// (optional) conditions that specify when a price is applicable. The
// description contains a human-readable explanation of the tariff to be shown
// to the user. The other fields are parameters that define the tariff. These
// are used by the charging station to calculate the price."
//
// Fields: tariffId (string[0..60], 1..1), currency (string[0..3], 1..1),
// validFrom (dateTime, 0..1), description ([MessageContentType], 0..10),
// energy ([TariffEnergyType], 0..1), chargingTime ([TariffTimeType], 0..1),
// idleTime ([TariffTimeType], 0..1), fixedFee ([TariffFixedType], 0..1),
// minCost ([PriceType], 0..1), maxCost ([PriceType], 0..1), reservationTime
// ([TariffTimeType], 0..1), reservationFixed ([TariffFixedType], 0..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value TariffType{} is valid.
//
// TariffType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.104 TariffType.
type TariffType struct {
	tariffId         String60
	currency         String3
	validFrom        *DateTime
	description      []MessageContentType
	energy           *TariffEnergyType
	chargingTime     *TariffTimeType
	idleTime         *TariffTimeType
	fixedFee         *TariffFixedType
	minCost          *PriceType
	maxCost          *PriceType
	reservationTime  *TariffTimeType
	reservationFixed *TariffFixedType
	customData       *CustomDataType
}

// NewTariffType creates a new [TariffType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Description has at most 10 items (section 2.104, cardinality 0..10).
//     More items wrap ErrInvalidValue.
//   - Each item of Description meets the rules of [MessageContentType]
//     (section 2.66). The Field of each error starts with "description[i].".
//   - Energy, when set, meets the rules of [TariffEnergyType] (section 2.99).
//     The Field of its error starts with "energy.".
//   - ChargingTime, when set, meets the rules of [TariffTimeType] (section
//     2.103). The Field of its error starts with "chargingTime.".
//   - IdleTime, when set, meets the rules of [TariffTimeType] (section 2.103).
//     The Field of its error starts with "idleTime.".
//   - FixedFee, when set, meets the rules of [TariffFixedType] (section
//     2.101). The Field of its error starts with "fixedFee.".
//   - MinCost, when set, meets the rules of [PriceType] (section 2.80). The
//     Field of its error starts with "minCost.".
//   - MaxCost, when set, meets the rules of [PriceType] (section 2.80). The
//     Field of its error starts with "maxCost.".
//   - ReservationTime, when set, meets the rules of [TariffTimeType] (section
//     2.103). The Field of its error starts with "reservationTime.".
//   - ReservationFixed, when set, meets the rules of [TariffFixedType]
//     (section 2.101). The Field of its error starts with "reservationFixed.".
func NewTariffType(
	fields TariffTypeFields,
) (TariffType, error) {
	tariff := TariffType{
		tariffId:         fields.TariffId,
		currency:         fields.Currency,
		validFrom:        copyPointer(fields.ValidFrom),
		description:      cloneList(fields.Description),
		energy:           copyPointer(fields.Energy),
		chargingTime:     copyPointer(fields.ChargingTime),
		idleTime:         copyPointer(fields.IdleTime),
		fixedFee:         copyPointer(fields.FixedFee),
		minCost:          copyPointer(fields.MinCost),
		maxCost:          copyPointer(fields.MaxCost),
		reservationTime:  copyPointer(fields.ReservationTime),
		reservationFixed: copyPointer(fields.ReservationFixed),
		customData:       copyPointer(fields.CustomData),
	}

	err := tariff.validate()
	if err != nil {
		return TariffType{}, err
	}

	return tariff, nil
}

// TariffId returns tariffId (section 2.104).
func (t TariffType) TariffId() String60 {
	return t.tariffId
}

// Currency returns currency (section 2.104).
func (t TariffType) Currency() String3 {
	return t.currency
}

// ValidFrom returns a copy of validFrom (section 2.104), or nil if the field
// is absent.
func (t TariffType) ValidFrom() *DateTime {
	return copyPointer(t.validFrom)
}

// Description returns a copy of description (section 2.104), or nil if the
// field is absent. A change to the returned slice does not change the
// [TariffType].
func (t TariffType) Description() []MessageContentType {
	return slices.Clone(t.description)
}

// Energy returns a copy of energy (section 2.104), or nil if the field is
// absent.
func (t TariffType) Energy() *TariffEnergyType {
	return copyPointer(t.energy)
}

// ChargingTime returns a copy of chargingTime (section 2.104), or nil if the
// field is absent.
func (t TariffType) ChargingTime() *TariffTimeType {
	return copyPointer(t.chargingTime)
}

// IdleTime returns a copy of idleTime (section 2.104), or nil if the field is
// absent.
func (t TariffType) IdleTime() *TariffTimeType {
	return copyPointer(t.idleTime)
}

// FixedFee returns a copy of fixedFee (section 2.104), or nil if the field is
// absent.
func (t TariffType) FixedFee() *TariffFixedType {
	return copyPointer(t.fixedFee)
}

// MinCost returns a copy of minCost (section 2.104), or nil if the field is
// absent.
func (t TariffType) MinCost() *PriceType {
	return copyPointer(t.minCost)
}

// MaxCost returns a copy of maxCost (section 2.104), or nil if the field is
// absent.
func (t TariffType) MaxCost() *PriceType {
	return copyPointer(t.maxCost)
}

// ReservationTime returns a copy of reservationTime (section 2.104), or nil if
// the field is absent.
func (t TariffType) ReservationTime() *TariffTimeType {
	return copyPointer(t.reservationTime)
}

// ReservationFixed returns a copy of reservationFixed (section 2.104), or nil
// if the field is absent.
func (t TariffType) ReservationFixed() *TariffFixedType {
	return copyPointer(t.reservationFixed)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TariffType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TariffType] for debugging. It lists each
// field that is set, in spec order, under its spec field name, and a list only
// by its length. For example:
//
//	TariffType{tariffId: T-2026, currency: EUR,
//		energy: TariffEnergyType{prices: [1 item]}}
//
// The format may change between releases; do not parse it.
func (t TariffType) String() string {
	text := newClassText("TariffType")
	text.add("tariffId", t.tariffId.String())
	text.add("currency", t.currency.String())
	addOptional(text, "validFrom", t.validFrom)
	text.list(descriptionField, len(t.description))
	addOptional(text, "energy", t.energy)
	addOptional(text, "chargingTime", t.chargingTime)
	addOptional(text, "idleTime", t.idleTime)
	addOptional(text, "fixedFee", t.fixedFee)
	addOptional(text, "minCost", t.minCost)
	addOptional(text, "maxCost", t.maxCost)
	addOptional(text, "reservationTime", t.reservationTime)
	addOptional(text, "reservationFixed", t.reservationFixed)
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TariffType] meets the rules of section 2.104
// and of the sections of its fields. It returns nil for every value from
// [NewTariffType]. validate never panics.
func (t TariffType) validate() error {
	return errors.Join(
		maxItems(
			descriptionField,
			"MessageContentType",
			descriptionRule,
			tariffSection,
			len(t.description),
			descriptionMax,
		),
		classItems(descriptionField, t.description),
		optionalClass("energy", t.energy),
		optionalClass("chargingTime", t.chargingTime),
		optionalClass("idleTime", t.idleTime),
		optionalClass("fixedFee", t.fixedFee),
		optionalClass("minCost", t.minCost),
		optionalClass("maxCost", t.maxCost),
		optionalClass("reservationTime", t.reservationTime),
		optionalClass("reservationFixed", t.reservationFixed),
	)
}
