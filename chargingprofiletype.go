package ocpp21types

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingProfileType)(nil)

const (
	// chargingProfileSection is the section of Part 2 that defines
	// ChargingProfileType.
	chargingProfileSection = "Datatypes 2.17"
	// chargingProfilePurposeRule is the description of chargingProfilePurpose
	// in section 2.17.
	chargingProfilePurposeRule = "Required. Defines the purpose of the " +
		"schedule transferred by this profile"
	// chargingProfileKindRule is the description of chargingProfileKind in
	// section 2.17.
	chargingProfileKindRule = "Required. Indicates the kind of schedule."
	// chargingScheduleRule is the description of chargingSchedule in section
	// 2.17, with its cardinality.
	chargingScheduleRule = "Required. Schedule that contains limits for the" +
		" available power or current over time. In order to support ISO " +
		"15118 schedule negotiation, it supports at most three schedules " +
		"with associated tariff to choose from. Having multiple " +
		"chargingSchedules is only allowed for charging profiles of " +
		"purpose TxProfile in the context of an ISO 15118 charging " +
		"session. For ISO 15118 Dynamic Control Mode only one " +
		"chargingSchedule shall be provided. [cardinality 1..3]"
	// chargingScheduleField is the spec name of the field chargingSchedule.
	chargingScheduleField = "chargingSchedule"
	// chargingScheduleMax is the most items chargingSchedule can hold
	// (cardinality 1..3).
	chargingScheduleMax = 3
	// scheduleTypeName is the spec type of chargingSchedule.
	scheduleTypeName = "ChargingScheduleType"
	// singleSchedule is the count of chargingSchedule items that every
	// purpose allows.
	singleSchedule = 1
	// randomizedDelayRule is the description of randomizedDelay in
	// ChargingScheduleType, section 2.19.
	randomizedDelayRule = "Optional. (2.1) Defaults to 0. When " +
		"randomizedDelay not equals zero, then the start of each " +
		"ChargingSchedulePeriodType is delayed by a randomly chosen " +
		"number of seconds between 0 and randomizedDelay. Only allowed for " +
		"TxProfile " +
		"and TxDefaultProfile."
)

// ChargingProfileTypeFields holds the validated fields of a
// [ChargingProfileType] (section 2.17). Build each field with its own
// constructor; [NewChargingProfileType] checks them.
type ChargingProfileTypeFields struct {
	// Id is id, integer, 1..1. Spec: "Required. Id of ChargingProfile. Unique
	// within charging station. Id can have a negative value. This is useful to
	// distinguish charging profiles from an external actor (external
	// constraints) from charging profiles received from CSMS."
	Id Integer
	// StackLevel is stackLevel, integer, 0 <= val, 1..1. Spec: "Required. Value
	// determining level in hierarchy stack of profiles. Higher values have
	// precedence over lower values. Lowest level is 0."
	StackLevel Integer
	// ChargingProfilePurpose is chargingProfilePurpose,
	// [ChargingProfilePurposeEnumType], 1..1 (section 3.15). Spec: "Required.
	// Defines the purpose of the schedule transferred by this profile"
	ChargingProfilePurpose ChargingProfilePurposeEnumType
	// ChargingProfileKind is chargingProfileKind,
	// [ChargingProfileKindEnumType], 1..1 (section 3.14). Spec: "Required.
	// Indicates the kind of schedule."
	ChargingProfileKind ChargingProfileKindEnumType
	// RecurrencyKind is recurrencyKind, [RecurrencyKindEnumType], 0..1 (section
	// 3.84). Spec: "Optional. Indicates the start point of a recurrence." Set
	// it to nil to leave the field absent.
	RecurrencyKind *RecurrencyKindEnumType
	// ValidFrom is validFrom, dateTime, 0..1. Spec: "Optional. Point in time at
	// which the profile starts to be valid. If absent, the profile is valid as
	// soon as it is received by the Charging Station." Set it to nil to leave
	// the field absent.
	ValidFrom *DateTime
	// ValidTo is validTo, dateTime, 0..1. Spec: "Optional. Point in time at
	// which the profile stops to be valid. If absent, the profile is valid
	// until it is replaced by another profile." Set it to nil to leave the
	// field absent.
	ValidTo *DateTime
	// TransactionId is transactionId, identifierString[0..36], 0..1. Spec:
	// "Optional. SHALL only be included if ChargingProfilePurpose is set to
	// TxProfile in a SetChargingProfileRequest. The transactionId is used to
	// match the profile to a specific transaction." Set it to nil to leave the
	// field absent.
	TransactionId *IdentifierString36
	// MaxOfflineDuration is maxOfflineDuration, integer, 0..1. Spec: "Optional.
	// (2.1) Period in seconds that this charging profile remains valid after
	// the Charging Station has gone offline. After this period the charging
	// profile becomes invalid for as long as it is offline and the Charging
	// Station reverts back to a valid profile with a lower stack level. If
	// invalidAfterOfflineDuration is true, then this charging profile will
	// become permanently invalid. A value of 0 means that the charging profile
	// is immediately invalid while offline. When the field is absent, then no
	// timeout applies and the charging profile remains valid when offline." Set
	// it to nil to leave the field absent.
	MaxOfflineDuration *Integer
	// InvalidAfterOfflineDuration is invalidAfterOfflineDuration, boolean,
	// 0..1. Spec: "Optional. (2.1) When set to true this charging profile will
	// not be valid anymore after being offline for more than
	// maxOfflineDuration. When absent defaults to false." Set it to nil to
	// leave the field absent.
	InvalidAfterOfflineDuration *bool
	// DynUpdateInterval is dynUpdateInterval, integer, 0..1. Spec: "Optional.
	// (2.1) Interval in seconds after receipt of last update, when to request a
	// profile update by sending a PullDynamicScheduleUpdateRequest message. A
	// value of 0 or no value means that no update interval applies. Only
	// relevant in a dynamic charging profile." Set it to nil to leave the field
	// absent.
	DynUpdateInterval *Integer
	// DynUpdateTime is dynUpdateTime, dateTime, 0..1. Spec: "Optional. (2.1)
	// Time at which limits or setpoints in this charging profile were last
	// updated by a PullDynamicScheduleUpdateRequest or
	// UpdateDynamicScheduleRequest or by an external actor. Only relevant in a
	// dynamic charging profile." Set it to nil to leave the field absent.
	DynUpdateTime *DateTime
	// PriceScheduleSignature is priceScheduleSignature, string[0..256], 0..1.
	// Spec: "Optional. (2.1) ISO 15118-20 signature for all price schedules in
	// chargingSchedules. Note: for 256-bit elliptic curves (like secp256k1) the
	// ECDSA signature is 512 bits (64 bytes) and for 521-bit curves (like
	// secp521r1) the signature is 1042 bits. This equals 131 bytes, which can
	// be encoded as base64 in 176 bytes." Set it to nil to leave the field
	// absent.
	PriceScheduleSignature *String256
	// ChargingSchedule is chargingSchedule, [ChargingScheduleType], 1..3
	// (section 2.19). Spec: "Required. Schedule that contains limits for the
	// available power or current over time. In order to support ISO 15118
	// schedule negotiation, it supports at most three schedules with associated
	// tariff to choose from. Having multiple chargingSchedules is only allowed
	// for charging profiles of purpose TxProfile in the context of an ISO 15118
	// charging session. For ISO 15118 Dynamic Control Mode only one
	// chargingSchedule shall be provided."
	ChargingSchedule []ChargingScheduleType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingProfileType is the OCPP 2.1 class ChargingProfileType: "A
// ChargingProfile consists of 1 to 3 ChargingSchedules with a list of
// ChargingSchedulePeriods, describing the amount of power or current that can
// be delivered per time interval. ReportChargingProfilesRequest"
//
// Fields: id (integer, 1..1), stackLevel (integer, 0 <= val, 1..1),
// chargingProfilePurpose ([ChargingProfilePurposeEnumType], 1..1),
// chargingProfileKind ([ChargingProfileKindEnumType], 1..1), recurrencyKind
// ([RecurrencyKindEnumType], 0..1), validFrom (dateTime, 0..1), validTo
// (dateTime, 0..1), transactionId (identifierString[0..36], 0..1),
// maxOfflineDuration (integer, 0..1), invalidAfterOfflineDuration (boolean,
// 0..1), dynUpdateInterval (integer, 0..1), dynUpdateTime (dateTime, 0..1),
// priceScheduleSignature (string[0..256], 0..1), chargingSchedule
// ([ChargingScheduleType], 1..3) and customData ([CustomDataType], 0..1).
//
// The zero value ChargingProfileType{} is not valid.
//
// ChargingProfileType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.17
// ChargingProfileType.
type ChargingProfileType struct {
	id                          Integer
	stackLevel                  Integer
	chargingProfilePurpose      ChargingProfilePurposeEnumType
	chargingProfileKind         ChargingProfileKindEnumType
	recurrencyKind              *RecurrencyKindEnumType
	validFrom                   *DateTime
	validTo                     *DateTime
	transactionId               *IdentifierString36
	maxOfflineDuration          *Integer
	invalidAfterOfflineDuration *bool
	dynUpdateInterval           *Integer
	dynUpdateTime               *DateTime
	priceScheduleSignature      *String256
	chargingSchedule            []ChargingScheduleType
	customData                  *CustomDataType
}

// NewChargingProfileType creates a new [ChargingProfileType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - StackLevel is in the range "0 <= val" (section 2.17). A value out of the
//     range wraps [ErrInvalidValue].
//   - ChargingProfilePurpose is "Required" and is a
//     [ChargingProfilePurposeEnumType] value (sections 2.17 and 3.15). An
//     empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - ChargingProfileKind is "Required" and is a [ChargingProfileKindEnumType]
//     value (sections 2.17 and 3.14). An empty value wraps [ErrEmptyValue];
//     any other value wraps [ErrInvalidValue].
//   - RecurrencyKind, when set, is a [RecurrencyKindEnumType] value (section
//     3.84). An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - ChargingSchedule has 1 to 3 items (section 2.17, cardinality 1..3). An
//     empty list wraps ErrEmptyValue; more items wrap ErrInvalidValue.
//   - Each item of ChargingSchedule meets the rules of [ChargingScheduleType]
//     (section 2.19). The Field of each error starts with
//     "chargingSchedule[i].".
//   - ChargingSchedule has more than one item only when a valid
//     ChargingProfilePurpose is TxProfile (section 2.17): "Having multiple
//     chargingSchedules is only allowed for charging profiles of purpose
//     TxProfile". Otherwise the error wraps [ErrInvalidValue].
//   - The randomizedDelay of each item of ChargingSchedule, when set and not
//     zero, comes with ChargingProfilePurpose TxProfile or TxDefaultProfile
//     (section 2.19): "Only allowed for TxProfile and TxDefaultProfile".
//     Otherwise the error wraps [ErrInvalidValue], with the Field
//     "chargingSchedule[i].randomizedDelay".
func NewChargingProfileType(
	fields ChargingProfileTypeFields,
) (ChargingProfileType, error) {
	chargingProfile := ChargingProfileType{
		id:                     fields.Id,
		stackLevel:             fields.StackLevel,
		chargingProfilePurpose: fields.ChargingProfilePurpose,
		chargingProfileKind:    fields.ChargingProfileKind,
		recurrencyKind:         copyPointer(fields.RecurrencyKind),
		validFrom:              copyPointer(fields.ValidFrom),
		validTo:                copyPointer(fields.ValidTo),
		transactionId:          copyPointer(fields.TransactionId),
		maxOfflineDuration:     copyPointer(fields.MaxOfflineDuration),
		invalidAfterOfflineDuration: copyPointer(
			fields.InvalidAfterOfflineDuration,
		),
		dynUpdateInterval:      copyPointer(fields.DynUpdateInterval),
		dynUpdateTime:          copyPointer(fields.DynUpdateTime),
		priceScheduleSignature: copyPointer(fields.PriceScheduleSignature),
		chargingSchedule:       cloneList(fields.ChargingSchedule),
		customData:             copyPointer(fields.CustomData),
	}

	err := chargingProfile.validate()
	if err != nil {
		return ChargingProfileType{}, err
	}

	return chargingProfile, nil
}

// Id returns id (section 2.17).
func (c ChargingProfileType) Id() Integer {
	return c.id
}

// StackLevel returns stackLevel (section 2.17).
func (c ChargingProfileType) StackLevel() Integer {
	return c.stackLevel
}

// ChargingProfilePurpose returns chargingProfilePurpose (section 2.17).
func (c ChargingProfileType) ChargingProfilePurpose() ChargingProfilePurposeEnumType {
	return c.chargingProfilePurpose
}

// ChargingProfileKind returns chargingProfileKind (section 2.17).
func (c ChargingProfileType) ChargingProfileKind() ChargingProfileKindEnumType {
	return c.chargingProfileKind
}

// RecurrencyKind returns a copy of recurrencyKind (section 2.17), or nil if
// the field is absent.
func (c ChargingProfileType) RecurrencyKind() *RecurrencyKindEnumType {
	return copyPointer(c.recurrencyKind)
}

// ValidFrom returns a copy of validFrom (section 2.17), or nil if the field is
// absent.
func (c ChargingProfileType) ValidFrom() *DateTime {
	return copyPointer(c.validFrom)
}

// ValidTo returns a copy of validTo (section 2.17), or nil if the field is
// absent.
func (c ChargingProfileType) ValidTo() *DateTime {
	return copyPointer(c.validTo)
}

// TransactionId returns a copy of transactionId (section 2.17), or nil if the
// field is absent.
func (c ChargingProfileType) TransactionId() *IdentifierString36 {
	return copyPointer(c.transactionId)
}

// MaxOfflineDuration returns a copy of maxOfflineDuration (section 2.17), or
// nil if the field is absent.
func (c ChargingProfileType) MaxOfflineDuration() *Integer {
	return copyPointer(c.maxOfflineDuration)
}

// InvalidAfterOfflineDuration returns a copy of invalidAfterOfflineDuration
// (section 2.17), or nil if the field is absent.
func (c ChargingProfileType) InvalidAfterOfflineDuration() *bool {
	return copyPointer(c.invalidAfterOfflineDuration)
}

// DynUpdateInterval returns a copy of dynUpdateInterval (section 2.17), or nil
// if the field is absent.
func (c ChargingProfileType) DynUpdateInterval() *Integer {
	return copyPointer(c.dynUpdateInterval)
}

// DynUpdateTime returns a copy of dynUpdateTime (section 2.17), or nil if the
// field is absent.
func (c ChargingProfileType) DynUpdateTime() *DateTime {
	return copyPointer(c.dynUpdateTime)
}

// PriceScheduleSignature returns a copy of priceScheduleSignature (section
// 2.17), or nil if the field is absent.
func (c ChargingProfileType) PriceScheduleSignature() *String256 {
	return copyPointer(c.priceScheduleSignature)
}

// ChargingSchedule returns a copy of chargingSchedule (section 2.17). A change
// to the returned slice does not change the [ChargingProfileType].
func (c ChargingProfileType) ChargingSchedule() []ChargingScheduleType {
	return slices.Clone(c.chargingSchedule)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingProfileType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingProfileType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	ChargingProfileType{id: 10, stackLevel: 0,
//		chargingProfilePurpose: TxDefaultProfile,
//		chargingProfileKind: Absolute, chargingSchedule: [1 item]}
//
// The format may change between releases; do not parse it.
func (c ChargingProfileType) String() string {
	text := newClassText("ChargingProfileType")
	text.add("id", c.id.String())
	text.add("stackLevel", c.stackLevel.String())
	text.add("chargingProfilePurpose", c.chargingProfilePurpose.String())
	text.add("chargingProfileKind", c.chargingProfileKind.String())
	addOptional(text, "recurrencyKind", c.recurrencyKind)
	addOptional(text, "validFrom", c.validFrom)
	addOptional(text, "validTo", c.validTo)
	addOptional(text, "transactionId", c.transactionId)
	addOptional(text, "maxOfflineDuration", c.maxOfflineDuration)
	addOptionalBool(
		text, "invalidAfterOfflineDuration", c.invalidAfterOfflineDuration,
	)
	addOptional(text, "dynUpdateInterval", c.dynUpdateInterval)
	addOptional(text, "dynUpdateTime", c.dynUpdateTime)
	addOptional(text, "priceScheduleSignature", c.priceScheduleSignature)
	text.list(chargingScheduleField, len(c.chargingSchedule))
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ChargingProfileType] meets the rules of
// section 2.17 and of the sections of its fields. It returns nil for every
// value from [NewChargingProfileType]. validate never panics.
func (c ChargingProfileType) validate() error {
	return errors.Join(
		integerRange(
			"stackLevel",
			nonNegativeType,
			nonNegativeRule,
			chargingProfileSection,
			&c.stackLevel,
			minNonNegative,
			math.MaxInt32,
		),
		requiredEnum(
			"chargingProfilePurpose",
			"ChargingProfilePurposeEnumType",
			c.chargingProfilePurpose,
			chargingProfilePurposeRule,
			chargingProfileSection,
			"Enumerations 3.15",
		),
		requiredEnum(
			"chargingProfileKind",
			"ChargingProfileKindEnumType",
			c.chargingProfileKind,
			chargingProfileKindRule,
			chargingProfileSection,
			"Enumerations 3.14",
		),
		optionalEnum(
			"recurrencyKind",
			"RecurrencyKindEnumType",
			c.recurrencyKind,
			"Enumerations 3.84",
		),
		c.checkChargingScheduleCount(),
		classItems(chargingScheduleField, c.chargingSchedule),
		c.checkSchedulesPurpose(),
		c.checkRandomizedDelay(),
	)
}

// checkChargingScheduleCount reports whether chargingSchedule has 1 to 3 items
// (cardinality 1..3).
func (c ChargingProfileType) checkChargingScheduleCount() error {
	count := len(c.chargingSchedule)
	if count == noLength {
		return emptyValue(
			chargingScheduleField,
			scheduleTypeName,
			chargingScheduleRule,
			chargingProfileSection,
		)
	}

	return maxItems(
		chargingScheduleField,
		scheduleTypeName,
		chargingScheduleRule,
		chargingProfileSection,
		count,
		chargingScheduleMax,
	)
}

// checkSchedulesPurpose reports whether the profile has more than one
// chargingSchedule only when its purpose is TxProfile (section 2.17).
func (c ChargingProfileType) checkSchedulesPurpose() error {
	count := len(c.chargingSchedule)
	if count <= singleSchedule || !c.chargingProfilePurpose.IsValid() ||
		c.chargingProfilePurpose == ChargingProfilePurposeEnumTypeTxProfile {
		return nil
	}

	return invalidValue(
		chargingScheduleField,
		scheduleTypeName,
		itemCount(count),
		chargingScheduleRule,
		chargingProfileSection,
	)
}

// checkRandomizedDelay reports whether each chargingSchedule sets a
// randomizedDelay other than zero only when the purpose of the profile is
// TxProfile or TxDefaultProfile (section 2.19).
func (c ChargingProfileType) checkRandomizedDelay() error {
	if !c.chargingProfilePurpose.IsValid() ||
		c.chargingProfilePurpose == ChargingProfilePurposeEnumTypeTxProfile ||
		c.chargingProfilePurpose ==
			ChargingProfilePurposeEnumTypeTxDefaultProfile {
		return nil
	}

	errs := make([]error, noLength, len(c.chargingSchedule))

	for index, schedule := range c.chargingSchedule {
		delay := schedule.randomizedDelay
		if delay != nil && delay.Value() != minNonNegative {
			errs = append(errs, invalidValue(
				listItemField(chargingScheduleField, index)+
					".randomizedDelay",
				nonNegativeType,
				delay.String(),
				randomizedDelayRule,
				chargingScheduleSection,
			))
		}
	}

	return errors.Join(errs...)
}
