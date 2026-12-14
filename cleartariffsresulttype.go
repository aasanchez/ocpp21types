package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ClearTariffsResultType)(nil)

const (
	// clearTariffsResultSection is the section of Part 2 that defines
	// ClearTariffsResultType.
	clearTariffsResultSection = "Datatypes 2.24"
	// statusRule is the description of status in section 2.24.
	statusRule = "Required."
)

// ClearTariffsResultTypeFields holds the validated fields of a
// [ClearTariffsResultType] (section 2.24). Build each field with its own
// constructor; [NewClearTariffsResultType] checks them.
type ClearTariffsResultTypeFields struct {
	// TariffId is tariffId, string[0..60], 0..1. Spec: "Optional. Id of tariff
	// for which status is reported. If no tariffs were found, then this field
	// is absent, and status will be NoTariff." Set it to nil to leave the field
	// absent.
	TariffId *String60
	// Status is status, [TariffClearStatusEnumType], 1..1 (section 3.97). Spec:
	// "Required."
	Status TariffClearStatusEnumType
	// StatusInfo is statusInfo, [StatusInfoType], 0..1 (section 2.93). Spec:
	// "Optional. Additional info on status" Set it to nil to leave the field
	// absent.
	StatusInfo *StatusInfoType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ClearTariffsResultType is the OCPP 2.1 class ClearTariffsResultType. Section
// 2.24 gives it no description.
//
// Fields: tariffId (string[0..60], 0..1), status ([TariffClearStatusEnumType],
// 1..1), statusInfo ([StatusInfoType], 0..1) and customData ([CustomDataType],
// 0..1).
//
// The zero value ClearTariffsResultType{} is not valid.
//
// Do not compare two ClearTariffsResultType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.24
// ClearTariffsResultType.
type ClearTariffsResultType struct {
	tariffId   *String60
	status     TariffClearStatusEnumType
	statusInfo *StatusInfoType
	customData *CustomDataType
}

// NewClearTariffsResultType creates a new [ClearTariffsResultType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Status is "Required" and is a [TariffClearStatusEnumType] value
//     (sections 2.24 and 3.97). An empty value wraps [ErrEmptyValue]; any
//     other value wraps [ErrInvalidValue].
func NewClearTariffsResultType(
	fields ClearTariffsResultTypeFields,
) (ClearTariffsResultType, error) {
	clearTariffsResult := ClearTariffsResultType{
		tariffId:   copyPointer(fields.TariffId),
		status:     fields.Status,
		statusInfo: copyPointer(fields.StatusInfo),
		customData: copyPointer(fields.CustomData),
	}

	err := clearTariffsResult.validate()
	if err != nil {
		return ClearTariffsResultType{}, err
	}

	return clearTariffsResult, nil
}

// TariffId returns a copy of tariffId (section 2.24), or nil if the field is
// absent.
func (c ClearTariffsResultType) TariffId() *String60 {
	return copyPointer(c.tariffId)
}

// Status returns status (section 2.24).
func (c ClearTariffsResultType) Status() TariffClearStatusEnumType {
	return c.status
}

// StatusInfo returns a copy of statusInfo (section 2.24), or nil if the field
// is absent.
func (c ClearTariffsResultType) StatusInfo() *StatusInfoType {
	return copyPointer(c.statusInfo)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ClearTariffsResultType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ClearTariffsResultType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	ClearTariffsResultType{tariffId: T-2026, status: Accepted}
//
// The format may change between releases; do not parse it.
func (c ClearTariffsResultType) String() string {
	text := newClassText("ClearTariffsResultType")
	addOptional(text, "tariffId", c.tariffId)
	text.add("status", c.status.String())
	addOptional(text, "statusInfo", c.statusInfo)
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ClearTariffsResultType] meets the rules of
// section 2.24 and of the sections of its fields. It returns nil for every
// value from [NewClearTariffsResultType]. validate never panics.
func (c ClearTariffsResultType) validate() error {
	return requiredEnum(
		"status",
		"TariffClearStatusEnumType",
		c.status,
		statusRule,
		clearTariffsResultSection,
		"Enumerations 3.97",
	)
}
