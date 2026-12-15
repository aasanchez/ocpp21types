package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*ReactivePowerParamsType)(nil)

// ReactivePowerParamsTypeFields holds the validated fields of a
// [ReactivePowerParamsType] (section 2.82). Build each field with its own
// constructor.
type ReactivePowerParamsTypeFields struct {
	// VRef is vRef, decimal, 0..1. Spec: "Optional. Only for VoltVar curve: The
	// nominal ac voltage (rms) adjustment to the voltage curve points for
	// Volt-Var curves (percentage)." Set it to nil to leave the field absent.
	VRef *Decimal
	// AutonomousVRefEnable is autonomousVRefEnable, boolean, 0..1. Spec:
	// "Optional. Only for VoltVar: Enable/disable autonomous VRef adjustment"
	// Set it to nil to leave the field absent.
	AutonomousVRefEnable *bool
	// AutonomousVRefTimeConstant is autonomousVRefTimeConstant, decimal, 0..1.
	// Spec: "Optional. Only for VoltVar: Adjustment range for VRef time
	// constant" Set it to nil to leave the field absent.
	AutonomousVRefTimeConstant *Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ReactivePowerParamsType is the OCPP 2.1 class ReactivePowerParamsType.
// Section 2.82 gives it no description.
//
// Fields: vRef (decimal, 0..1), autonomousVRefEnable (boolean, 0..1),
// autonomousVRefTimeConstant (decimal, 0..1) and customData ([CustomDataType],
// 0..1).
//
// Section 2.82 states no rule beyond the field types, so every
// ReactivePowerParamsType, including the zero value ReactivePowerParamsType{},
// is valid.
//
// Do not compare two ReactivePowerParamsType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.82
// ReactivePowerParamsType.
type ReactivePowerParamsType struct {
	vRef                       *Decimal
	autonomousVRefEnable       *bool
	autonomousVRefTimeConstant *Decimal
	customData                 *CustomDataType
}

// NewReactivePowerParamsType creates a new [ReactivePowerParamsType] from
// validated fields (section 2.82). It cannot fail: section 2.82 states no rule
// beyond the field types, which the field constructors check.
func NewReactivePowerParamsType(
	fields ReactivePowerParamsTypeFields,
) ReactivePowerParamsType {
	return ReactivePowerParamsType{
		vRef:                 copyPointer(fields.VRef),
		autonomousVRefEnable: copyPointer(fields.AutonomousVRefEnable),
		autonomousVRefTimeConstant: copyPointer(
			fields.AutonomousVRefTimeConstant,
		),
		customData: copyPointer(fields.CustomData),
	}
}

// VRef returns a copy of vRef (section 2.82), or nil if the field is absent.
func (r ReactivePowerParamsType) VRef() *Decimal {
	return copyPointer(r.vRef)
}

// AutonomousVRefEnable returns a copy of autonomousVRefEnable (section 2.82),
// or nil if the field is absent.
func (r ReactivePowerParamsType) AutonomousVRefEnable() *bool {
	return copyPointer(r.autonomousVRefEnable)
}

// AutonomousVRefTimeConstant returns a copy of autonomousVRefTimeConstant
// (section 2.82), or nil if the field is absent.
func (r ReactivePowerParamsType) AutonomousVRefTimeConstant() *Decimal {
	return copyPointer(r.autonomousVRefTimeConstant)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (r ReactivePowerParamsType) CustomData() *CustomDataType {
	return copyPointer(r.customData)
}

// String returns a text form of the [ReactivePowerParamsType] for debugging.
// It lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	ReactivePowerParamsType{vRef: 100, autonomousVRefEnable: true}
//
// The format may change between releases; do not parse it.
func (r ReactivePowerParamsType) String() string {
	text := newClassText("ReactivePowerParamsType")
	addOptional(text, "vRef", r.vRef)
	addOptionalBool(text, "autonomousVRefEnable", r.autonomousVRefEnable)
	addOptional(
		text, "autonomousVRefTimeConstant", r.autonomousVRefTimeConstant,
	)
	addOptional(text, "customData", r.customData)

	return text.String()
}
