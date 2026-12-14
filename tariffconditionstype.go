package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TariffConditionsType)(nil)

const (
	// tariffConditionsSection is the section of Part 2 that defines
	// TariffConditionsType.
	tariffConditionsSection = "Datatypes 2.97"
	// dayOfWeekRule is the description of dayOfWeek in section 2.97, with its
	// cardinality.
	dayOfWeekRule = "Optional. Day(s) of the week this is tariff applies. " +
		"[cardinality 0..7]"
	// startTimeOfDayRule is the description of startTimeOfDay in section 2.97.
	startTimeOfDayRule = "Optional. Start time of day in local time. Format" +
		" as per RFC 3339: time-hour \":\" time-minute Must be in 24h " +
		"format with leading zeros. Hour/Minute separator: \":\" Regex: " +
		"([0-1][0-9]\\|2[0-3]):[0-5][0-9]"
	// endTimeOfDayRule is the description of endTimeOfDay in section 2.97.
	endTimeOfDayRule = "Optional. End time of day in local time. Same " +
		"syntax as startTimeOfDay. If end time < start time then the " +
		"period wraps around to the next day. To stop at end of the day " +
		"use: 00:00."
	// validFromDateRule is the description of validFromDate in section 2.97.
	validFromDateRule = "Optional. Start date in local time, for example: " +
		"2015-12- 24. Valid from this day (inclusive). Format as per RFC " +
		"3339: full-date Regex: " +
		"([12][0-9]{3})-(0[1-9]\\|1[0-2])-(0[1-9]\\|[12][0-9]\\|3[01])"
	// validToDateRule is the description of validToDate in section 2.97.
	validToDateRule = "Optional. End date in local time, for example: " +
		"2015-12-27. Valid until this day (exclusive). Same syntax as " +
		"validFromDate."
	// dayOfWeekField is the spec name of the field dayOfWeek.
	dayOfWeekField = "dayOfWeek"
	// dayOfWeekMax is the most items dayOfWeek can hold (cardinality 0..7).
	dayOfWeekMax = 7
)

// TariffConditionsTypeFields holds the validated fields of a
// [TariffConditionsType] (section 2.97). Build each field with its own
// constructor; [NewTariffConditionsType] checks them.
type TariffConditionsTypeFields struct {
	// StartTimeOfDay is startTimeOfDay, string, 0..1. Spec: "Optional. Start
	// time of day in local time. Format as per RFC 3339: time-hour ":"
	// time-minute Must be in 24h format with leading zeros. Hour/Minute
	// separator: ":" Regex: ([0-1][0-9]\|2[0-3]):[0-5][0-9]" Set it to nil to
	// leave the field absent.
	StartTimeOfDay *string
	// EndTimeOfDay is endTimeOfDay, string, 0..1. Spec: "Optional. End time of
	// day in local time. Same syntax as startTimeOfDay. If end time < start
	// time then the period wraps around to the next day. To stop at end of the
	// day use: 00:00." Set it to nil to leave the field absent.
	EndTimeOfDay *string
	// DayOfWeek is dayOfWeek, [DayOfWeekEnumType], 0..7 (section 3.31). Spec:
	// "Optional. Day(s) of the week this is tariff applies." Set it to nil to
	// leave the field absent; an empty list also leaves it absent.
	DayOfWeek []DayOfWeekEnumType
	// ValidFromDate is validFromDate, string, 0..1. Spec: "Optional. Start date
	// in local time, for example: 2015-12- 24. Valid from this day (inclusive).
	// Format as per RFC 3339: full-date Regex:
	// ([12][0-9]{3})-(0[1-9]\|1[0-2])-(0[1-9]\|[12][0-9]\|3[01])" Set it to nil
	// to leave the field absent.
	ValidFromDate *string
	// ValidToDate is validToDate, string, 0..1. Spec: "Optional. End date in
	// local time, for example: 2015-12-27. Valid until this day (exclusive).
	// Same syntax as validFromDate." Set it to nil to leave the field absent.
	ValidToDate *string
	// EvseKind is evseKind, [EvseKindEnumType], 0..1 (section 3.40). Spec:
	// "Optional. Type of EVSE (AC, DC) this tariff applies to." Set it to nil
	// to leave the field absent.
	EvseKind *EvseKindEnumType
	// MinEnergy is minEnergy, decimal, 0..1. Spec: "Optional. Minimum consumed
	// energy in Wh, for example 20000 Wh. Valid from this amount of energy
	// (inclusive) being used." Set it to nil to leave the field absent.
	MinEnergy *Decimal
	// MaxEnergy is maxEnergy, decimal, 0..1. Spec: "Optional. Maximum consumed
	// energy in Wh, for example 50000 Wh. Valid until this amount of energy
	// (exclusive) being used." Set it to nil to leave the field absent.
	MaxEnergy *Decimal
	// MinCurrent is minCurrent, decimal, 0..1. Spec: "Optional. Sum of the
	// minimum current (in Amperes) over all phases, for example 5 A. When the
	// EV is charging with more than, or equal to, the defined amount of
	// current, this price is/becomes active. If the charging current is or
	// becomes lower, this price is not or no longer valid and becomes inactive.
	// This is NOT about the minimum current over the entire transaction." Set
	// it to nil to leave the field absent.
	MinCurrent *Decimal
	// MaxCurrent is maxCurrent, decimal, 0..1. Spec: "Optional. Sum of the
	// maximum current (in Amperes) over all phases, for example 20 A. When the
	// EV is charging with less than the defined amount of current, this price
	// becomes/is active. If the charging current is or becomes higher, this
	// price is not or no longer valid and becomes inactive. This is NOT about
	// the maximum current over the entire transaction." Set it to nil to leave
	// the field absent.
	MaxCurrent *Decimal
	// MinPower is minPower, decimal, 0..1. Spec: "Optional. Minimum power in W,
	// for example 5000 W. When the EV is charging with more than, or equal to,
	// the defined amount of power, this price is/becomes active. If the
	// charging power is or becomes lower, this price is not or no longer valid
	// and becomes inactive. This is NOT about the minimum power over the entire
	// transaction." Set it to nil to leave the field absent.
	MinPower *Decimal
	// MaxPower is maxPower, decimal, 0..1. Spec: "Optional. Maximum power in W,
	// for example 20000 W. When the EV is charging with less than the defined
	// amount of power, this price becomes/is active. If the charging power is
	// or becomes higher, this price is not or no longer valid and becomes
	// inactive. This is NOT about the maximum power over the entire
	// transaction." Set it to nil to leave the field absent.
	MaxPower *Decimal
	// MinTime is minTime, integer, 0..1. Spec: "Optional. Minimum duration in
	// seconds the transaction (charging & idle) MUST last (inclusive). When the
	// duration of a transaction is longer than the defined value, this price is
	// or becomes active. Before that moment, this price is not yet active." Set
	// it to nil to leave the field absent.
	MinTime *Integer
	// MaxTime is maxTime, integer, 0..1. Spec: "Optional. Maximum duration in
	// seconds the transaction (charging & idle) MUST last (exclusive). When the
	// duration of a transaction is shorter than the defined value, this price
	// is or becomes active. After that moment, this price is no longer active."
	// Set it to nil to leave the field absent.
	MaxTime *Integer
	// MinChargingTime is minChargingTime, integer, 0..1. Spec: "Optional.
	// Minimum duration in seconds the charging MUST last (inclusive). When the
	// duration of a charging is longer than the defined value, this price is or
	// becomes active. Before that moment, this price is not yet active." Set it
	// to nil to leave the field absent.
	MinChargingTime *Integer
	// MaxChargingTime is maxChargingTime, integer, 0..1. Spec: "Optional.
	// Maximum duration in seconds the charging MUST last (exclusive). When the
	// duration of a charging is shorter than the defined value, this price is
	// or becomes active. After that moment, this price is no longer active."
	// Set it to nil to leave the field absent.
	MaxChargingTime *Integer
	// MinIdleTime is minIdleTime, integer, 0..1. Spec: "Optional. Minimum
	// duration in seconds the idle period (i.e. not charging) MUST last
	// (inclusive). When the duration of the idle time is longer than the
	// defined value, this price is or becomes active. Before that moment, this
	// price is not yet active." Set it to nil to leave the field absent.
	MinIdleTime *Integer
	// MaxIdleTime is maxIdleTime, integer, 0..1. Spec: "Optional. Maximum
	// duration in seconds the idle period (i.e. not charging) MUST last
	// (exclusive). When the duration of idle time is shorter than the defined
	// value, this price is or becomes active. After that moment, this price is
	// no longer active." Set it to nil to leave the field absent.
	MaxIdleTime *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TariffConditionsType is the OCPP 2.1 class TariffConditionsType: "These
// conditions describe if and when a TariffEnergyType or TariffTimeType applies
// during a transaction. When more than one restriction is set, they are to be
// treated as a logical AND. All need to be valid before this price is active.
// For reverse energy flow (discharging) negative values of energy, power and
// current are used. <!-- -->"
//
// Fields: startTimeOfDay (string, 0..1), endTimeOfDay (string, 0..1),
// dayOfWeek ([DayOfWeekEnumType], 0..7), validFromDate (string, 0..1),
// validToDate (string, 0..1), evseKind ([EvseKindEnumType], 0..1), minEnergy
// (decimal, 0..1), maxEnergy (decimal, 0..1), minCurrent (decimal, 0..1),
// maxCurrent (decimal, 0..1), minPower (decimal, 0..1), maxPower (decimal,
// 0..1), minTime (integer, 0..1), maxTime (integer, 0..1), minChargingTime
// (integer, 0..1), maxChargingTime (integer, 0..1), minIdleTime (integer,
// 0..1), maxIdleTime (integer, 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value TariffConditionsType{} is valid.
//
// TariffConditionsType holds a list, so == does not compile for it. Compare
// the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.97
// TariffConditionsType.
type TariffConditionsType struct {
	startTimeOfDay  *string
	endTimeOfDay    *string
	dayOfWeek       []DayOfWeekEnumType
	validFromDate   *string
	validToDate     *string
	evseKind        *EvseKindEnumType
	minEnergy       *Decimal
	maxEnergy       *Decimal
	minCurrent      *Decimal
	maxCurrent      *Decimal
	minPower        *Decimal
	maxPower        *Decimal
	minTime         *Integer
	maxTime         *Integer
	minChargingTime *Integer
	maxChargingTime *Integer
	minIdleTime     *Integer
	maxIdleTime     *Integer
	customData      *CustomDataType
}

// NewTariffConditionsType creates a new [TariffConditionsType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - DayOfWeek has at most 7 items (section 2.97, cardinality 0..7). More
//     items wrap ErrInvalidValue.
//   - Each item of DayOfWeek is a [DayOfWeekEnumType] value (section 3.31).
//     The Field of each error is "dayOfWeek[i]".
//   - EvseKind, when set, is an [EvseKindEnumType] value (section 3.40). An
//     empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - StartTimeOfDay, when set, is a time of day "hh:mm" in 24h format
//     (section 2.97). An empty value wraps [ErrEmptyValue]; any other value
//     wraps [ErrInvalidValue].
//   - EndTimeOfDay, when set, is a time of day "hh:mm" in 24h format (section
//     2.97). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - ValidFromDate, when set, is a full date "yyyy-mm-dd" (section 2.97). An
//     empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - ValidToDate, when set, is a full date "yyyy-mm-dd" (section 2.97). An
//     empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
func NewTariffConditionsType(
	fields TariffConditionsTypeFields,
) (TariffConditionsType, error) {
	tariffConditions := TariffConditionsType{
		startTimeOfDay:  copyPointer(fields.StartTimeOfDay),
		endTimeOfDay:    copyPointer(fields.EndTimeOfDay),
		dayOfWeek:       cloneList(fields.DayOfWeek),
		validFromDate:   copyPointer(fields.ValidFromDate),
		validToDate:     copyPointer(fields.ValidToDate),
		evseKind:        copyPointer(fields.EvseKind),
		minEnergy:       copyPointer(fields.MinEnergy),
		maxEnergy:       copyPointer(fields.MaxEnergy),
		minCurrent:      copyPointer(fields.MinCurrent),
		maxCurrent:      copyPointer(fields.MaxCurrent),
		minPower:        copyPointer(fields.MinPower),
		maxPower:        copyPointer(fields.MaxPower),
		minTime:         copyPointer(fields.MinTime),
		maxTime:         copyPointer(fields.MaxTime),
		minChargingTime: copyPointer(fields.MinChargingTime),
		maxChargingTime: copyPointer(fields.MaxChargingTime),
		minIdleTime:     copyPointer(fields.MinIdleTime),
		maxIdleTime:     copyPointer(fields.MaxIdleTime),
		customData:      copyPointer(fields.CustomData),
	}

	err := tariffConditions.validate()
	if err != nil {
		return TariffConditionsType{}, err
	}

	return tariffConditions, nil
}

// StartTimeOfDay returns a copy of startTimeOfDay (section 2.97), or nil if
// the field is absent.
func (t TariffConditionsType) StartTimeOfDay() *string {
	return copyPointer(t.startTimeOfDay)
}

// EndTimeOfDay returns a copy of endTimeOfDay (section 2.97), or nil if the
// field is absent.
func (t TariffConditionsType) EndTimeOfDay() *string {
	return copyPointer(t.endTimeOfDay)
}

// DayOfWeek returns a copy of dayOfWeek (section 2.97), or nil if the field is
// absent. A change to the returned slice does not change the
// [TariffConditionsType].
func (t TariffConditionsType) DayOfWeek() []DayOfWeekEnumType {
	return slices.Clone(t.dayOfWeek)
}

// ValidFromDate returns a copy of validFromDate (section 2.97), or nil if the
// field is absent.
func (t TariffConditionsType) ValidFromDate() *string {
	return copyPointer(t.validFromDate)
}

// ValidToDate returns a copy of validToDate (section 2.97), or nil if the
// field is absent.
func (t TariffConditionsType) ValidToDate() *string {
	return copyPointer(t.validToDate)
}

// EvseKind returns a copy of evseKind (section 2.97), or nil if the field is
// absent.
func (t TariffConditionsType) EvseKind() *EvseKindEnumType {
	return copyPointer(t.evseKind)
}

// MinEnergy returns a copy of minEnergy (section 2.97), or nil if the field is
// absent.
func (t TariffConditionsType) MinEnergy() *Decimal {
	return copyPointer(t.minEnergy)
}

// MaxEnergy returns a copy of maxEnergy (section 2.97), or nil if the field is
// absent.
func (t TariffConditionsType) MaxEnergy() *Decimal {
	return copyPointer(t.maxEnergy)
}

// MinCurrent returns a copy of minCurrent (section 2.97), or nil if the field
// is absent.
func (t TariffConditionsType) MinCurrent() *Decimal {
	return copyPointer(t.minCurrent)
}

// MaxCurrent returns a copy of maxCurrent (section 2.97), or nil if the field
// is absent.
func (t TariffConditionsType) MaxCurrent() *Decimal {
	return copyPointer(t.maxCurrent)
}

// MinPower returns a copy of minPower (section 2.97), or nil if the field is
// absent.
func (t TariffConditionsType) MinPower() *Decimal {
	return copyPointer(t.minPower)
}

// MaxPower returns a copy of maxPower (section 2.97), or nil if the field is
// absent.
func (t TariffConditionsType) MaxPower() *Decimal {
	return copyPointer(t.maxPower)
}

// MinTime returns a copy of minTime (section 2.97), or nil if the field is
// absent.
func (t TariffConditionsType) MinTime() *Integer {
	return copyPointer(t.minTime)
}

// MaxTime returns a copy of maxTime (section 2.97), or nil if the field is
// absent.
func (t TariffConditionsType) MaxTime() *Integer {
	return copyPointer(t.maxTime)
}

// MinChargingTime returns a copy of minChargingTime (section 2.97), or nil if
// the field is absent.
func (t TariffConditionsType) MinChargingTime() *Integer {
	return copyPointer(t.minChargingTime)
}

// MaxChargingTime returns a copy of maxChargingTime (section 2.97), or nil if
// the field is absent.
func (t TariffConditionsType) MaxChargingTime() *Integer {
	return copyPointer(t.maxChargingTime)
}

// MinIdleTime returns a copy of minIdleTime (section 2.97), or nil if the
// field is absent.
func (t TariffConditionsType) MinIdleTime() *Integer {
	return copyPointer(t.minIdleTime)
}

// MaxIdleTime returns a copy of maxIdleTime (section 2.97), or nil if the
// field is absent.
func (t TariffConditionsType) MaxIdleTime() *Integer {
	return copyPointer(t.maxIdleTime)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TariffConditionsType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TariffConditionsType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	TariffConditionsType{startTimeOfDay: 08:00, endTimeOfDay: 18:00,
//		dayOfWeek: [5 items]}
//
// The format may change between releases; do not parse it.
func (t TariffConditionsType) String() string {
	text := newClassText("TariffConditionsType")
	addOptionalString(text, "startTimeOfDay", t.startTimeOfDay)
	addOptionalString(text, "endTimeOfDay", t.endTimeOfDay)
	text.list(dayOfWeekField, len(t.dayOfWeek))
	addOptionalString(text, "validFromDate", t.validFromDate)
	addOptionalString(text, "validToDate", t.validToDate)
	addOptional(text, "evseKind", t.evseKind)
	addOptional(text, "minEnergy", t.minEnergy)
	addOptional(text, "maxEnergy", t.maxEnergy)
	addOptional(text, "minCurrent", t.minCurrent)
	addOptional(text, "maxCurrent", t.maxCurrent)
	addOptional(text, "minPower", t.minPower)
	addOptional(text, "maxPower", t.maxPower)
	addOptional(text, "minTime", t.minTime)
	addOptional(text, "maxTime", t.maxTime)
	addOptional(text, "minChargingTime", t.minChargingTime)
	addOptional(text, "maxChargingTime", t.maxChargingTime)
	addOptional(text, "minIdleTime", t.minIdleTime)
	addOptional(text, "maxIdleTime", t.maxIdleTime)
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TariffConditionsType] meets the rules of
// section 2.97 and of the sections of its fields. It returns nil for every
// value from [NewTariffConditionsType]. validate never panics.
func (t TariffConditionsType) validate() error {
	return errors.Join(
		maxItems(
			dayOfWeekField,
			"DayOfWeekEnumType",
			dayOfWeekRule,
			tariffConditionsSection,
			len(t.dayOfWeek),
			dayOfWeekMax,
		),
		enumItems(
			dayOfWeekField,
			"DayOfWeekEnumType",
			t.dayOfWeek,
			"Enumerations 3.31",
		),
		optionalEnum(
			"evseKind",
			"EvseKindEnumType",
			t.evseKind,
			"Enumerations 3.40",
		),
		localTimeOfDay(
			"startTimeOfDay",
			startTimeOfDayRule,
			tariffConditionsSection,
			t.startTimeOfDay,
		),
		localTimeOfDay(
			"endTimeOfDay",
			endTimeOfDayRule,
			tariffConditionsSection,
			t.endTimeOfDay,
		),
		localDate(
			"validFromDate",
			validFromDateRule,
			tariffConditionsSection,
			t.validFromDate,
		),
		localDate(
			"validToDate",
			validToDateRule,
			tariffConditionsSection,
			t.validToDate,
		),
	)
}
