package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*LimitAtSoCType)(nil)

// limitAtSoCSection is the section of Part 2 that defines LimitAtSoCType.
const limitAtSoCSection = "Datatypes 2.62"

// LimitAtSoCTypeFields holds the validated fields of a [LimitAtSoCType]
// (section 2.62). Build each field with its own constructor;
// [NewLimitAtSoCType] checks them.
type LimitAtSoCTypeFields struct {
	// Soc is soc, integer, 0 <= val <= 100, 1..1. Spec: "Required. The SoC
	// value beyond which the charging rate limit should be applied."
	Soc Integer
	// Limit is limit, decimal, 1..1. Spec: "Required. Charging rate limit
	// beyond the SoC value. The unit is defined by
	// chargingSchedule.chargingRateUnit."
	Limit Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// LimitAtSoCType is the OCPP 2.1 class LimitAtSoCType. Section 2.62 gives it
// no description.
//
// Fields: soc (integer, 0 <= val <= 100, 1..1), limit (decimal, 1..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value LimitAtSoCType{} is valid.
//
// Do not compare two LimitAtSoCType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.62 LimitAtSoCType.
type LimitAtSoCType struct {
	soc        Integer
	limit      Decimal
	customData *CustomDataType
}

// NewLimitAtSoCType creates a new [LimitAtSoCType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Soc is in the range "0 <= val <= 100" (section 2.62). A value out of the
//     range wraps [ErrInvalidValue].
func NewLimitAtSoCType(
	fields LimitAtSoCTypeFields,
) (LimitAtSoCType, error) {
	limitAtSoC := LimitAtSoCType{
		soc:        fields.Soc,
		limit:      fields.Limit,
		customData: copyPointer(fields.CustomData),
	}

	err := limitAtSoC.validate()
	if err != nil {
		return LimitAtSoCType{}, err
	}

	return limitAtSoC, nil
}

// Soc returns soc (section 2.62).
func (l LimitAtSoCType) Soc() Integer {
	return l.soc
}

// Limit returns limit (section 2.62).
func (l LimitAtSoCType) Limit() Decimal {
	return l.limit
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (l LimitAtSoCType) CustomData() *CustomDataType {
	return copyPointer(l.customData)
}

// String returns a text form of the [LimitAtSoCType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	LimitAtSoCType{soc: 80, limit: 7400}
//
// The format may change between releases; do not parse it.
func (l LimitAtSoCType) String() string {
	text := newClassText("LimitAtSoCType")
	text.add("soc", l.soc.String())
	text.add("limit", l.limit.String())
	addOptional(text, "customData", l.customData)

	return text.String()
}

// validate reports whether the [LimitAtSoCType] meets the rules of section
// 2.62 and of the sections of its fields. It returns nil for every value from
// [NewLimitAtSoCType]. validate never panics.
func (l LimitAtSoCType) validate() error {
	return integerRange(
		"soc",
		percentType,
		percentRule,
		limitAtSoCSection,
		&l.soc,
		minNonNegative,
		maxPercent,
	)
}
