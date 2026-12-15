//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*GradientGetType)(nil)

// GradientGetTypeFields holds the validated fields of a [GradientGetType]
// (section 2.57). Build each field with its own constructor;
// [NewGradientGetType] checks them.
type GradientGetTypeFields struct {
	// Id is id, identifierString[0..36], 1..1. Spec: "Required. Id of setting"
	Id IdentifierString36
	// Gradient is gradient, [GradientType], 1..1 (section 2.58). Spec:
	// "Required. Gradient setting"
	Gradient GradientType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// GradientGetType is the OCPP 2.1 class GradientGetType. Section 2.57 gives it
// no description.
//
// Fields: id (identifierString[0..36], 1..1), gradient ([GradientType], 1..1)
// and customData ([CustomDataType], 0..1).
//
// The zero value GradientGetType{} is valid.
//
// Do not compare two GradientGetType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.57 GradientGetType.
type GradientGetType struct {
	id         IdentifierString36
	gradient   GradientType
	customData *CustomDataType
}

// NewGradientGetType creates a new [GradientGetType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Gradient meets the rules of [GradientType] (section 2.58). The Field of
//     its error starts with "gradient.".
func NewGradientGetType(
	fields GradientGetTypeFields,
) (GradientGetType, error) {
	gradientGet := GradientGetType{
		id:         fields.Id,
		gradient:   fields.Gradient,
		customData: copyPointer(fields.CustomData),
	}

	err := gradientGet.validate()
	if err != nil {
		return GradientGetType{}, err
	}

	return gradientGet, nil
}

// Id returns id (section 2.57).
func (g GradientGetType) Id() IdentifierString36 {
	return g.id
}

// Gradient returns gradient (section 2.57).
func (g GradientGetType) Gradient() GradientType {
	return g.gradient
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (g GradientGetType) CustomData() *CustomDataType {
	return copyPointer(g.customData)
}

// String returns a text form of the [GradientGetType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	GradientGetType{id: setting-1, gradient: GradientType{priority: 0,
//		gradient: 10, softGradient: 5}}
//
// The format may change between releases; do not parse it.
func (g GradientGetType) String() string {
	text := newClassText("GradientGetType")
	text.add("id", g.id.String())
	text.add("gradient", g.gradient.String())
	addOptional(text, "customData", g.customData)

	return text.String()
}

// validate reports whether the [GradientGetType] meets the rules of section
// 2.57 and of the sections of its fields. It returns nil for every value from
// [NewGradientGetType]. validate never panics.
func (g GradientGetType) validate() error {
	return inField("gradient", g.gradient.validate())
}
