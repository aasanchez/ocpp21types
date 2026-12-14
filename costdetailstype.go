package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*CostDetailsType)(nil)

// CostDetailsTypeFields holds the validated fields of a [CostDetailsType]
// (section 2.30). Build each field with its own constructor;
// [NewCostDetailsType] checks them.
type CostDetailsTypeFields struct {
	// FailureToCalculate is failureToCalculate, boolean, 0..1. Spec: "Optional.
	// If set to true, then Charging Station has failed to calculate the cost."
	// Set it to nil to leave the field absent.
	FailureToCalculate *bool
	// FailureReason is failureReason, string[0..500], 0..1. Spec: "Optional.
	// Optional human-readable reason text in case of failure to calculate." Set
	// it to nil to leave the field absent.
	FailureReason *String500
	// ChargingPeriods is chargingPeriods, [ChargingPeriodType], 0..* (section
	// 2.15). Spec: "Optional. List of Charging Periods that make up this
	// charging session. A finished session has of 1 or more periods, where each
	// period has a different list of dimensions that determined the price. When
	// sent as a running cost update during a transaction chargingPeriods are
	// omitted." Set it to nil to leave the field absent; an empty list also
	// leaves it absent.
	ChargingPeriods []ChargingPeriodType
	// TotalCost is totalCost, [TotalCostType], 1..1 (section 2.107). Spec:
	// "Required. Total sum of all the costs of this transaction in the
	// specified currency."
	TotalCost TotalCostType
	// TotalUsage is totalUsage, [TotalUsageType], 1..1 (section 2.109). Spec:
	// "Required. Total usage of energy and time"
	TotalUsage TotalUsageType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// CostDetailsType is the OCPP 2.1 class CostDetailsType: "CostDetailsType
// contains the cost as calculated by Charging Station based on provided
// TariffType."
//
// Fields: failureToCalculate (boolean, 0..1), failureReason (string[0..500],
// 0..1), chargingPeriods ([ChargingPeriodType], 0..*), totalCost
// ([TotalCostType], 1..1), totalUsage ([TotalUsageType], 1..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value CostDetailsType{} is not valid.
//
// CostDetailsType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.30 CostDetailsType.
type CostDetailsType struct {
	failureToCalculate *bool
	failureReason      *String500
	chargingPeriods    []ChargingPeriodType
	totalCost          TotalCostType
	totalUsage         TotalUsageType
	customData         *CustomDataType
}

// NewCostDetailsType creates a new [CostDetailsType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Each item of ChargingPeriods meets the rules of [ChargingPeriodType]
//     (section 2.15). The Field of each error starts with
//     "chargingPeriods[i].".
//   - TotalCost meets the rules of [TotalCostType] (section 2.107). The Field
//     of its error starts with "totalCost.".
func NewCostDetailsType(
	fields CostDetailsTypeFields,
) (CostDetailsType, error) {
	costDetails := CostDetailsType{
		failureToCalculate: copyPointer(fields.FailureToCalculate),
		failureReason:      copyPointer(fields.FailureReason),
		chargingPeriods:    cloneList(fields.ChargingPeriods),
		totalCost:          fields.TotalCost,
		totalUsage:         fields.TotalUsage,
		customData:         copyPointer(fields.CustomData),
	}

	err := costDetails.validate()
	if err != nil {
		return CostDetailsType{}, err
	}

	return costDetails, nil
}

// FailureToCalculate returns a copy of failureToCalculate (section 2.30), or
// nil if the field is absent.
func (c CostDetailsType) FailureToCalculate() *bool {
	return copyPointer(c.failureToCalculate)
}

// FailureReason returns a copy of failureReason (section 2.30), or nil if the
// field is absent.
func (c CostDetailsType) FailureReason() *String500 {
	return copyPointer(c.failureReason)
}

// ChargingPeriods returns a copy of chargingPeriods (section 2.30), or nil if
// the field is absent. A change to the returned slice does not change the
// [CostDetailsType].
func (c CostDetailsType) ChargingPeriods() []ChargingPeriodType {
	return slices.Clone(c.chargingPeriods)
}

// TotalCost returns totalCost (section 2.30).
func (c CostDetailsType) TotalCost() TotalCostType {
	return c.totalCost
}

// TotalUsage returns totalUsage (section 2.30).
func (c CostDetailsType) TotalUsage() TotalUsageType {
	return c.totalUsage
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c CostDetailsType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [CostDetailsType] for debugging. It lists
// each field that is set, in spec order, under its spec field name, and a list
// only by its length. For example:
//
//	CostDetailsType{chargingPeriods: [1 item],
//		totalCost: TotalCostType{currency: EUR, typeOfCost: NormalCost,
//		total: TotalPriceType{inclTax: 3.78}},
//		totalUsage: TotalUsageType{energy: 12500, chargingTime: 3600,
//		idleTime: 600}}
//
// The format may change between releases; do not parse it.
func (c CostDetailsType) String() string {
	text := newClassText("CostDetailsType")
	addOptionalBool(text, "failureToCalculate", c.failureToCalculate)
	addOptional(text, "failureReason", c.failureReason)
	text.list("chargingPeriods", len(c.chargingPeriods))
	text.add("totalCost", c.totalCost.String())
	text.add("totalUsage", c.totalUsage.String())
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [CostDetailsType] meets the rules of section
// 2.30 and of the sections of its fields. It returns nil for every value from
// [NewCostDetailsType]. validate never panics.
func (c CostDetailsType) validate() error {
	return errors.Join(
		classItems("chargingPeriods", c.chargingPeriods),
		inField("totalCost", c.totalCost.validate()),
	)
}
