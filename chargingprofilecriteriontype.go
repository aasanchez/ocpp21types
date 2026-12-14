package ocpp21types

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingProfileCriterionType)(nil)

const (
	// chargingProfileCriterionSection is the section of Part 2 that defines
	// ChargingProfileCriterionType.
	chargingProfileCriterionSection = "Datatypes 2.16"
	// chargingLimitSourceRule is the description of chargingLimitSource in
	// section 2.16, with its cardinality.
	chargingLimitSourceRule = "Optional. For which charging limit sources, " +
		"charging profiles SHALL be reported. If omitted, the Charging " +
		"Station SHALL not filter on chargingLimitSource. Values defined " +
		"in Appendix as ChargingLimitSourceEnumStringType. [cardinality " +
		"0..4]"
	// chargingLimitSourceField is the spec name of the field
	// chargingLimitSource.
	chargingLimitSourceField = "chargingLimitSource"
	// chargingLimitSourceMax is the most items chargingLimitSource can hold
	// (cardinality 0..4).
	chargingLimitSourceMax = 4
)

// ChargingProfileCriterionTypeFields holds the validated fields of a
// [ChargingProfileCriterionType] (section 2.16). Build each field with its own
// constructor; [NewChargingProfileCriterionType] checks them.
type ChargingProfileCriterionTypeFields struct {
	// ChargingProfilePurpose is chargingProfilePurpose,
	// [ChargingProfilePurposeEnumType], 0..1 (section 3.15). Spec: "Optional.
	// Defines the purpose of the schedule transferred by this profile" Set it
	// to nil to leave the field absent.
	ChargingProfilePurpose *ChargingProfilePurposeEnumType
	// StackLevel is stackLevel, integer, 0 <= val, 0..1. Spec: "Optional. Value
	// determining level in hierarchy stack of profiles. Higher values have
	// precedence over lower values. Lowest level is 0." Set it to nil to leave
	// the field absent.
	StackLevel *Integer
	// ChargingProfileId is chargingProfileId, integer, 0..*. Spec: "Optional.
	// List of all the chargingProfileIds requested. Any ChargingProfile that
	// matches one of these profiles will be reported. If omitted, the Charging
	// Station SHALL not filter on chargingProfileId. This field SHALL NOT
	// contain more ids than set in ChargingProfileEntries.maxLimit" Set it to
	// nil to leave the field absent; an empty list also leaves it absent.
	ChargingProfileId []Integer
	// ChargingLimitSource is chargingLimitSource, string[0..20], 0..4. Spec:
	// "Optional. For which charging limit sources, charging profiles SHALL be
	// reported. If omitted, the Charging Station SHALL not filter on
	// chargingLimitSource. Values defined in Appendix as
	// ChargingLimitSourceEnumStringType." The ChargingLimitSourceEnumStringType
	// constants, such as [ChargingLimitSourceEnumStringTypeEMS], hold those
	// values. Other values are allowed. Set it to nil to leave the field
	// absent; an empty list also leaves it absent.
	ChargingLimitSource []String20
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingProfileCriterionType is the OCPP 2.1 class
// ChargingProfileCriterionType: "A ChargingProfileCriterionType is a filter
// for charging profiles to be selected by a GetChargingProfilesRequest."
//
// Fields: chargingProfilePurpose ([ChargingProfilePurposeEnumType], 0..1),
// stackLevel (integer, 0 <= val, 0..1), chargingProfileId (integer, 0..*),
// chargingLimitSource (string[0..20], 0..4) and customData ([CustomDataType],
// 0..1).
//
// The zero value ChargingProfileCriterionType{} is valid.
//
// ChargingProfileCriterionType holds a list, so == does not compile for it.
// Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.16
// ChargingProfileCriterionType.
type ChargingProfileCriterionType struct {
	chargingProfilePurpose *ChargingProfilePurposeEnumType
	stackLevel             *Integer
	chargingProfileId      []Integer
	chargingLimitSource    []String20
	customData             *CustomDataType
}

// NewChargingProfileCriterionType creates a new [ChargingProfileCriterionType]
// from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - ChargingProfilePurpose, when set, is a [ChargingProfilePurposeEnumType]
//     value (section 3.15). An empty value wraps [ErrEmptyValue]; any other
//     value wraps [ErrInvalidValue].
//   - StackLevel, when set, is in the range "0 <= val" (section 2.16). A value
//     out of the range wraps [ErrInvalidValue].
//   - ChargingLimitSource has at most 4 items (section 2.16, cardinality
//     0..4). More items wrap ErrInvalidValue.
func NewChargingProfileCriterionType(
	fields ChargingProfileCriterionTypeFields,
) (ChargingProfileCriterionType, error) {
	chargingProfileCriterion := ChargingProfileCriterionType{
		chargingProfilePurpose: copyPointer(fields.ChargingProfilePurpose),
		stackLevel:             copyPointer(fields.StackLevel),
		chargingProfileId:      cloneList(fields.ChargingProfileId),
		chargingLimitSource:    cloneList(fields.ChargingLimitSource),
		customData:             copyPointer(fields.CustomData),
	}

	err := chargingProfileCriterion.validate()
	if err != nil {
		return ChargingProfileCriterionType{}, err
	}

	return chargingProfileCriterion, nil
}

// ChargingProfilePurpose returns a copy of chargingProfilePurpose (section
// 2.16), or nil if the field is absent.
func (c ChargingProfileCriterionType) ChargingProfilePurpose() *ChargingProfilePurposeEnumType {
	return copyPointer(c.chargingProfilePurpose)
}

// StackLevel returns a copy of stackLevel (section 2.16), or nil if the field
// is absent.
func (c ChargingProfileCriterionType) StackLevel() *Integer {
	return copyPointer(c.stackLevel)
}

// ChargingProfileId returns a copy of chargingProfileId (section 2.16), or nil
// if the field is absent. A change to the returned slice does not change the
// [ChargingProfileCriterionType].
func (c ChargingProfileCriterionType) ChargingProfileId() []Integer {
	return slices.Clone(c.chargingProfileId)
}

// ChargingLimitSource returns a copy of chargingLimitSource (section 2.16), or
// nil if the field is absent. A change to the returned slice does not change
// the [ChargingProfileCriterionType].
func (c ChargingProfileCriterionType) ChargingLimitSource() []String20 {
	return slices.Clone(c.chargingLimitSource)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingProfileCriterionType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingProfileCriterionType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name, and a list only by its length. For example:
//
//	ChargingProfileCriterionType{chargingProfilePurpose: TxProfile,
//		stackLevel: 0, chargingProfileId: [2 items]}
//
// The format may change between releases; do not parse it.
func (c ChargingProfileCriterionType) String() string {
	text := newClassText("ChargingProfileCriterionType")
	addOptional(text, "chargingProfilePurpose", c.chargingProfilePurpose)
	addOptional(text, "stackLevel", c.stackLevel)
	text.list("chargingProfileId", len(c.chargingProfileId))
	text.list(chargingLimitSourceField, len(c.chargingLimitSource))
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ChargingProfileCriterionType] meets the rules
// of section 2.16 and of the sections of its fields. It returns nil for every
// value from [NewChargingProfileCriterionType]. validate never panics.
func (c ChargingProfileCriterionType) validate() error {
	return errors.Join(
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
			chargingProfileCriterionSection,
			c.stackLevel,
			minNonNegative,
			math.MaxInt32,
		),
		maxItems(
			chargingLimitSourceField,
			"string[0..20]",
			chargingLimitSourceRule,
			chargingProfileCriterionSection,
			len(c.chargingLimitSource),
			chargingLimitSourceMax,
		),
	)
}
