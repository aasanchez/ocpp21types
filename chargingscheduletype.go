package ocpp21types

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingScheduleType)(nil)

const (
	// chargingScheduleSection is the section of Part 2 that defines
	// ChargingScheduleType.
	chargingScheduleSection = "Datatypes 2.19"
	// chargingRateUnitRule is the description of chargingRateUnit in section
	// 2.19.
	chargingRateUnitRule = "Required. The unit of measure in which limits " +
		"and setpoints are expressed."
	// chargingSchedulePeriodRule is the description of chargingSchedulePeriod
	// in section 2.19, with its cardinality.
	chargingSchedulePeriodRule = "Required. List of ChargingSchedulePeriod " +
		"elements defining maximum power or current usage over time. The " +
		"maximum number of periods, that is supported by the Charging " +
		"Station, if less than 1024, is set by device model variable " +
		"SmartChargingCtrlr.PeriodsPerSchedule. [cardinality 1..1024]"
	// chargingSchedulePeriodField is the spec name of the field
	// chargingSchedulePeriod.
	chargingSchedulePeriodField = "chargingSchedulePeriod"
	// chargingSchedulePeriodMax is the most items chargingSchedulePeriod can
	// hold (cardinality 1..1024).
	chargingSchedulePeriodMax = 1024
)

// ChargingScheduleTypeFields holds the validated fields of a
// [ChargingScheduleType] (section 2.19). Build each field with its own
// constructor; [NewChargingScheduleType] checks them.
type ChargingScheduleTypeFields struct {
	// Id is id, integer, 1..1. Spec: "Required."
	Id Integer
	// StartSchedule is startSchedule, dateTime, 0..1. Spec: "Optional. Starting
	// point of an absolute schedule or recurring schedule." Set it to nil to
	// leave the field absent.
	StartSchedule *DateTime
	// Duration is duration, integer, 0..1. Spec: "Optional. Duration of the
	// charging schedule in seconds. If the duration is left empty, the last
	// period will continue indefinitely or until end of the transaction in case
	// startSchedule is absent." Set it to nil to leave the field absent.
	Duration *Integer
	// ChargingRateUnit is chargingRateUnit, [ChargingRateUnitEnumType], 1..1
	// (section 3.17). Spec: "Required. The unit of measure in which limits and
	// setpoints are expressed."
	ChargingRateUnit ChargingRateUnitEnumType
	// MinChargingRate is minChargingRate, decimal, 0..1. Spec: "Optional.
	// Minimum charging rate supported by the EV. The unit of measure is defined
	// by the chargingRateUnit. This parameter is intended to be used by a local
	// smart charging algorithm to optimize the power allocation for in the case
	// a charging process is inefficient at lower charging rates." Set it to nil
	// to leave the field absent.
	MinChargingRate *Decimal
	// PowerTolerance is powerTolerance, decimal, 0..1. Spec: "Optional. (2.1)
	// Power tolerance when following EVPowerProfile." Set it to nil to leave
	// the field absent.
	PowerTolerance *Decimal
	// SignatureId is signatureId, integer, 0 <= val, 0..1. Spec: "Optional.
	// (2.1) Id of this element for referencing in a signature." Set it to nil
	// to leave the field absent.
	SignatureId *Integer
	// DigestValue is digestValue, string[0..88], 0..1. Spec: "Optional. (2.1)
	// Base64 encoded hash (SHA256 for ISO 15118-2, SHA512 for ISO 15118-20) of
	// the EXI price schedule element. Used in signature." Set it to nil to
	// leave the field absent.
	DigestValue *String88
	// UseLocalTime is useLocalTime, boolean, 0..1. Spec: "Optional. (2.1)
	// Defaults to false. When true, disregard time zone offset in dateTime
	// fields of ChargingScheduleType and use unqualified local time at Charging
	// Station instead. This allows the same Absolute or Recurring charging
	// profile to be used in both summer and winter time." Set it to nil to
	// leave the field absent.
	UseLocalTime *bool
	// RandomizedDelay is randomizedDelay, integer, 0 <= val, 0..1. Spec:
	// "Optional. (2.1) Defaults to 0. When randomizedDelay not equals zero,
	// then the start of each ChargingSchedulePeriodType is delayed by a
	// randomly chosen number of seconds between 0 and randomizedDelay. Only
	// allowed for TxProfile and TxDefaultProfile." Set it to nil to leave the
	// field absent.
	RandomizedDelay *Integer
	// SalesTariff is salesTariff, [SalesTariffType], 0..1 (section 2.86). Spec:
	// "Optional. Sales tariff for charging associated with this schedule." Set
	// it to nil to leave the field absent.
	SalesTariff *SalesTariffType
	// ChargingSchedulePeriod is chargingSchedulePeriod,
	// [ChargingSchedulePeriodType], 1..1024 (section 2.18). Spec: "Required.
	// List of ChargingSchedulePeriod elements defining maximum power or current
	// usage over time. The maximum number of periods, that is supported by the
	// Charging Station, if less than 1024, is set by device model variable
	// SmartChargingCtrlr.PeriodsPerSchedule."
	ChargingSchedulePeriod []ChargingSchedulePeriodType
	// AbsolutePriceSchedule is absolutePriceSchedule,
	// [AbsolutePriceScheduleType], 0..1 (section 2.1). Spec: "Optional. (2.1)
	// The ISO 15118-20 absolute price schedule." Set it to nil to leave the
	// field absent.
	AbsolutePriceSchedule *AbsolutePriceScheduleType
	// PriceLevelSchedule is priceLevelSchedule, [PriceLevelScheduleType], 0..1
	// (section 2.77). Spec: "Optional. (2.1) The ISO 15118-20 price level
	// schedule" Set it to nil to leave the field absent.
	PriceLevelSchedule *PriceLevelScheduleType
	// LimitAtSoC is limitAtSoC, [LimitAtSoCType], 0..1 (section 2.62). Spec:
	// "Optional. (2.1) When present and SoC of EV is greater than or equal to
	// soc, then charging limit or setpoint will be capped to the value of
	// limit." Set it to nil to leave the field absent.
	LimitAtSoC *LimitAtSoCType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingScheduleType is the OCPP 2.1 class ChargingScheduleType: "Charging
// schedule structure defines a list of charging periods, as used in:
// NotifyEVChargingScheduleRequest and ChargingProfileType. When used in a
// NotifyEVChargingScheduleRequest only duration and chargingSchedulePeriod are
// relevant and chargingRateUnit must be 'W'. An ISO 15118-20 session may
// provide either an absolutePriceSchedule or a priceLevelSchedule. An ISO
// 15118-2 session can only provide a_salesTariff_ element. The field
// digestValue is used when price schedule or sales tariff are signed.
// NotifyEVChargingScheduleRequest"
//
// Fields: id (integer, 1..1), startSchedule (dateTime, 0..1), duration
// (integer, 0..1), chargingRateUnit ([ChargingRateUnitEnumType], 1..1),
// minChargingRate (decimal, 0..1), powerTolerance (decimal, 0..1), signatureId
// (integer, 0 <= val, 0..1), digestValue (string[0..88], 0..1), useLocalTime
// (boolean, 0..1), randomizedDelay (integer, 0 <= val, 0..1), salesTariff
// ([SalesTariffType], 0..1), chargingSchedulePeriod
// ([ChargingSchedulePeriodType], 1..1024), absolutePriceSchedule
// ([AbsolutePriceScheduleType], 0..1), priceLevelSchedule
// ([PriceLevelScheduleType], 0..1), limitAtSoC ([LimitAtSoCType], 0..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value ChargingScheduleType{} is not valid.
//
// ChargingScheduleType holds a list, so == does not compile for it. Compare
// the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.19
// ChargingScheduleType.
type ChargingScheduleType struct {
	id                     Integer
	startSchedule          *DateTime
	duration               *Integer
	chargingRateUnit       ChargingRateUnitEnumType
	minChargingRate        *Decimal
	powerTolerance         *Decimal
	signatureId            *Integer
	digestValue            *String88
	useLocalTime           *bool
	randomizedDelay        *Integer
	salesTariff            *SalesTariffType
	chargingSchedulePeriod []ChargingSchedulePeriodType
	absolutePriceSchedule  *AbsolutePriceScheduleType
	priceLevelSchedule     *PriceLevelScheduleType
	limitAtSoC             *LimitAtSoCType
	customData             *CustomDataType
}

// NewChargingScheduleType creates a new [ChargingScheduleType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - ChargingRateUnit is "Required" and is a [ChargingRateUnitEnumType] value
//     (sections 2.19 and 3.17). An empty value wraps [ErrEmptyValue]; any
//     other value wraps [ErrInvalidValue].
//   - SignatureId, when set, is in the range "0 <= val" (section 2.19). A
//     value out of the range wraps [ErrInvalidValue].
//   - RandomizedDelay, when set, is in the range "0 <= val" (section 2.19). A
//     value out of the range wraps [ErrInvalidValue].
//   - SalesTariff, when set, meets the rules of [SalesTariffType] (section
//     2.86). The Field of its error starts with "salesTariff.".
//   - ChargingSchedulePeriod has 1 to 1024 items (section 2.19, cardinality
//     1..1024). An empty list wraps ErrEmptyValue; more items wrap
//     ErrInvalidValue.
//   - Each item of ChargingSchedulePeriod meets the rules of
//     [ChargingSchedulePeriodType] (section 2.18). The Field of each error
//     starts with "chargingSchedulePeriod[i].".
//   - ChargingRateUnit is W when an item of ChargingSchedulePeriod has
//     OperationMode LocalFrequency (section 2.18): "chargingRateUnit must be
//     W for LocalFrequency control". Otherwise the error wraps
//     [ErrInvalidValue].
//   - AbsolutePriceSchedule, when set, meets the rules of
//     [AbsolutePriceScheduleType] (section 2.1). The Field of its error starts
//     with "absolutePriceSchedule.".
//   - PriceLevelSchedule, when set, meets the rules of
//     [PriceLevelScheduleType] (section 2.77). The Field of its error starts
//     with "priceLevelSchedule.".
//   - LimitAtSoC, when set, meets the rules of [LimitAtSoCType] (section
//     2.62). The Field of its error starts with "limitAtSoC.".
func NewChargingScheduleType(
	fields ChargingScheduleTypeFields,
) (ChargingScheduleType, error) {
	chargingSchedule := ChargingScheduleType{
		id:                     fields.Id,
		startSchedule:          copyPointer(fields.StartSchedule),
		duration:               copyPointer(fields.Duration),
		chargingRateUnit:       fields.ChargingRateUnit,
		minChargingRate:        copyPointer(fields.MinChargingRate),
		powerTolerance:         copyPointer(fields.PowerTolerance),
		signatureId:            copyPointer(fields.SignatureId),
		digestValue:            copyPointer(fields.DigestValue),
		useLocalTime:           copyPointer(fields.UseLocalTime),
		randomizedDelay:        copyPointer(fields.RandomizedDelay),
		salesTariff:            copyPointer(fields.SalesTariff),
		chargingSchedulePeriod: cloneList(fields.ChargingSchedulePeriod),
		absolutePriceSchedule:  copyPointer(fields.AbsolutePriceSchedule),
		priceLevelSchedule:     copyPointer(fields.PriceLevelSchedule),
		limitAtSoC:             copyPointer(fields.LimitAtSoC),
		customData:             copyPointer(fields.CustomData),
	}

	err := chargingSchedule.validate()
	if err != nil {
		return ChargingScheduleType{}, err
	}

	return chargingSchedule, nil
}

// Id returns id (section 2.19).
func (c ChargingScheduleType) Id() Integer {
	return c.id
}

// StartSchedule returns a copy of startSchedule (section 2.19), or nil if the
// field is absent.
func (c ChargingScheduleType) StartSchedule() *DateTime {
	return copyPointer(c.startSchedule)
}

// Duration returns a copy of duration (section 2.19), or nil if the field is
// absent.
func (c ChargingScheduleType) Duration() *Integer {
	return copyPointer(c.duration)
}

// ChargingRateUnit returns chargingRateUnit (section 2.19).
func (c ChargingScheduleType) ChargingRateUnit() ChargingRateUnitEnumType {
	return c.chargingRateUnit
}

// MinChargingRate returns a copy of minChargingRate (section 2.19), or nil if
// the field is absent.
func (c ChargingScheduleType) MinChargingRate() *Decimal {
	return copyPointer(c.minChargingRate)
}

// PowerTolerance returns a copy of powerTolerance (section 2.19), or nil if
// the field is absent.
func (c ChargingScheduleType) PowerTolerance() *Decimal {
	return copyPointer(c.powerTolerance)
}

// SignatureId returns a copy of signatureId (section 2.19), or nil if the
// field is absent.
func (c ChargingScheduleType) SignatureId() *Integer {
	return copyPointer(c.signatureId)
}

// DigestValue returns a copy of digestValue (section 2.19), or nil if the
// field is absent.
func (c ChargingScheduleType) DigestValue() *String88 {
	return copyPointer(c.digestValue)
}

// UseLocalTime returns a copy of useLocalTime (section 2.19), or nil if the
// field is absent.
func (c ChargingScheduleType) UseLocalTime() *bool {
	return copyPointer(c.useLocalTime)
}

// RandomizedDelay returns a copy of randomizedDelay (section 2.19), or nil if
// the field is absent.
func (c ChargingScheduleType) RandomizedDelay() *Integer {
	return copyPointer(c.randomizedDelay)
}

// SalesTariff returns a copy of salesTariff (section 2.19), or nil if the
// field is absent.
func (c ChargingScheduleType) SalesTariff() *SalesTariffType {
	return copyPointer(c.salesTariff)
}

// ChargingSchedulePeriod returns a copy of chargingSchedulePeriod (section
// 2.19). A change to the returned slice does not change the
// [ChargingScheduleType].
func (c ChargingScheduleType) ChargingSchedulePeriod() []ChargingSchedulePeriodType {
	return slices.Clone(c.chargingSchedulePeriod)
}

// AbsolutePriceSchedule returns a copy of absolutePriceSchedule (section
// 2.19), or nil if the field is absent.
func (c ChargingScheduleType) AbsolutePriceSchedule() *AbsolutePriceScheduleType {
	return copyPointer(c.absolutePriceSchedule)
}

// PriceLevelSchedule returns a copy of priceLevelSchedule (section 2.19), or
// nil if the field is absent.
func (c ChargingScheduleType) PriceLevelSchedule() *PriceLevelScheduleType {
	return copyPointer(c.priceLevelSchedule)
}

// LimitAtSoC returns a copy of limitAtSoC (section 2.19), or nil if the field
// is absent.
func (c ChargingScheduleType) LimitAtSoC() *LimitAtSoCType {
	return copyPointer(c.limitAtSoC)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingScheduleType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingScheduleType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	ChargingScheduleType{id: 1, chargingRateUnit: A,
//		chargingSchedulePeriod: [2 items]}
//
// The format may change between releases; do not parse it.
func (c ChargingScheduleType) String() string {
	text := newClassText("ChargingScheduleType")
	text.add("id", c.id.String())
	addOptional(text, "startSchedule", c.startSchedule)
	addOptional(text, "duration", c.duration)
	text.add("chargingRateUnit", c.chargingRateUnit.String())
	addOptional(text, "minChargingRate", c.minChargingRate)
	addOptional(text, "powerTolerance", c.powerTolerance)
	addOptional(text, "signatureId", c.signatureId)
	addOptional(text, "digestValue", c.digestValue)
	addOptionalBool(text, "useLocalTime", c.useLocalTime)
	addOptional(text, "randomizedDelay", c.randomizedDelay)
	addOptional(text, "salesTariff", c.salesTariff)
	text.list(chargingSchedulePeriodField, len(c.chargingSchedulePeriod))
	addOptional(text, "absolutePriceSchedule", c.absolutePriceSchedule)
	addOptional(text, "priceLevelSchedule", c.priceLevelSchedule)
	addOptional(text, "limitAtSoC", c.limitAtSoC)
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ChargingScheduleType] meets the rules of
// section 2.19 and of the sections of its fields. It returns nil for every
// value from [NewChargingScheduleType]. validate never panics.
func (c ChargingScheduleType) validate() error {
	return errors.Join(
		requiredEnum(
			"chargingRateUnit",
			"ChargingRateUnitEnumType",
			c.chargingRateUnit,
			chargingRateUnitRule,
			chargingScheduleSection,
			"Enumerations 3.17",
		),
		integerRange(
			"signatureId",
			nonNegativeType,
			nonNegativeRule,
			chargingScheduleSection,
			c.signatureId,
			minNonNegative,
			math.MaxInt32,
		),
		integerRange(
			"randomizedDelay",
			nonNegativeType,
			nonNegativeRule,
			chargingScheduleSection,
			c.randomizedDelay,
			minNonNegative,
			math.MaxInt32,
		),
		optionalClass("salesTariff", c.salesTariff),
		c.checkChargingSchedulePeriodCount(),
		classItems(chargingSchedulePeriodField, c.chargingSchedulePeriod),
		localFrequencyUnit(c.chargingRateUnit, c.chargingSchedulePeriod),
		optionalClass("absolutePriceSchedule", c.absolutePriceSchedule),
		optionalClass("priceLevelSchedule", c.priceLevelSchedule),
		optionalClass("limitAtSoC", c.limitAtSoC),
	)
}

// checkChargingSchedulePeriodCount reports whether chargingSchedulePeriod has
// 1 to 1024 items (cardinality 1..1024).
func (c ChargingScheduleType) checkChargingSchedulePeriodCount() error {
	count := len(c.chargingSchedulePeriod)
	if count == noLength {
		return emptyValue(
			chargingSchedulePeriodField,
			"ChargingSchedulePeriodType",
			chargingSchedulePeriodRule,
			chargingScheduleSection,
		)
	}

	return maxItems(
		chargingSchedulePeriodField,
		"ChargingSchedulePeriodType",
		chargingSchedulePeriodRule,
		chargingScheduleSection,
		count,
		chargingSchedulePeriodMax,
	)
}
