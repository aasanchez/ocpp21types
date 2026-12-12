package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*PriceRuleType)(nil)

// priceRuleSection is the section of Part 2 that defines PriceRuleType.
const priceRuleSection = "Datatypes 2.79"

// PriceRuleTypeFields holds the validated fields of a [PriceRuleType] (section
// 2.79). Build each field with its own constructor; [NewPriceRuleType] checks
// them.
type PriceRuleTypeFields struct {
	// ParkingFeePeriod is parkingFeePeriod, integer, 0..1. Spec: "Optional. The
	// duration of the parking fee period (in seconds). When the time enters
	// into a ParkingFeePeriod, the ParkingFee will apply to the session. ." Set
	// it to nil to leave the field absent.
	ParkingFeePeriod *Integer
	// CarbonDioxideEmission is carbonDioxideEmission, integer, 0 <= val, 0..1.
	// Spec: "Optional. Number of grams of CO2 per kWh." Set it to nil to leave
	// the field absent.
	CarbonDioxideEmission *Integer
	// RenewableGenerationPercentage is renewableGenerationPercentage, integer,
	// 0 <= val <= 100, 0..1. Spec: "Optional. Percentage of the power that is
	// created by renewable resources." Set it to nil to leave the field absent.
	RenewableGenerationPercentage *Integer
	// EnergyFee is energyFee, [RationalNumberType], 1..1 (section 2.81). Spec:
	// "Required. Cost per kWh. Use zero for free energy."
	EnergyFee RationalNumberType
	// ParkingFee is parkingFee, [RationalNumberType], 0..1 (section 2.81).
	// Spec: "Optional. Optional. Cost of parking. Mandatory whenever a parking
	// fee applies." Set it to nil to leave the field absent.
	ParkingFee *RationalNumberType
	// PowerRangeStart is powerRangeStart, [RationalNumberType], 1..1 (section
	// 2.81). Spec: "Required. For values 0 and above, this is the power level
	// above which this price rule applies. If there is another PriceRule with a
	// higher value, and the current power is above that value, then that other
	// PriceRule applies.For negative values, this is the power level below
	// which this price rule applies. If there is another PriceRule with a lower
	// value, and the current power is below that value, then that other
	// PriceRule applies."
	PowerRangeStart RationalNumberType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// PriceRuleType is the OCPP 2.1 class PriceRuleType: "Part of ISO 15118-20
// price schedule."
//
// Fields: parkingFeePeriod (integer, 0..1), carbonDioxideEmission (integer, 0
// <= val, 0..1), renewableGenerationPercentage (integer, 0 <= val <= 100,
// 0..1), energyFee ([RationalNumberType], 1..1), parkingFee
// ([RationalNumberType], 0..1), powerRangeStart ([RationalNumberType], 1..1)
// and customData ([CustomDataType], 0..1).
//
// The zero value PriceRuleType{} is valid.
//
// Do not compare two PriceRuleType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.79 PriceRuleType.
type PriceRuleType struct {
	parkingFeePeriod              *Integer
	carbonDioxideEmission         *Integer
	renewableGenerationPercentage *Integer
	energyFee                     RationalNumberType
	parkingFee                    *RationalNumberType
	powerRangeStart               RationalNumberType
	customData                    *CustomDataType
}

// NewPriceRuleType creates a new [PriceRuleType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - CarbonDioxideEmission, when set, is in the range "0 <= val" (section
//     2.79). A value out of the range wraps [ErrInvalidValue].
//   - RenewableGenerationPercentage, when set, is in the range "0 <= val <=
//     100" (section 2.79). A value out of the range wraps [ErrInvalidValue].
func NewPriceRuleType(
	fields PriceRuleTypeFields,
) (PriceRuleType, error) {
	priceRule := PriceRuleType{
		parkingFeePeriod: copyPointer(fields.ParkingFeePeriod),
		carbonDioxideEmission: copyPointer(
			fields.CarbonDioxideEmission,
		),
		renewableGenerationPercentage: copyPointer(
			fields.RenewableGenerationPercentage,
		),
		energyFee:       fields.EnergyFee,
		parkingFee:      copyPointer(fields.ParkingFee),
		powerRangeStart: fields.PowerRangeStart,
		customData:      copyPointer(fields.CustomData),
	}

	err := priceRule.validate()
	if err != nil {
		return PriceRuleType{}, err
	}

	return priceRule, nil
}

// ParkingFeePeriod returns a copy of parkingFeePeriod (section 2.79), or nil
// if the field is absent.
func (p PriceRuleType) ParkingFeePeriod() *Integer {
	return copyPointer(p.parkingFeePeriod)
}

// CarbonDioxideEmission returns a copy of carbonDioxideEmission (section
// 2.79), or nil if the field is absent.
func (p PriceRuleType) CarbonDioxideEmission() *Integer {
	return copyPointer(p.carbonDioxideEmission)
}

// RenewableGenerationPercentage returns a copy of
// renewableGenerationPercentage (section 2.79), or nil if the field is absent.
func (p PriceRuleType) RenewableGenerationPercentage() *Integer {
	return copyPointer(p.renewableGenerationPercentage)
}

// EnergyFee returns energyFee (section 2.79).
func (p PriceRuleType) EnergyFee() RationalNumberType {
	return p.energyFee
}

// ParkingFee returns a copy of parkingFee (section 2.79), or nil if the field
// is absent.
func (p PriceRuleType) ParkingFee() *RationalNumberType {
	return copyPointer(p.parkingFee)
}

// PowerRangeStart returns powerRangeStart (section 2.79).
func (p PriceRuleType) PowerRangeStart() RationalNumberType {
	return p.powerRangeStart
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (p PriceRuleType) CustomData() *CustomDataType {
	return copyPointer(p.customData)
}

// String returns a text form of the [PriceRuleType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	PriceRuleType{renewableGenerationPercentage: 40,
//		energyFee: RationalNumberType{exponent: -2, value: 35},
//		powerRangeStart: RationalNumberType{exponent: 0, value: 0}}
//
// The format may change between releases; do not parse it.
func (p PriceRuleType) String() string {
	text := newClassText("PriceRuleType")
	addOptional(text, "parkingFeePeriod", p.parkingFeePeriod)
	addOptional(text, "carbonDioxideEmission", p.carbonDioxideEmission)
	addOptional(
		text, "renewableGenerationPercentage", p.renewableGenerationPercentage,
	)
	text.add("energyFee", p.energyFee.String())
	addOptional(text, "parkingFee", p.parkingFee)
	text.add("powerRangeStart", p.powerRangeStart.String())
	addOptional(text, "customData", p.customData)

	return text.String()
}

// validate reports whether the [PriceRuleType] meets the rules of section 2.79
// and of the sections of its fields. It returns nil for every value from
// [NewPriceRuleType]. validate never panics.
func (p PriceRuleType) validate() error {
	return errors.Join(
		integerRange(
			"carbonDioxideEmission",
			nonNegativeType,
			nonNegativeRule,
			priceRuleSection,
			p.carbonDioxideEmission,
			minNonNegative,
			math.MaxInt32,
		),
		integerRange(
			"renewableGenerationPercentage",
			percentType,
			percentRule,
			priceRuleSection,
			p.renewableGenerationPercentage,
			minNonNegative,
			maxPercent,
		),
	)
}
