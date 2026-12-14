package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TariffAssignmentType)(nil)

const (
	// tariffAssignmentSection is the section of Part 2 that defines
	// TariffAssignmentType.
	tariffAssignmentSection = "Datatypes 2.95"
	// tariffKindRule is the description of tariffKind in section 2.95.
	tariffKindRule = "Required. Kind of tariff (driver/default)"
)

// TariffAssignmentTypeFields holds the validated fields of a
// [TariffAssignmentType] (section 2.95). Build each field with its own
// constructor; [NewTariffAssignmentType] checks them.
type TariffAssignmentTypeFields struct {
	// TariffId is tariffId, string[0..60], 1..1. Spec: "Required. Tariff id."
	TariffId String60
	// TariffKind is tariffKind, [TariffKindEnumType], 1..1 (section 3.100).
	// Spec: "Required. Kind of tariff (driver/default)"
	TariffKind TariffKindEnumType
	// ValidFrom is validFrom, dateTime, 0..1. Spec: "Optional. Date/time when
	// this tariff become active." Set it to nil to leave the field absent.
	ValidFrom *DateTime
	// EvseIds is evseIds, integer, 0 <= val, 0..*. Spec: "Optional." Set it to
	// nil to leave the field absent; an empty list also leaves it absent.
	EvseIds []Integer //nolint:revive // Spec name evseIds (CONTRIBUTING.md, "Naming").
	// IdTokens is idTokens, identifierString[0..255], 0..*. Spec: "Optional.
	// IdTokens related to tariff" Set it to nil to leave the field absent; an
	// empty list also leaves it absent.
	IdTokens []IdentifierString255
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TariffAssignmentType is the OCPP 2.1 class TariffAssignmentType: "Shows
// assignment of tariffs to EVSE or IdToken."
//
// Fields: tariffId (string[0..60], 1..1), tariffKind ([TariffKindEnumType],
// 1..1), validFrom (dateTime, 0..1), evseIds (integer, 0 <= val, 0..*),
// idTokens (identifierString[0..255], 0..*) and customData ([CustomDataType],
// 0..1).
//
// The zero value TariffAssignmentType{} is not valid.
//
// TariffAssignmentType holds a list, so == does not compile for it. Compare
// the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.95
// TariffAssignmentType.
type TariffAssignmentType struct {
	tariffId   String60
	tariffKind TariffKindEnumType
	validFrom  *DateTime
	evseIds    []Integer //nolint:revive // Spec name evseIds (CONTRIBUTING.md, "Naming").
	idTokens   []IdentifierString255
	customData *CustomDataType
}

// NewTariffAssignmentType creates a new [TariffAssignmentType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - TariffKind is "Required" and is a [TariffKindEnumType] value (sections
//     2.95 and 3.100). An empty value wraps [ErrEmptyValue]; any other value
//     wraps [ErrInvalidValue].
//   - Each item of EvseIds is at least 0 ("integer, 0 <= val", section 2.95).
//     A smaller value wraps [ErrInvalidValue].
func NewTariffAssignmentType(
	fields TariffAssignmentTypeFields,
) (TariffAssignmentType, error) {
	tariffAssignment := TariffAssignmentType{
		tariffId:   fields.TariffId,
		tariffKind: fields.TariffKind,
		validFrom:  copyPointer(fields.ValidFrom),
		evseIds:    cloneList(fields.EvseIds),
		idTokens:   cloneList(fields.IdTokens),
		customData: copyPointer(fields.CustomData),
	}

	err := tariffAssignment.validate()
	if err != nil {
		return TariffAssignmentType{}, err
	}

	return tariffAssignment, nil
}

// TariffId returns tariffId (section 2.95).
func (t TariffAssignmentType) TariffId() String60 {
	return t.tariffId
}

// TariffKind returns tariffKind (section 2.95).
func (t TariffAssignmentType) TariffKind() TariffKindEnumType {
	return t.tariffKind
}

// ValidFrom returns a copy of validFrom (section 2.95), or nil if the field is
// absent.
func (t TariffAssignmentType) ValidFrom() *DateTime {
	return copyPointer(t.validFrom)
}

// EvseIds returns a copy of evseIds (section 2.95), or nil if the field is
// absent. A change to the returned slice does not change the
// [TariffAssignmentType].
func (t TariffAssignmentType) EvseIds() []Integer { //nolint:revive // Spec name evseIds (CONTRIBUTING.md, "Naming").
	return slices.Clone(t.evseIds)
}

// IdTokens returns a copy of idTokens (section 2.95), or nil if the field is
// absent. A change to the returned slice does not change the
// [TariffAssignmentType].
func (t TariffAssignmentType) IdTokens() []IdentifierString255 {
	return slices.Clone(t.idTokens)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TariffAssignmentType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TariffAssignmentType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	TariffAssignmentType{tariffId: T-2026, tariffKind: DefaultTariff,
//		evseIds: [2 items]}
//
// The format may change between releases; do not parse it.
func (t TariffAssignmentType) String() string {
	text := newClassText("TariffAssignmentType")
	text.add("tariffId", t.tariffId.String())
	text.add("tariffKind", t.tariffKind.String())
	addOptional(text, "validFrom", t.validFrom)
	text.list("evseIds", len(t.evseIds))
	text.list("idTokens", len(t.idTokens))
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TariffAssignmentType] meets the rules of
// section 2.95 and of the sections of its fields. It returns nil for every
// value from [NewTariffAssignmentType]. validate never panics.
func (t TariffAssignmentType) validate() error {
	return errors.Join(
		requiredEnum(
			"tariffKind",
			"TariffKindEnumType",
			t.tariffKind,
			tariffKindRule,
			tariffAssignmentSection,
			"Enumerations 3.100",
		),
		nonNegativeItems("evseIds", tariffAssignmentSection, t.evseIds),
	)
}
