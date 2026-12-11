package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = DayOfWeekEnumType("")

// DayOfWeekEnumType is the OCPP 2.1 enumeration DayOfWeekEnumType.
//
// Part 2 says that DayOfWeekEnumType is used by:
// Common:TariffConditionsFixedType, Common:TariffConditionsType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.31
// DayOfWeekEnumType.
type DayOfWeekEnumType string

// [DayOfWeekEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.31.
const (
	// DayOfWeekEnumTypeMonday is "Monday". Section 3.31 gives it no
	// description.
	DayOfWeekEnumTypeMonday DayOfWeekEnumType = "Monday"
	// DayOfWeekEnumTypeTuesday is "Tuesday". Section 3.31 gives it no
	// description.
	DayOfWeekEnumTypeTuesday DayOfWeekEnumType = "Tuesday"
	// DayOfWeekEnumTypeWednesday is "Wednesday". Section 3.31 gives it no
	// description.
	DayOfWeekEnumTypeWednesday DayOfWeekEnumType = "Wednesday"
	// DayOfWeekEnumTypeThursday is "Thursday". Section 3.31 gives it no
	// description.
	DayOfWeekEnumTypeThursday DayOfWeekEnumType = "Thursday"
	// DayOfWeekEnumTypeFriday is "Friday". Section 3.31 gives it no
	// description.
	DayOfWeekEnumTypeFriday DayOfWeekEnumType = "Friday"
	// DayOfWeekEnumTypeSaturday is "Saturday". Section 3.31 gives it no
	// description.
	DayOfWeekEnumTypeSaturday DayOfWeekEnumType = "Saturday"
	// DayOfWeekEnumTypeSunday is "Sunday". Section 3.31 gives it no
	// description.
	DayOfWeekEnumTypeSunday DayOfWeekEnumType = "Sunday"
)

// IsValid reports whether the value is one of the [DayOfWeekEnumType] values
// in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.31.
func (d DayOfWeekEnumType) IsValid() bool {
	switch d {
	case DayOfWeekEnumTypeMonday,
		DayOfWeekEnumTypeTuesday,
		DayOfWeekEnumTypeWednesday,
		DayOfWeekEnumTypeThursday,
		DayOfWeekEnumTypeFriday,
		DayOfWeekEnumTypeSaturday,
		DayOfWeekEnumTypeSunday:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (d DayOfWeekEnumType) String() string {
	return string(d)
}

// ParseDayOfWeekEnumType returns the [DayOfWeekEnumType] whose value is
// exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.31. The match is case-sensitive and input is not trimmed. For
// example, ParseDayOfWeekEnumType("Monday") returns DayOfWeekEnumTypeMonday,
// but ParseDayOfWeekEnumType("monday") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     DayOfWeekEnumType values of section 3.31.
func ParseDayOfWeekEnumType(
	input string,
) (DayOfWeekEnumType, error) {
	return parseEnum[DayOfWeekEnumType](
		input,
		"DayOfWeekEnumType",
		"Enumerations 3.31",
	)
}
