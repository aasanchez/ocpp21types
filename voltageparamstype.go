package ocpp21types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*VoltageParamsType)(nil)

// voltageParamsSection is the section of Part 2 that defines
// VoltageParamsType.
const (
	// hv10MinMeanTripDelayRule is the sentence of section 2.120 that ties
	// hv10MinMeanTripDelay to the 10 min mean value.
	hv10MinMeanTripDelayRule = "This value is mandatory if " +
		"OverVoltageMeanValue10min is set."
	// hv10MinMeanValueRule is the sentence of section 2.120 that ties
	// hv10MinMeanValue to hv10MinMeanTripDelay.
	hv10MinMeanValueRule = "This value is mandatory if " +
		"hv10MinMeanTripDelay is set."
	voltageParamsSection = "Datatypes 2.120"
)

// VoltageParamsTypeFields holds the validated fields of a [VoltageParamsType]
// (section 2.120). Build each field with its own constructor;
// [NewVoltageParamsType] checks them.
type VoltageParamsTypeFields struct {
	// Hv10MinMeanValue is hv10MinMeanValue, decimal, 0..1. Spec: "Optional. EN
	// 50549-1 chapter 4.9.3.4 Voltage threshold for the 10 min time window mean
	// value monitoring. The 10 min mean is recalculated up to every 3 s. If the
	// present voltage is above this threshold for more than the time defined by
	// hv10MinMeanValue, the EV must trip. This value is mandatory if
	// hv10MinMeanTripDelay is set." Set it to nil to leave the field absent.
	Hv10MinMeanValue *Decimal
	// Hv10MinMeanTripDelay is hv10MinMeanTripDelay, decimal, 0..1. Spec:
	// "Optional. Time for which the voltage is allowed to stay above the 10 min
	// mean value. After this time, the EV must trip. This value is mandatory if
	// OverVoltageMeanValue10min is set." Set it to nil to leave the field
	// absent.
	Hv10MinMeanTripDelay *Decimal
	// PowerDuringCessation is powerDuringCessation,
	// [PowerDuringCessationEnumType], 0..1 (section 3.78). Spec: "Optional.
	// Parameter is only sent, if the EV has to feed-in power or reactive power
	// during fault-ride through (FRT) as defined by HVMomCess curve and
	// LVMomCess curve." Set it to nil to leave the field absent.
	PowerDuringCessation *PowerDuringCessationEnumType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// VoltageParamsType is the OCPP 2.1 class VoltageParamsType. Section 2.120
// gives it no description.
//
// Fields: hv10MinMeanValue (decimal, 0..1), hv10MinMeanTripDelay (decimal,
// 0..1), powerDuringCessation ([PowerDuringCessationEnumType], 0..1) and
// customData ([CustomDataType], 0..1).
//
// The zero value VoltageParamsType{} is valid.
//
// Do not compare two VoltageParamsType values with ==: each optional field is
// a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.120
// VoltageParamsType.
type VoltageParamsType struct {
	hv10MinMeanValue     *Decimal
	hv10MinMeanTripDelay *Decimal
	powerDuringCessation *PowerDuringCessationEnumType
	customData           *CustomDataType
}

// NewVoltageParamsType creates a new [VoltageParamsType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - PowerDuringCessation, when set, is a [PowerDuringCessationEnumType]
//     value (section 3.78). An empty value wraps [ErrEmptyValue]; any other
//     value wraps [ErrInvalidValue].
//   - Hv10MinMeanValue and Hv10MinMeanTripDelay are both present or both
//     absent (section 2.120): each "is mandatory if" the other "is set". A
//     missing one wraps [ErrEmptyValue].
func NewVoltageParamsType(
	fields VoltageParamsTypeFields,
) (VoltageParamsType, error) {
	voltageParams := VoltageParamsType{
		hv10MinMeanValue:     copyPointer(fields.Hv10MinMeanValue),
		hv10MinMeanTripDelay: copyPointer(fields.Hv10MinMeanTripDelay),
		powerDuringCessation: copyPointer(fields.PowerDuringCessation),
		customData:           copyPointer(fields.CustomData),
	}

	err := voltageParams.validate()
	if err != nil {
		return VoltageParamsType{}, err
	}

	return voltageParams, nil
}

// Hv10MinMeanValue returns a copy of hv10MinMeanValue (section 2.120), or nil
// if the field is absent.
func (v VoltageParamsType) Hv10MinMeanValue() *Decimal {
	return copyPointer(v.hv10MinMeanValue)
}

// Hv10MinMeanTripDelay returns a copy of hv10MinMeanTripDelay (section 2.120),
// or nil if the field is absent.
func (v VoltageParamsType) Hv10MinMeanTripDelay() *Decimal {
	return copyPointer(v.hv10MinMeanTripDelay)
}

// PowerDuringCessation returns a copy of powerDuringCessation (section 2.120),
// or nil if the field is absent.
func (v VoltageParamsType) PowerDuringCessation() *PowerDuringCessationEnumType {
	return copyPointer(v.powerDuringCessation)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (v VoltageParamsType) CustomData() *CustomDataType {
	return copyPointer(v.customData)
}

// String returns a text form of the [VoltageParamsType] for debugging. It
// lists each field that is set, in spec order, under its spec field name. For
// example:
//
//	VoltageParamsType{hv10MinMeanValue: 253, hv10MinMeanTripDelay: 600}
//
// The format may change between releases; do not parse it.
func (v VoltageParamsType) String() string {
	text := newClassText("VoltageParamsType")
	addOptional(text, "hv10MinMeanValue", v.hv10MinMeanValue)
	addOptional(text, "hv10MinMeanTripDelay", v.hv10MinMeanTripDelay)
	addOptional(text, "powerDuringCessation", v.powerDuringCessation)
	addOptional(text, "customData", v.customData)

	return text.String()
}

// validate reports whether the [VoltageParamsType] meets the rules of section
// 2.120 and of the sections of its fields. It returns nil for every value from
// [NewVoltageParamsType]. validate never panics.
func (v VoltageParamsType) validate() error {
	return errors.Join(
		optionalEnum(
			"powerDuringCessation",
			"PowerDuringCessationEnumType",
			v.powerDuringCessation,
			"Enumerations 3.78",
		),
		v.checkTenMinuteMean(),
	)
}

// checkTenMinuteMean reports whether hv10MinMeanValue and
// hv10MinMeanTripDelay are both present or both absent (section 2.120).
func (v VoltageParamsType) checkTenMinuteMean() error {
	switch {
	case v.hv10MinMeanValue == nil && v.hv10MinMeanTripDelay != nil:
		return emptyValue(
			"hv10MinMeanValue",
			decimalType,
			hv10MinMeanValueRule,
			voltageParamsSection,
		)
	case v.hv10MinMeanValue != nil && v.hv10MinMeanTripDelay == nil:
		return emptyValue(
			"hv10MinMeanTripDelay",
			decimalType,
			hv10MinMeanTripDelayRule,
			voltageParamsSection,
		)
	default:
		return nil
	}
}
