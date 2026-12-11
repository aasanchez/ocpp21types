package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MobilityNeedsModeEnumType("")

// MobilityNeedsModeEnumType is the OCPP 2.1 enumeration
// MobilityNeedsModeEnumType: "(2.1) ISO 15118-20 service parameter for
// mobility needs mode."
//
// Part 2 says that MobilityNeedsModeEnumType is used by:
// Common:ChargingNeedsType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.64
// MobilityNeedsModeEnumType.
type MobilityNeedsModeEnumType string

// [MobilityNeedsModeEnumType] values, as defined in OCPP 2.1 Edition 2, Part
// 2, Enumerations, section 3.64.
const (
	// MobilityNeedsModeEnumTypeEVCC is "EVCC": "Only EV determines min/target
	// SOC and departure time."
	MobilityNeedsModeEnumTypeEVCC MobilityNeedsModeEnumType = "EVCC"
	// MobilityNeedsModeEnumTypeEVCCSECC is "EVCC_SECC": "Charging station or
	// CSMS may also update min/target SOC and departure time."
	MobilityNeedsModeEnumTypeEVCCSECC MobilityNeedsModeEnumType = "EVCC_SECC"
)

// IsValid reports whether the value is one of the [MobilityNeedsModeEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.64.
func (m MobilityNeedsModeEnumType) IsValid() bool {
	switch m {
	case MobilityNeedsModeEnumTypeEVCC,
		MobilityNeedsModeEnumTypeEVCCSECC:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MobilityNeedsModeEnumType) String() string {
	return string(m)
}

// ParseMobilityNeedsModeEnumType returns the [MobilityNeedsModeEnumType] whose
// value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.64. The match is case-sensitive and input is not
// trimmed. For example, ParseMobilityNeedsModeEnumType("EVCC") returns
// MobilityNeedsModeEnumTypeEVCC, but ParseMobilityNeedsModeEnumType("evcc")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MobilityNeedsModeEnumType values of section 3.64.
func ParseMobilityNeedsModeEnumType(
	input string,
) (MobilityNeedsModeEnumType, error) {
	return parseEnum[MobilityNeedsModeEnumType](
		input,
		"MobilityNeedsModeEnumType",
		"Enumerations 3.64",
	)
}
