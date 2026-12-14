package ocpp21types

import (
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingPeriodType)(nil)

// ChargingPeriodTypeFields holds the validated fields of a
// [ChargingPeriodType] (section 2.15). Build each field with its own
// constructor; [NewChargingPeriodType] checks them.
type ChargingPeriodTypeFields struct {
	// TariffId is tariffId, string[0..60], 0..1. Spec: "Optional. Unique
	// identifier of the Tariff that was used to calculate cost. If not
	// provided, then cost was calculated by some other means." Set it to nil to
	// leave the field absent.
	TariffId *String60
	// StartPeriod is startPeriod, dateTime, 1..1. Spec: "Required. Start
	// timestamp of charging period. A period ends when the next period starts.
	// The last period ends when the session ends."
	StartPeriod DateTime
	// Dimensions is dimensions, [CostDimensionType], 0..* (section 2.31). Spec:
	// "Optional. List of volume per cost dimension for this charging period."
	// Set it to nil to leave the field absent; an empty list also leaves it
	// absent.
	Dimensions []CostDimensionType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingPeriodType is the OCPP 2.1 class ChargingPeriodType: "A
// ChargingPeriodType consists of a start time, and a list of possible values
// that influence this period, for example: amount of energy charged this
// period, maximum current during this period etc."
//
// Fields: tariffId (string[0..60], 0..1), startPeriod (dateTime, 1..1),
// dimensions ([CostDimensionType], 0..*) and customData ([CustomDataType],
// 0..1).
//
// The zero value ChargingPeriodType{} is valid.
//
// ChargingPeriodType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.15
// ChargingPeriodType.
type ChargingPeriodType struct {
	tariffId    *String60
	startPeriod DateTime
	dimensions  []CostDimensionType
	customData  *CustomDataType
}

// NewChargingPeriodType creates a new [ChargingPeriodType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Each item of Dimensions meets the rules of [CostDimensionType] (section
//     2.31). The Field of each error starts with "dimensions[i].".
func NewChargingPeriodType(
	fields ChargingPeriodTypeFields,
) (ChargingPeriodType, error) {
	chargingPeriod := ChargingPeriodType{
		tariffId:    copyPointer(fields.TariffId),
		startPeriod: fields.StartPeriod,
		dimensions:  cloneList(fields.Dimensions),
		customData:  copyPointer(fields.CustomData),
	}

	err := chargingPeriod.validate()
	if err != nil {
		return ChargingPeriodType{}, err
	}

	return chargingPeriod, nil
}

// TariffId returns a copy of tariffId (section 2.15), or nil if the field is
// absent.
func (c ChargingPeriodType) TariffId() *String60 {
	return copyPointer(c.tariffId)
}

// StartPeriod returns startPeriod (section 2.15).
func (c ChargingPeriodType) StartPeriod() DateTime {
	return c.startPeriod
}

// Dimensions returns a copy of dimensions (section 2.15), or nil if the field
// is absent. A change to the returned slice does not change the
// [ChargingPeriodType].
func (c ChargingPeriodType) Dimensions() []CostDimensionType {
	return slices.Clone(c.dimensions)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingPeriodType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingPeriodType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	ChargingPeriodType{tariffId: T-2026, startPeriod: 2026-12-14T08:00:00Z,
//		dimensions: [2 items]}
//
// The format may change between releases; do not parse it.
func (c ChargingPeriodType) String() string {
	text := newClassText("ChargingPeriodType")
	addOptional(text, "tariffId", c.tariffId)
	text.add("startPeriod", c.startPeriod.String())
	text.list("dimensions", len(c.dimensions))
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ChargingPeriodType] meets the rules of section
// 2.15 and of the sections of its fields. It returns nil for every value from
// [NewChargingPeriodType]. validate never panics.
func (c ChargingPeriodType) validate() error {
	return classItems("dimensions", c.dimensions)
}
