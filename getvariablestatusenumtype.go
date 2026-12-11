package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GetVariableStatusEnumType("")

// GetVariableStatusEnumType is the OCPP 2.1 enumeration
// GetVariableStatusEnumType.
//
// Part 2 says that GetVariableStatusEnumType is used by:
// getVariables:GetVariablesResponse.GetVariableResultType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.49
// GetVariableStatusEnumType.
type GetVariableStatusEnumType string

// [GetVariableStatusEnumType] values, as defined in OCPP 2.1 Edition 2, Part
// 2, Enumerations, section 3.49.
const (
	// GetVariableStatusEnumTypeAccepted is "Accepted": "Variable successfully
	// retrieved."
	GetVariableStatusEnumTypeAccepted GetVariableStatusEnumType = "Accepted"
	// GetVariableStatusEnumTypeRejected is "Rejected": "Request is rejected."
	GetVariableStatusEnumTypeRejected GetVariableStatusEnumType = "Rejected"
	// GetVariableStatusEnumTypeUnknownComponent is "UnknownComponent":
	// "Component is not known."
	GetVariableStatusEnumTypeUnknownComponent GetVariableStatusEnumType = "UnknownComponent"
	// GetVariableStatusEnumTypeUnknownVariable is "UnknownVariable": "Variable
	// is not known."
	GetVariableStatusEnumTypeUnknownVariable GetVariableStatusEnumType = "UnknownVariable"
	// GetVariableStatusEnumTypeNotSupportedAttributeType is
	// "NotSupportedAttributeType": "The AttributeType is not supported."
	GetVariableStatusEnumTypeNotSupportedAttributeType GetVariableStatusEnumType = "NotSupportedAttributeType"
)

// IsValid reports whether the value is one of the [GetVariableStatusEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.49.
func (g GetVariableStatusEnumType) IsValid() bool {
	switch g {
	case GetVariableStatusEnumTypeAccepted,
		GetVariableStatusEnumTypeRejected,
		GetVariableStatusEnumTypeUnknownComponent,
		GetVariableStatusEnumTypeUnknownVariable,
		GetVariableStatusEnumTypeNotSupportedAttributeType:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (g GetVariableStatusEnumType) String() string {
	return string(g)
}

// ParseGetVariableStatusEnumType returns the [GetVariableStatusEnumType] whose
// value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.49. The match is case-sensitive and input is not
// trimmed. For example, ParseGetVariableStatusEnumType("Accepted") returns
// GetVariableStatusEnumTypeAccepted, but
// ParseGetVariableStatusEnumType("accepted") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     GetVariableStatusEnumType values of section 3.49.
func ParseGetVariableStatusEnumType(
	input string,
) (GetVariableStatusEnumType, error) {
	return parseEnum[GetVariableStatusEnumType](
		input,
		"GetVariableStatusEnumType",
		"Enumerations 3.49",
	)
}
