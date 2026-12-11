package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = BatterySwapEventEnumType("")

// BatterySwapEventEnumType is the OCPP 2.1 enumeration
// BatterySwapEventEnumType: "(2.1) Battery in/out event at a swap station."
//
// Part 2 says that BatterySwapEventEnumType is used by:
// batterySwap:BatterySwapRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.5
// BatterySwapEventEnumType.
type BatterySwapEventEnumType string

// [BatterySwapEventEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.5.
const (
	// BatterySwapEventEnumTypeBatteryIn is "BatteryIn": "Battery (or set of
	// batteries) is inserted."
	BatterySwapEventEnumTypeBatteryIn BatterySwapEventEnumType = "BatteryIn"
	// BatterySwapEventEnumTypeBatteryOut is "BatteryOut": "Battery (or set of
	// batteries) is removed."
	BatterySwapEventEnumTypeBatteryOut BatterySwapEventEnumType = "BatteryOut"
	// BatterySwapEventEnumTypeBatteryOutTimeout is "BatteryOutTimeout": "The
	// offered batteries have not been removed within timeout."
	BatterySwapEventEnumTypeBatteryOutTimeout BatterySwapEventEnumType = "BatteryOutTimeout"
)

// IsValid reports whether the value is one of the [BatterySwapEventEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.5.
func (b BatterySwapEventEnumType) IsValid() bool {
	switch b {
	case BatterySwapEventEnumTypeBatteryIn,
		BatterySwapEventEnumTypeBatteryOut,
		BatterySwapEventEnumTypeBatteryOutTimeout:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (b BatterySwapEventEnumType) String() string {
	return string(b)
}

// ParseBatterySwapEventEnumType returns the [BatterySwapEventEnumType] whose
// value is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.5. The match is case-sensitive and input is not
// trimmed. For example, ParseBatterySwapEventEnumType("BatteryIn") returns
// BatterySwapEventEnumTypeBatteryIn, but
// ParseBatterySwapEventEnumType("batteryin") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     BatterySwapEventEnumType values of section 3.5.
func ParseBatterySwapEventEnumType(
	input string,
) (BatterySwapEventEnumType, error) {
	return parseEnum[BatterySwapEventEnumType](
		input,
		"BatterySwapEventEnumType",
		"Enumerations 3.5",
	)
}
