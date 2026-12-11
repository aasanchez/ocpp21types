package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = EnergyTransferModeEnumType("")

// EnergyTransferModeEnumType is the OCPP 2.1 enumeration
// EnergyTransferModeEnumType: "Enumeration of energy transfer modes."
//
// Part 2 says that EnergyTransferModeEnumType is used by:
// Common:ChargingNeedsType, authorize:AuthorizeResponse,
// notifyAllowedEnergyTransfer:NotifyAllowedEnergyTransferRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.37
// EnergyTransferModeEnumType.
type EnergyTransferModeEnumType string

// [EnergyTransferModeEnumType] values, as defined in OCPP 2.1 Edition 2, Part
// 2, Enumerations, section 3.37.
const (
	// EnergyTransferModeEnumTypeACsinglephase is "AC_single_phase": "AC single
	// phase charging according to IEC 62196."
	EnergyTransferModeEnumTypeACsinglephase EnergyTransferModeEnumType = "AC_single_phase"
	// EnergyTransferModeEnumTypeACtwophase is "AC_two_phase": "AC two phase
	// charging according to IEC 62196."
	EnergyTransferModeEnumTypeACtwophase EnergyTransferModeEnumType = "AC_two_phase"
	// EnergyTransferModeEnumTypeACthreephase is "AC_three_phase": "AC three
	// phase charging according to IEC 62196."
	EnergyTransferModeEnumTypeACthreephase EnergyTransferModeEnumType = "AC_three_phase"
	// EnergyTransferModeEnumTypeDC is "DC": "DC charging."
	EnergyTransferModeEnumTypeDC EnergyTransferModeEnumType = "DC"
	// EnergyTransferModeEnumTypeACBPT is "AC_BPT": "(2.1) AC bidirectional (no
	// DER control), ISO 15118-20"
	EnergyTransferModeEnumTypeACBPT EnergyTransferModeEnumType = "AC_BPT"
	// EnergyTransferModeEnumTypeACBPTDER is "AC_BPT_DER": "(2.1) AC
	// bidirectional with DER control, ISO 15118-20 (amendment to -20)"
	EnergyTransferModeEnumTypeACBPTDER EnergyTransferModeEnumType = "AC_BPT_DER"
	// EnergyTransferModeEnumTypeACDER is "AC_DER": "(2.1) AC charging-only
	// with DER control, ISO 15118-20 (amendment to -20) Note: at time of
	// writing (July 2024) not yet defined for ISO 15118-20."
	EnergyTransferModeEnumTypeACDER EnergyTransferModeEnumType = "AC_DER"
	// EnergyTransferModeEnumTypeDCBPT is "DC_BPT": "(2.1) DC bidirectional
	// power transfer, ISO 15118-20"
	EnergyTransferModeEnumTypeDCBPT EnergyTransferModeEnumType = "DC_BPT"
	// EnergyTransferModeEnumTypeDCACDP is "DC_ACDP": "(2.1) DC via ACDP
	// connector (pantograph), ISO 15118-20"
	EnergyTransferModeEnumTypeDCACDP EnergyTransferModeEnumType = "DC_ACDP"
	// EnergyTransferModeEnumTypeDCACDPBPT is "DC_ACDP_BPT": "(2.1) DC
	// bidirectional via ACDP connector (pantograph), ISO 15118-20"
	EnergyTransferModeEnumTypeDCACDPBPT EnergyTransferModeEnumType = "DC_ACDP_BPT"
	// EnergyTransferModeEnumTypeWPT is "WPT": "(2.1) Wireless power transfer,
	// ISO 15118-20"
	EnergyTransferModeEnumTypeWPT EnergyTransferModeEnumType = "WPT"
)

// IsValid reports whether the value is one of the [EnergyTransferModeEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.37.
func (e EnergyTransferModeEnumType) IsValid() bool {
	switch e {
	case EnergyTransferModeEnumTypeACsinglephase,
		EnergyTransferModeEnumTypeACtwophase,
		EnergyTransferModeEnumTypeACthreephase,
		EnergyTransferModeEnumTypeDC,
		EnergyTransferModeEnumTypeACBPT,
		EnergyTransferModeEnumTypeACBPTDER,
		EnergyTransferModeEnumTypeACDER,
		EnergyTransferModeEnumTypeDCBPT,
		EnergyTransferModeEnumTypeDCACDP,
		EnergyTransferModeEnumTypeDCACDPBPT,
		EnergyTransferModeEnumTypeWPT:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (e EnergyTransferModeEnumType) String() string {
	return string(e)
}

// ParseEnergyTransferModeEnumType returns the [EnergyTransferModeEnumType]
// whose value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.37. The match is case-sensitive and input is not
// trimmed. For example, ParseEnergyTransferModeEnumType("AC_single_phase")
// returns EnergyTransferModeEnumTypeACsinglephase, but
// ParseEnergyTransferModeEnumType("ac_single_phase") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     EnergyTransferModeEnumType values of section 3.37.
func ParseEnergyTransferModeEnumType(
	input string,
) (EnergyTransferModeEnumType, error) {
	return parseEnum[EnergyTransferModeEnumType](
		input,
		"EnergyTransferModeEnumType",
		"Enumerations 3.37",
	)
}
