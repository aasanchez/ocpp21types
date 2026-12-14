package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TariffConditionsFixedType)(nil)

const (
	// tariffConditionsFixedSection is the section of Part 2 that defines
	// TariffConditionsFixedType.
	tariffConditionsFixedSection = "Datatypes 2.96"
	// tariffConditionsFixedDayOfWeekRule is the description of dayOfWeek in
	// section 2.96, with its cardinality.
	tariffConditionsFixedDayOfWeekRule = "Optional. Day(s) of the week this" +
		" is tariff applies. [cardinality 0..7]"
	// tariffConditionsFixedStartTimeOfDayRule is the description of
	// startTimeOfDay in section 2.96.
	tariffConditionsFixedStartTimeOfDayRule = "Optional. Start time of day " +
		"in local time. Format as per RFC 3339: time-hour \":\" time-minute" +
		" Must be in 24h format with leading zeros. Hour/Minute " +
		"separator: \":\" Regex: ([0-1][0-9]\\|2[0-3]):[0-5][0-9]"
	// tariffConditionsFixedEndTimeOfDayRule is the description of endTimeOfDay
	// in section 2.96.
	tariffConditionsFixedEndTimeOfDayRule = "Optional. End time of day in " +
		"local time. Same syntax as startTimeOfDay. If end time < start " +
		"time then the period wraps around to the next day. To stop at " +
		"end of the day use: 00:00."
	// tariffConditionsFixedValidFromDateRule is the description of
	// validFromDate in section 2.96.
	tariffConditionsFixedValidFromDateRule = "Optional. Start date in local" +
		" time, for example: 2015-12- 24. Valid from this day " +
		"(inclusive). Format as per RFC 3339: full-date Regex: " +
		"([12][0-9]{3})-(0[1-9]\\|1[0-2])-(0[1-9]\\|[12][0-9]\\|3[01])"
	// tariffConditionsFixedValidToDateRule is the description of validToDate in
	// section 2.96.
	tariffConditionsFixedValidToDateRule = "Optional. End date in local " +
		"time, for example: 2015-12-27. Valid until this day (exclusive)." +
		" Same syntax as validFromDate."
	// tariffConditionsFixedDayOfWeekField is the spec name of the field
	// dayOfWeek.
	tariffConditionsFixedDayOfWeekField = "dayOfWeek"
	// tariffConditionsFixedDayOfWeekMax is the most items dayOfWeek can hold
	// (cardinality 0..7).
	tariffConditionsFixedDayOfWeekMax = 7
)

// TariffConditionsFixedTypeFields holds the validated fields of a
// [TariffConditionsFixedType] (section 2.96). Build each field with its own
// constructor; [NewTariffConditionsFixedType] checks them.
type TariffConditionsFixedTypeFields struct {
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
	// PaymentBrand is paymentBrand, string[0..20], 0..1. Spec: "Optional. For
	// which payment brand this (adhoc) tariff applies. Can be used to add a
	// surcharge for certain payment brands. Based on value of additionalIdToken
	// from idToken.additionalInfo.type = "PaymentBrand"." Set it to nil to
	// leave the field absent.
	PaymentBrand *String20
	// PaymentRecognition is paymentRecognition, string[0..20], 0..1. Spec:
	// "Optional. Type of adhoc payment, e.g. CC, Debit. Based on value of
	// additionalIdToken from idToken.additionalInfo.type =
	// "PaymentRecognition"." Set it to nil to leave the field absent.
	PaymentRecognition *String20
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TariffConditionsFixedType is the OCPP 2.1 class TariffConditionsFixedType:
// "These conditions describe if a FixedPrice applies at start of the
// transaction. When more than one restriction is set, they are to be treated
// as a logical AND. All need to be valid before this price is active."
//
// Fields: startTimeOfDay (string, 0..1), endTimeOfDay (string, 0..1),
// dayOfWeek ([DayOfWeekEnumType], 0..7), validFromDate (string, 0..1),
// validToDate (string, 0..1), evseKind ([EvseKindEnumType], 0..1),
// paymentBrand (string[0..20], 0..1), paymentRecognition (string[0..20], 0..1)
// and customData ([CustomDataType], 0..1).
//
// The zero value TariffConditionsFixedType{} is valid.
//
// TariffConditionsFixedType holds a list, so == does not compile for it.
// Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.96
// TariffConditionsFixedType.
type TariffConditionsFixedType struct {
	startTimeOfDay     *string
	endTimeOfDay       *string
	dayOfWeek          []DayOfWeekEnumType
	validFromDate      *string
	validToDate        *string
	evseKind           *EvseKindEnumType
	paymentBrand       *String20
	paymentRecognition *String20
	customData         *CustomDataType
}

// NewTariffConditionsFixedType creates a new [TariffConditionsFixedType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - DayOfWeek has at most 7 items (section 2.96, cardinality 0..7). More
//     items wrap ErrInvalidValue.
//   - Each item of DayOfWeek is a [DayOfWeekEnumType] value (section 3.31).
//     The Field of each error is "dayOfWeek[i]".
//   - EvseKind, when set, is an [EvseKindEnumType] value (section 3.40). An
//     empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - StartTimeOfDay, when set, is a time of day "hh:mm" in 24h format
//     (section 2.96). An empty value wraps [ErrEmptyValue]; any other value
//     wraps [ErrInvalidValue].
//   - EndTimeOfDay, when set, is a time of day "hh:mm" in 24h format (section
//     2.96). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - ValidFromDate, when set, is a full date "yyyy-mm-dd" (section 2.96). An
//     empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - ValidToDate, when set, is a full date "yyyy-mm-dd" (section 2.96). An
//     empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
func NewTariffConditionsFixedType(
	fields TariffConditionsFixedTypeFields,
) (TariffConditionsFixedType, error) {
	tariffConditionsFixed := TariffConditionsFixedType{
		startTimeOfDay:     copyPointer(fields.StartTimeOfDay),
		endTimeOfDay:       copyPointer(fields.EndTimeOfDay),
		dayOfWeek:          cloneList(fields.DayOfWeek),
		validFromDate:      copyPointer(fields.ValidFromDate),
		validToDate:        copyPointer(fields.ValidToDate),
		evseKind:           copyPointer(fields.EvseKind),
		paymentBrand:       copyPointer(fields.PaymentBrand),
		paymentRecognition: copyPointer(fields.PaymentRecognition),
		customData:         copyPointer(fields.CustomData),
	}

	err := tariffConditionsFixed.validate()
	if err != nil {
		return TariffConditionsFixedType{}, err
	}

	return tariffConditionsFixed, nil
}

// StartTimeOfDay returns a copy of startTimeOfDay (section 2.96), or nil if
// the field is absent.
func (t TariffConditionsFixedType) StartTimeOfDay() *string {
	return copyPointer(t.startTimeOfDay)
}

// EndTimeOfDay returns a copy of endTimeOfDay (section 2.96), or nil if the
// field is absent.
func (t TariffConditionsFixedType) EndTimeOfDay() *string {
	return copyPointer(t.endTimeOfDay)
}

// DayOfWeek returns a copy of dayOfWeek (section 2.96), or nil if the field is
// absent. A change to the returned slice does not change the
// [TariffConditionsFixedType].
func (t TariffConditionsFixedType) DayOfWeek() []DayOfWeekEnumType {
	return slices.Clone(t.dayOfWeek)
}

// ValidFromDate returns a copy of validFromDate (section 2.96), or nil if the
// field is absent.
func (t TariffConditionsFixedType) ValidFromDate() *string {
	return copyPointer(t.validFromDate)
}

// ValidToDate returns a copy of validToDate (section 2.96), or nil if the
// field is absent.
func (t TariffConditionsFixedType) ValidToDate() *string {
	return copyPointer(t.validToDate)
}

// EvseKind returns a copy of evseKind (section 2.96), or nil if the field is
// absent.
func (t TariffConditionsFixedType) EvseKind() *EvseKindEnumType {
	return copyPointer(t.evseKind)
}

// PaymentBrand returns a copy of paymentBrand (section 2.96), or nil if the
// field is absent.
func (t TariffConditionsFixedType) PaymentBrand() *String20 {
	return copyPointer(t.paymentBrand)
}

// PaymentRecognition returns a copy of paymentRecognition (section 2.96), or
// nil if the field is absent.
func (t TariffConditionsFixedType) PaymentRecognition() *String20 {
	return copyPointer(t.paymentRecognition)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TariffConditionsFixedType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TariffConditionsFixedType] for debugging.
// It lists each field that is set, in spec order, under its spec field name,
// and a list only by its length. For example:
//
//	TariffConditionsFixedType{startTimeOfDay: 22:00, endTimeOfDay: 06:00}
//
// The format may change between releases; do not parse it.
func (t TariffConditionsFixedType) String() string {
	text := newClassText("TariffConditionsFixedType")
	addOptionalString(text, "startTimeOfDay", t.startTimeOfDay)
	addOptionalString(text, "endTimeOfDay", t.endTimeOfDay)
	text.list(tariffConditionsFixedDayOfWeekField, len(t.dayOfWeek))
	addOptionalString(text, "validFromDate", t.validFromDate)
	addOptionalString(text, "validToDate", t.validToDate)
	addOptional(text, "evseKind", t.evseKind)
	addOptional(text, "paymentBrand", t.paymentBrand)
	addOptional(text, "paymentRecognition", t.paymentRecognition)
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TariffConditionsFixedType] meets the rules of
// section 2.96 and of the sections of its fields. It returns nil for every
// value from [NewTariffConditionsFixedType]. validate never panics.
func (t TariffConditionsFixedType) validate() error {
	return errors.Join(
		maxItems(
			tariffConditionsFixedDayOfWeekField,
			"DayOfWeekEnumType",
			tariffConditionsFixedDayOfWeekRule,
			tariffConditionsFixedSection,
			len(t.dayOfWeek),
			tariffConditionsFixedDayOfWeekMax,
		),
		enumItems(
			tariffConditionsFixedDayOfWeekField,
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
			tariffConditionsFixedStartTimeOfDayRule,
			tariffConditionsFixedSection,
			t.startTimeOfDay,
		),
		localTimeOfDay(
			"endTimeOfDay",
			tariffConditionsFixedEndTimeOfDayRule,
			tariffConditionsFixedSection,
			t.endTimeOfDay,
		),
		localDate(
			"validFromDate",
			tariffConditionsFixedValidFromDateRule,
			tariffConditionsFixedSection,
			t.validFromDate,
		),
		localDate(
			"validToDate",
			tariffConditionsFixedValidToDateRule,
			tariffConditionsFixedSection,
			t.validToDate,
		),
	)
}
