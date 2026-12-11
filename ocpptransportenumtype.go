package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = OCPPTransportEnumType("")

// OCPPTransportEnumType is the OCPP 2.1 enumeration OCPPTransportEnumType:
// "Enumeration of OCPP transport mechanisms. SOAP is currently not a valid
// value for OCPP 2.0."
//
// Part 2 says that OCPPTransportEnumType is used by:
// setNetworkProfile:SetNetworkProfileRequest.NetworkConnectionProfileType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec. IsValid accepts SOAP, because the table of
// section 3.72 and the JSON schemas list it.
// [NewNetworkConnectionProfileType] checks the sentence "SOAP is currently
// not a valid value for OCPP 2.0."
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.72
// OCPPTransportEnumType.
type OCPPTransportEnumType string

// [OCPPTransportEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.72.
const (
	// OCPPTransportEnumTypeSOAP is "SOAP": "Use SOAP for transport of OCPP
	// PDU’s"
	OCPPTransportEnumTypeSOAP OCPPTransportEnumType = "SOAP"
	// OCPPTransportEnumTypeJSON is "JSON": "Use JSON over WebSockets for
	// transport of OCPP PDU’s"
	OCPPTransportEnumTypeJSON OCPPTransportEnumType = "JSON"
)

// IsValid reports whether the value is one of the [OCPPTransportEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.72.
func (o OCPPTransportEnumType) IsValid() bool {
	switch o {
	case OCPPTransportEnumTypeSOAP,
		OCPPTransportEnumTypeJSON:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (o OCPPTransportEnumType) String() string {
	return string(o)
}

// ParseOCPPTransportEnumType returns the [OCPPTransportEnumType] whose value
// is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.72. The match is case-sensitive and input is not trimmed. For
// example, ParseOCPPTransportEnumType("SOAP") returns
// OCPPTransportEnumTypeSOAP, but ParseOCPPTransportEnumType("soap") returns an
// error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     OCPPTransportEnumType values of section 3.72.
func ParseOCPPTransportEnumType(
	input string,
) (OCPPTransportEnumType, error) {
	return parseEnum[OCPPTransportEnumType](
		input,
		"OCPPTransportEnumType",
		"Enumerations 3.72",
	)
}
