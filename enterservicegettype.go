//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*EnterServiceGetType)(nil)

// EnterServiceGetTypeFields holds the validated fields of an
// [EnterServiceGetType] (section 2.38). Build each field with its own
// constructor; [NewEnterServiceGetType] checks them.
type EnterServiceGetTypeFields struct {
	// Id is id, identifierString[0..36], 1..1. Spec: "Required. Id of setting"
	Id IdentifierString36
	// EnterService is enterService, [EnterServiceType], 1..1 (section 2.39).
	// Spec: "Required. Enter Service settings"
	EnterService EnterServiceType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// EnterServiceGetType is the OCPP 2.1 class EnterServiceGetType. Section 2.38
// gives it no description.
//
// Fields: id (identifierString[0..36], 1..1), enterService
// ([EnterServiceType], 1..1) and customData ([CustomDataType], 0..1).
//
// The zero value EnterServiceGetType{} is valid.
//
// Do not compare two EnterServiceGetType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.38
// EnterServiceGetType.
type EnterServiceGetType struct {
	id           IdentifierString36
	enterService EnterServiceType
	customData   *CustomDataType
}

// NewEnterServiceGetType creates a new [EnterServiceGetType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - EnterService meets the rules of [EnterServiceType] (section 2.39). The
//     Field of its error starts with "enterService.".
func NewEnterServiceGetType(
	fields EnterServiceGetTypeFields,
) (EnterServiceGetType, error) {
	enterServiceGet := EnterServiceGetType{
		id:           fields.Id,
		enterService: fields.EnterService,
		customData:   copyPointer(fields.CustomData),
	}

	err := enterServiceGet.validate()
	if err != nil {
		return EnterServiceGetType{}, err
	}

	return enterServiceGet, nil
}

// Id returns id (section 2.38).
func (e EnterServiceGetType) Id() IdentifierString36 {
	return e.id
}

// EnterService returns enterService (section 2.38).
func (e EnterServiceGetType) EnterService() EnterServiceType {
	return e.enterService
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (e EnterServiceGetType) CustomData() *CustomDataType {
	return copyPointer(e.customData)
}

// String returns a text form of the [EnterServiceGetType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	EnterServiceGetType{id: setting-1,
//		enterService: EnterServiceType{priority: 0, highVoltage: 253,
//		lowVoltage: 207, highFreq: 50.1, lowFreq: 47.5}}
//
// The format may change between releases; do not parse it.
func (e EnterServiceGetType) String() string {
	text := newClassText("EnterServiceGetType")
	text.add("id", e.id.String())
	text.add("enterService", e.enterService.String())
	addOptional(text, "customData", e.customData)

	return text.String()
}

// validate reports whether the [EnterServiceGetType] meets the rules of
// section 2.38 and of the sections of its fields. It returns nil for every
// value from [NewEnterServiceGetType]. validate never panics.
func (e EnterServiceGetType) validate() error {
	return inField("enterService", e.enterService.validate())
}
