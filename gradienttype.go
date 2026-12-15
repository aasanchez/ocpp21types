package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*GradientType)(nil)

// gradientSection is the section of Part 2 that defines GradientType.
const (
	// gradientRule is the description of gradient in errata 2026-09, item
	// 2.27.
	gradientRule = "Required. The default gradient (ramp) for " +
		"changing power levels. The value is the percentage of the " +
		"(new) power level per second. (Range 0 - 100, 0 if not " +
		"applicable)."
	// softGradientRule is the description of softGradient in errata
	// 2026-09, item 2.27.
	softGradientRule = "Required. Similar to gradient. This is a " +
		"soft-start ramp rate when starting from zero to energize the " +
		"grid. (Range 0 - 100, 0 if not applicable)."
	gradientSection = "Datatypes 2.58"
)

// GradientTypeFields holds the validated fields of a [GradientType] (section
// 2.58). Build each field with its own constructor; [NewGradientType] checks
// them.
type GradientTypeFields struct {
	// Priority is priority, integer, 0 <= val, 1..1. Spec (errata 2026-09,
	// item 2.27): "Required. Priority of setting (0=highest)"
	Priority Integer
	// Gradient is gradient, decimal, 1..1. Spec (errata 2026-09, item 2.27):
	// "Required. The default gradient (ramp) for changing power levels. The
	// value is the percentage of the (new) power level per second. For
	// example, if power is set at 100 kW, then a value of 10 means 10%, thus
	// the ramp rate (gradient) is 10 kW/s. (Range 0 - 100, 0 if not
	// applicable)."
	Gradient Decimal
	// SoftGradient is softGradient, decimal, 1..1. Spec (errata 2026-09, item
	// 2.27): "Required. Similar to gradient. This is a soft-start ramp rate
	// when starting from zero to energize the grid. (Range 0 - 100, 0 if not
	// applicable)."
	SoftGradient Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// GradientType is the OCPP 2.1 class GradientType. Section 2.58 gives it no
// description.
//
// Fields: priority (integer, 0 <= val, 1..1), gradient (decimal, 1..1),
// softGradient (decimal, 1..1) and customData ([CustomDataType], 0..1).
//
// The zero value GradientType{} is valid.
//
// Do not compare two GradientType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.58 GradientType, with
// errata 2026-09, item 2.27.
type GradientType struct {
	priority     Integer
	gradient     Decimal
	softGradient Decimal
	customData   *CustomDataType
}

// NewGradientType creates a new [GradientType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Priority is in the range "0 <= val" (section 2.58). A value out of the
//     range wraps [ErrInvalidValue].
//   - Gradient and SoftGradient are 0 to 100 (errata 2026-09, item 2.27):
//     "Range 0 - 100". Any other value wraps [ErrInvalidValue].
func NewGradientType(
	fields GradientTypeFields,
) (GradientType, error) {
	gradient := GradientType{
		priority:     fields.Priority,
		gradient:     fields.Gradient,
		softGradient: fields.SoftGradient,
		customData:   copyPointer(fields.CustomData),
	}

	err := gradient.validate()
	if err != nil {
		return GradientType{}, err
	}

	return gradient, nil
}

// Priority returns priority (section 2.58).
func (g GradientType) Priority() Integer {
	return g.priority
}

// Gradient returns gradient (section 2.58).
func (g GradientType) Gradient() Decimal {
	return g.gradient
}

// SoftGradient returns softGradient (section 2.58).
func (g GradientType) SoftGradient() Decimal {
	return g.softGradient
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (g GradientType) CustomData() *CustomDataType {
	return copyPointer(g.customData)
}

// String returns a text form of the [GradientType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	GradientType{priority: 0, gradient: 10, softGradient: 5}
//
// The format may change between releases; do not parse it.
func (g GradientType) String() string {
	text := newClassText("GradientType")
	text.add("priority", g.priority.String())
	text.add("gradient", g.gradient.String())
	text.add("softGradient", g.softGradient.String())
	addOptional(text, "customData", g.customData)

	return text.String()
}

// validate reports whether the [GradientType] meets the rules of section 2.58
// and of the sections of its fields. It returns nil for every value from
// [NewGradientType]. validate never panics.
func (g GradientType) validate() error {
	return errors.Join(
		integerRange(
			"priority",
			nonNegativeType,
			nonNegativeRule,
			gradientSection,
			&g.priority,
			minNonNegative,
			math.MaxInt32,
		),
		decimalRange(
			"gradient",
			decimalType,
			gradientRule,
			gradientSection,
			&g.gradient,
			decimalZero,
			maxPercentText,
		),
		decimalRange(
			"softGradient",
			decimalType,
			softGradientRule,
			gradientSection,
			&g.softGradient,
			decimalZero,
			maxPercentText,
		),
	)
}
