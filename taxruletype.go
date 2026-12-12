package ocpp21types

import (
	"fmt"
	"math"
	"strconv"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TaxRuleType)(nil)

// taxRuleSection is the section of Part 2 that defines TaxRuleType.
const taxRuleSection = "Datatypes 2.106"

// TaxRuleTypeFields holds the validated fields of a [TaxRuleType] (section
// 2.106). Build each field with its own constructor; [NewTaxRuleType] checks
// them.
type TaxRuleTypeFields struct {
	// TaxRuleID is taxRuleID, integer, 0 <= val, 1..1. Spec: "Required. Id for
	// the tax rule."
	TaxRuleID Integer
	// TaxRuleName is taxRuleName, string[0..100], 0..1. Spec: "Optional. Human
	// readable string to identify the tax rule." Set it to nil to leave the
	// field absent.
	TaxRuleName *String100
	// TaxIncludedInPrice is taxIncludedInPrice, boolean, 0..1. Spec: "Optional.
	// Indicates whether the tax is included in any price or not." Set it to nil
	// to leave the field absent.
	TaxIncludedInPrice *bool
	// AppliesToEnergyFee is appliesToEnergyFee, boolean, 1..1. Spec: "Required.
	// Indicates whether this tax applies to Energy Fees."
	AppliesToEnergyFee bool
	// AppliesToParkingFee is appliesToParkingFee, boolean, 1..1. Spec:
	// "Required. Indicates whether this tax applies to Parking Fees."
	AppliesToParkingFee bool
	// AppliesToOverstayFee is appliesToOverstayFee, boolean, 1..1. Spec:
	// "Required. Indicates whether this tax applies to Overstay Fees."
	AppliesToOverstayFee bool
	// AppliesToMinimumMaximumCost is appliesToMinimumMaximumCost, boolean,
	// 1..1. Spec: "Required. Indicates whether this tax applies to
	// Minimum/Maximum Cost."
	AppliesToMinimumMaximumCost bool
	// TaxRate is taxRate, [RationalNumberType], 1..1 (section 2.81). Spec:
	// "Required. Percentage of the total amount of applying fee (energy,
	// parking, overstay, MinimumCost and/or MaximumCost)."
	TaxRate RationalNumberType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TaxRuleType is the OCPP 2.1 class TaxRuleType: "Part of ISO 15118-20 price
// schedule."
//
// Fields: taxRuleID (integer, 0 <= val, 1..1), taxRuleName (string[0..100],
// 0..1), taxIncludedInPrice (boolean, 0..1), appliesToEnergyFee (boolean,
// 1..1), appliesToParkingFee (boolean, 1..1), appliesToOverstayFee (boolean,
// 1..1), appliesToMinimumMaximumCost (boolean, 1..1), taxRate
// ([RationalNumberType], 1..1) and customData ([CustomDataType], 0..1).
//
// The zero value TaxRuleType{} is valid.
//
// Do not compare two TaxRuleType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.106 TaxRuleType.
type TaxRuleType struct {
	taxRuleID                   Integer
	taxRuleName                 *String100
	taxIncludedInPrice          *bool
	appliesToEnergyFee          bool
	appliesToParkingFee         bool
	appliesToOverstayFee        bool
	appliesToMinimumMaximumCost bool
	taxRate                     RationalNumberType
	customData                  *CustomDataType
}

// NewTaxRuleType creates a new [TaxRuleType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - TaxRuleID is in the range "0 <= val" (section 2.106). A value out of the
//     range wraps [ErrInvalidValue].
func NewTaxRuleType(
	fields TaxRuleTypeFields,
) (TaxRuleType, error) {
	taxRule := TaxRuleType{
		taxRuleID:                   fields.TaxRuleID,
		taxRuleName:                 copyPointer(fields.TaxRuleName),
		taxIncludedInPrice:          copyPointer(fields.TaxIncludedInPrice),
		appliesToEnergyFee:          fields.AppliesToEnergyFee,
		appliesToParkingFee:         fields.AppliesToParkingFee,
		appliesToOverstayFee:        fields.AppliesToOverstayFee,
		appliesToMinimumMaximumCost: fields.AppliesToMinimumMaximumCost,
		taxRate:                     fields.TaxRate,
		customData:                  copyPointer(fields.CustomData),
	}

	err := taxRule.validate()
	if err != nil {
		return TaxRuleType{}, err
	}

	return taxRule, nil
}

// TaxRuleID returns taxRuleID (section 2.106).
func (t TaxRuleType) TaxRuleID() Integer {
	return t.taxRuleID
}

// TaxRuleName returns a copy of taxRuleName (section 2.106), or nil if the
// field is absent.
func (t TaxRuleType) TaxRuleName() *String100 {
	return copyPointer(t.taxRuleName)
}

// TaxIncludedInPrice returns a copy of taxIncludedInPrice (section 2.106), or
// nil if the field is absent.
func (t TaxRuleType) TaxIncludedInPrice() *bool {
	return copyPointer(t.taxIncludedInPrice)
}

// AppliesToEnergyFee returns appliesToEnergyFee (section 2.106).
func (t TaxRuleType) AppliesToEnergyFee() bool {
	return t.appliesToEnergyFee
}

// AppliesToParkingFee returns appliesToParkingFee (section 2.106).
func (t TaxRuleType) AppliesToParkingFee() bool {
	return t.appliesToParkingFee
}

// AppliesToOverstayFee returns appliesToOverstayFee (section 2.106).
func (t TaxRuleType) AppliesToOverstayFee() bool {
	return t.appliesToOverstayFee
}

// AppliesToMinimumMaximumCost returns appliesToMinimumMaximumCost (section
// 2.106).
func (t TaxRuleType) AppliesToMinimumMaximumCost() bool {
	return t.appliesToMinimumMaximumCost
}

// TaxRate returns taxRate (section 2.106).
func (t TaxRuleType) TaxRate() RationalNumberType {
	return t.taxRate
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TaxRuleType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TaxRuleType] for debugging. It lists each
// field that is set, in spec order, under its spec field name. For example:
//
//	TaxRuleType{taxRuleID: 1, taxRuleName: VAT, taxIncludedInPrice: true,
//		appliesToEnergyFee: true, appliesToParkingFee: true,
//		appliesToOverstayFee: true, appliesToMinimumMaximumCost: true,
//		taxRate: RationalNumberType{exponent: -1, value: 210}}
//
// The format may change between releases; do not parse it.
func (t TaxRuleType) String() string {
	text := newClassText("TaxRuleType")
	text.add("taxRuleID", t.taxRuleID.String())
	addOptional(text, "taxRuleName", t.taxRuleName)
	addOptionalBool(text, "taxIncludedInPrice", t.taxIncludedInPrice)
	text.add("appliesToEnergyFee", strconv.FormatBool(t.appliesToEnergyFee))
	text.add("appliesToParkingFee", strconv.FormatBool(t.appliesToParkingFee))
	text.add("appliesToOverstayFee", strconv.FormatBool(t.appliesToOverstayFee))
	text.add(
		"appliesToMinimumMaximumCost",
		strconv.FormatBool(t.appliesToMinimumMaximumCost),
	)
	text.add("taxRate", t.taxRate.String())
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TaxRuleType] meets the rules of section 2.106
// and of the sections of its fields. It returns nil for every value from
// [NewTaxRuleType]. validate never panics.
func (t TaxRuleType) validate() error {
	return integerRange(
		"taxRuleID",
		nonNegativeType,
		nonNegativeRule,
		taxRuleSection,
		&t.taxRuleID,
		minNonNegative,
		math.MaxInt32,
	)
}
