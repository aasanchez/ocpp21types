package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = OCPPVersionEnumType("")

// OCPPVersionEnumType is the OCPP 2.1 enumeration OCPPVersionEnumType:
// "Enumeration of OCPP versions."
//
// Part 2 says that OCPPVersionEnumType is used by:
// setNetworkProfile:SetNetworkProfileRequest.NetworkConnectionProfileType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.73
// OCPPVersionEnumType.
type OCPPVersionEnumType string

// [OCPPVersionEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.73.
const (
	// OCPPVersionEnumTypeOCPP12 is "OCPP12": "OCPP version 1.2"
	OCPPVersionEnumTypeOCPP12 OCPPVersionEnumType = "OCPP12"
	// OCPPVersionEnumTypeOCPP15 is "OCPP15": "OCPP version 1.5"
	OCPPVersionEnumTypeOCPP15 OCPPVersionEnumType = "OCPP15"
	// OCPPVersionEnumTypeOCPP16 is "OCPP16": "OCPP version 1.6, websocket
	// subprotocol: ocpp1.6"
	OCPPVersionEnumTypeOCPP16 OCPPVersionEnumType = "OCPP16"
	// OCPPVersionEnumTypeOCPP20 is "OCPP20": "No longer in use. The OCPP 2.0
	// release of OCPP has been withdrawn. The value OCPP20 is treated as
	// OCPP2.0.1."
	OCPPVersionEnumTypeOCPP20 OCPPVersionEnumType = "OCPP20"
	// OCPPVersionEnumTypeOCPP201 is "OCPP201": "OCPP version 2.0.1, websocket
	// subprotocol: ocpp2.0.1"
	OCPPVersionEnumTypeOCPP201 OCPPVersionEnumType = "OCPP201"
	// OCPPVersionEnumTypeOCPP21 is "OCPP21": "(2.1) OCPP version 2.1,
	// websocket subprotocol: ocpp2.1"
	OCPPVersionEnumTypeOCPP21 OCPPVersionEnumType = "OCPP21"
)

// IsValid reports whether the value is one of the [OCPPVersionEnumType] values
// in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.73.
func (o OCPPVersionEnumType) IsValid() bool {
	switch o {
	case OCPPVersionEnumTypeOCPP12,
		OCPPVersionEnumTypeOCPP15,
		OCPPVersionEnumTypeOCPP16,
		OCPPVersionEnumTypeOCPP20,
		OCPPVersionEnumTypeOCPP201,
		OCPPVersionEnumTypeOCPP21:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (o OCPPVersionEnumType) String() string {
	return string(o)
}

// ParseOCPPVersionEnumType returns the [OCPPVersionEnumType] whose value is
// exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.73. The match is case-sensitive and input is not trimmed. For
// example, ParseOCPPVersionEnumType("OCPP12") returns
// OCPPVersionEnumTypeOCPP12, but ParseOCPPVersionEnumType("ocpp12") returns an
// error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     OCPPVersionEnumType values of section 3.73.
func ParseOCPPVersionEnumType(
	input string,
) (OCPPVersionEnumType, error) {
	return parseEnum[OCPPVersionEnumType](
		input,
		"OCPPVersionEnumType",
		"Enumerations 3.73",
	)
}
