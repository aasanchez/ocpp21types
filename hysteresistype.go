package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*HysteresisType)(nil)

// HysteresisTypeFields holds the validated fields of a [HysteresisType]
// (section 2.59). Build each field with its own constructor.
type HysteresisTypeFields struct {
	// HysteresisHigh is hysteresisHigh, decimal, 0..1. Spec: "Optional. High
	// value for return to normal operation after a grid event, in absolute
	// value. This value adopts the same unit as defined by yUnit" Set it to nil
	// to leave the field absent.
	HysteresisHigh *Decimal
	// HysteresisLow is hysteresisLow, decimal, 0..1. Spec: "Optional. Low value
	// for return to normal operation after a grid event, in absolute value.
	// This value adopts the same unit as defined by yUnit" Set it to nil to
	// leave the field absent.
	HysteresisLow *Decimal
	// HysteresisDelay is hysteresisDelay, decimal, 0..1. Spec: "Optional. Delay
	// in seconds, once grid parameter within HysteresisLow and HysteresisHigh,
	// for the EV to return to normal operation after a grid event." Set it to
	// nil to leave the field absent.
	HysteresisDelay *Decimal
	// HysteresisGradient is hysteresisGradient, decimal, 0..1. Spec: "Optional.
	// Set default rate of change (ramp rate %/s) for the EV to return to normal
	// operation after a grid event" Set it to nil to leave the field absent.
	HysteresisGradient *Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// HysteresisType is the OCPP 2.1 class HysteresisType. Section 2.59 gives it
// no description.
//
// Fields: hysteresisHigh (decimal, 0..1), hysteresisLow (decimal, 0..1),
// hysteresisDelay (decimal, 0..1), hysteresisGradient (decimal, 0..1) and
// customData ([CustomDataType], 0..1).
//
// Section 2.59 states no rule beyond the field types, so every HysteresisType,
// including the zero value HysteresisType{}, is valid.
//
// Do not compare two HysteresisType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.59 HysteresisType.
type HysteresisType struct {
	hysteresisHigh     *Decimal
	hysteresisLow      *Decimal
	hysteresisDelay    *Decimal
	hysteresisGradient *Decimal
	customData         *CustomDataType
}

// NewHysteresisType creates a new [HysteresisType] from validated fields
// (section 2.59). It cannot fail: section 2.59 states no rule beyond the field
// types, which the field constructors check.
func NewHysteresisType(fields HysteresisTypeFields) HysteresisType {
	return HysteresisType{
		hysteresisHigh:     copyPointer(fields.HysteresisHigh),
		hysteresisLow:      copyPointer(fields.HysteresisLow),
		hysteresisDelay:    copyPointer(fields.HysteresisDelay),
		hysteresisGradient: copyPointer(fields.HysteresisGradient),
		customData:         copyPointer(fields.CustomData),
	}
}

// HysteresisHigh returns a copy of hysteresisHigh (section 2.59), or nil if
// the field is absent.
func (h HysteresisType) HysteresisHigh() *Decimal {
	return copyPointer(h.hysteresisHigh)
}

// HysteresisLow returns a copy of hysteresisLow (section 2.59), or nil if the
// field is absent.
func (h HysteresisType) HysteresisLow() *Decimal {
	return copyPointer(h.hysteresisLow)
}

// HysteresisDelay returns a copy of hysteresisDelay (section 2.59), or nil if
// the field is absent.
func (h HysteresisType) HysteresisDelay() *Decimal {
	return copyPointer(h.hysteresisDelay)
}

// HysteresisGradient returns a copy of hysteresisGradient (section 2.59), or
// nil if the field is absent.
func (h HysteresisType) HysteresisGradient() *Decimal {
	return copyPointer(h.hysteresisGradient)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (h HysteresisType) CustomData() *CustomDataType {
	return copyPointer(h.customData)
}

// String returns a text form of the [HysteresisType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	HysteresisType{hysteresisHigh: 253, hysteresisLow: 207,
//		hysteresisDelay: 30}
//
// The format may change between releases; do not parse it.
func (h HysteresisType) String() string {
	text := newClassText("HysteresisType")
	addOptional(text, "hysteresisHigh", h.hysteresisHigh)
	addOptional(text, "hysteresisLow", h.hysteresisLow)
	addOptional(text, "hysteresisDelay", h.hysteresisDelay)
	addOptional(text, "hysteresisGradient", h.hysteresisGradient)
	addOptional(text, "customData", h.customData)

	return text.String()
}
