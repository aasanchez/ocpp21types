package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ClearChargingProfileType)(nil)

// clearChargingProfileSection is the section of Part 2 that defines
// ClearChargingProfileType.
const clearChargingProfileSection = "Datatypes 2.22"

// ClearChargingProfileTypeFields holds the validated fields of a
// [ClearChargingProfileType] (section 2.22). Build each field with its own
// constructor; [NewClearChargingProfileType] checks them.
type ClearChargingProfileTypeFields struct {
	// EvseId is evseId, integer, 0 <= val, 0..1. Spec: "Optional. Specifies the
	// id of the EVSE for which to clear charging profiles. An evseId of zero
	// (0) specifies the charging profile for the overall Charging Station.
	// Absence of this parameter means the clearing applies to all charging
	// profiles that match the other criteria in the request." Set it to nil to
	// leave the field absent.
	EvseId *Integer
	// ChargingProfilePurpose is chargingProfilePurpose,
	// [ChargingProfilePurposeEnumType], 0..1 (section 3.15). Spec: "Optional.
	// Specifies to purpose of the charging profiles that will be cleared, if
	// they meet the other criteria in the request." Set it to nil to leave the
	// field absent.
	ChargingProfilePurpose *ChargingProfilePurposeEnumType
	// StackLevel is stackLevel, integer, 0 <= val, 0..1. Spec: "Optional.
	// Specifies the stackLevel for which charging profiles will be cleared, if
	// they meet the other criteria in the request." Set it to nil to leave the
	// field absent.
	StackLevel *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ClearChargingProfileType is the OCPP 2.1 class ClearChargingProfileType: "A
// ClearChargingProfileType is a filter for charging profiles to be cleared by
// ClearChargingProfileRequest."
//
// Fields: evseId (integer, 0 <= val, 0..1), chargingProfilePurpose
// ([ChargingProfilePurposeEnumType], 0..1), stackLevel (integer, 0 <= val,
// 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value ClearChargingProfileType{} is valid.
//
// Do not compare two ClearChargingProfileType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.22
// ClearChargingProfileType.
type ClearChargingProfileType struct {
	evseId                 *Integer
	chargingProfilePurpose *ChargingProfilePurposeEnumType
	stackLevel             *Integer
	customData             *CustomDataType
}

// NewClearChargingProfileType creates a new [ClearChargingProfileType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - EvseId, when set, is in the range "0 <= val" (section 2.22). A value out
//     of the range wraps [ErrInvalidValue].
//   - ChargingProfilePurpose, when set, is a [ChargingProfilePurposeEnumType]
//     value (section 3.15). An empty value wraps [ErrEmptyValue]; any other
//     value wraps [ErrInvalidValue].
//   - StackLevel, when set, is in the range "0 <= val" (section 2.22). A value
//     out of the range wraps [ErrInvalidValue].
func NewClearChargingProfileType(
	fields ClearChargingProfileTypeFields,
) (ClearChargingProfileType, error) {
	clearChargingProfile := ClearChargingProfileType{
		evseId:                 copyPointer(fields.EvseId),
		chargingProfilePurpose: copyPointer(fields.ChargingProfilePurpose),
		stackLevel:             copyPointer(fields.StackLevel),
		customData:             copyPointer(fields.CustomData),
	}

	err := clearChargingProfile.validate()
	if err != nil {
		return ClearChargingProfileType{}, err
	}

	return clearChargingProfile, nil
}

// EvseId returns a copy of evseId (section 2.22), or nil if the field is
// absent.
func (c ClearChargingProfileType) EvseId() *Integer {
	return copyPointer(c.evseId)
}

// ChargingProfilePurpose returns a copy of chargingProfilePurpose (section
// 2.22), or nil if the field is absent.
func (c ClearChargingProfileType) ChargingProfilePurpose() *ChargingProfilePurposeEnumType {
	return copyPointer(c.chargingProfilePurpose)
}

// StackLevel returns a copy of stackLevel (section 2.22), or nil if the field
// is absent.
func (c ClearChargingProfileType) StackLevel() *Integer {
	return copyPointer(c.stackLevel)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ClearChargingProfileType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ClearChargingProfileType] for debugging.
// It lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	ClearChargingProfileType{evseId: 1,
//		chargingProfilePurpose: TxDefaultProfile}
//
// The format may change between releases; do not parse it.
func (c ClearChargingProfileType) String() string {
	text := newClassText("ClearChargingProfileType")
	addOptional(text, "evseId", c.evseId)
	addOptional(text, "chargingProfilePurpose", c.chargingProfilePurpose)
	addOptional(text, "stackLevel", c.stackLevel)
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ClearChargingProfileType] meets the rules of
// section 2.22 and of the sections of its fields. It returns nil for every
// value from [NewClearChargingProfileType]. validate never panics.
func (c ClearChargingProfileType) validate() error {
	return errors.Join(
		integerRange(
			"evseId",
			nonNegativeType,
			nonNegativeRule,
			clearChargingProfileSection,
			c.evseId,
			minNonNegative,
			math.MaxInt32,
		),
		optionalEnum(
			"chargingProfilePurpose",
			"ChargingProfilePurposeEnumType",
			c.chargingProfilePurpose,
			"Enumerations 3.15",
		),
		integerRange(
			"stackLevel",
			nonNegativeType,
			nonNegativeRule,
			clearChargingProfileSection,
			c.stackLevel,
			minNonNegative,
			math.MaxInt32,
		),
	)
}
