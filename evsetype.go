package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*EVSEType)(nil)

const (
	// evseSection is the section of Part 2 that defines EVSEType.
	evseSection = "Datatypes 2.47"
	// evseIdRule is the description of id in section 2.47. It states the
	// rule that id is greater than 0.
	evseIdRule = "Required. EVSE Identifier. This contains a number (> 0) " +
		"designating an EVSE of the Charging Station."
	// minEvseId is the smallest id that evseIdRule allows.
	minEvseId = 1
)

// EVSETypeFields holds the validated fields of an [EVSEType] (section 2.47).
// Build each field with its own constructor; [NewEVSEType] checks them.
type EVSETypeFields struct {
	// Id is id, integer, 0 <= val, 1..1. Spec: "Required. EVSE Identifier. This
	// contains a number (> 0) designating an EVSE of the Charging Station."
	Id Integer
	// ConnectorId is connectorId, integer, 0 <= val, 0..1. Spec: "Optional. An
	// id to designate a specific connector (on an EVSE) by connector index
	// number." Set it to nil to leave the field absent.
	ConnectorId *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// EVSEType is the OCPP 2.1 class EVSEType: "Electric Vehicle Supply
// Equipment"
//
// Fields: id (integer, 0 <= val, 1..1), connectorId (integer, 0 <= val,
// 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value EVSEType{} is not valid: its id is 0, and section 2.47
// requires a number greater than 0.
//
// Do not compare two EVSEType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.47 EVSEType.
type EVSEType struct {
	id          Integer
	connectorId *Integer
	customData  *CustomDataType
}

// NewEVSEType creates a new [EVSEType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - Id is greater than 0. Section 2.47: "This contains a number (> 0)
//     designating an EVSE of the Charging Station." The field type,
//     "integer, 0 <= val", allows 0; the description is stricter, and the
//     spec wins with the stricter rule.
//   - ConnectorId, when present, is 0 or more (integer, 0 <= val).
func NewEVSEType(fields EVSETypeFields) (EVSEType, error) {
	evse := EVSEType{
		id:          fields.Id,
		connectorId: copyPointer(fields.ConnectorId),
		customData:  copyPointer(fields.CustomData),
	}

	err := evse.validate()
	if err != nil {
		return EVSEType{}, err
	}

	return evse, nil
}

// Id returns id (section 2.47), a number greater than 0.
func (e EVSEType) Id() Integer {
	return e.id
}

// ConnectorId returns a copy of connectorId (section 2.47), or nil if the
// field is absent.
func (e EVSEType) ConnectorId() *Integer {
	return copyPointer(e.connectorId)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (e EVSEType) CustomData() *CustomDataType {
	return copyPointer(e.customData)
}

// String returns a text form of the [EVSEType] for debugging. It lists each
// field that is set, in spec order, under its spec field name. For example:
//
//	EVSEType{id: 1, connectorId: 2}
//
// The format may change between releases; do not parse it.
func (e EVSEType) String() string {
	text := newClassText("EVSEType")
	text.add("id", e.id.String())
	addOptional(text, "connectorId", e.connectorId)
	addOptional(text, "customData", e.customData)

	return text.String()
}

// validate reports whether the [EVSEType] meets the rules of section 2.47.
// It returns nil for every value from [NewEVSEType]. For the zero value
// EVSEType{}, whose id is 0, it returns the *ValidationError of id. A
// constructor that takes an EVSEType calls validate to reject the zero
// value. validate never panics.
func (e EVSEType) validate() error {
	errs := []error{integerRange(
		"connectorId",
		nonNegativeType,
		nonNegativeRule,
		evseSection,
		e.connectorId,
		minNonNegative,
		math.MaxInt32,
	)}

	if e.id.Value() < minEvseId {
		errs = append(errs, invalidValue(
			"id",
			nonNegativeType,
			e.id.String(),
			evseIdRule,
			evseSection,
		))
	}

	return errors.Join(errs...)
}
