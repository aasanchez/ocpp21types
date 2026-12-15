package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*BatteryDataType)(nil)

// batteryDataSection is the section of Part 2 that defines BatteryDataType.
const batteryDataSection = "Datatypes 2.8"

// BatteryDataTypeFields holds the validated fields of a [BatteryDataType]
// (section 2.8). Build each field with its own constructor;
// [NewBatteryDataType] checks them.
type BatteryDataTypeFields struct {
	// EvseId is evseId, integer, 0 <= val, 1..1. Spec: "Required. Slot number
	// where battery is inserted or removed."
	EvseId Integer
	// SerialNumber is serialNumber, string[0..50], 1..1. Spec: "Required.
	// Serial number of battery."
	SerialNumber String50
	// SoC is soC, decimal, 0 <= val <= 100, 1..1. Spec: "Required. State of
	// charge"
	SoC Decimal
	// SoH is soH, decimal, 0 <= val <= 100, 1..1. Spec: "Required. State of
	// health"
	SoH Decimal
	// ProductionDate is productionDate, dateTime, 0..1. Spec: "Optional.
	// Production date of battery." Set it to nil to leave the field absent.
	ProductionDate *DateTime
	// VendorInfo is vendorInfo, string[0..500], 0..1. Spec: "Optional.
	// Vendor-specific info from battery in undefined format." Set it to nil to
	// leave the field absent.
	VendorInfo *String500
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// BatteryDataType is the OCPP 2.1 class BatteryDataType. Section 2.8 gives it
// no description.
//
// Fields: evseId (integer, 0 <= val, 1..1), serialNumber (string[0..50],
// 1..1), soC (decimal, 0 <= val <= 100, 1..1), soH (decimal, 0 <= val <= 100,
// 1..1), productionDate (dateTime, 0..1), vendorInfo (string[0..500], 0..1)
// and customData ([CustomDataType], 0..1).
//
// The zero value BatteryDataType{} is valid.
//
// Do not compare two BatteryDataType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.8 BatteryDataType.
type BatteryDataType struct {
	evseId         Integer
	serialNumber   String50
	soC            Decimal
	soH            Decimal
	productionDate *DateTime
	vendorInfo     *String500
	customData     *CustomDataType
}

// NewBatteryDataType creates a new [BatteryDataType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - EvseId is in the range "0 <= val" (section 2.8). A value out of the
//     range wraps [ErrInvalidValue].
//   - SoC is in the range "0 <= val <= 100" (section 2.8). A value out of the
//     range wraps [ErrInvalidValue].
//   - SoH is in the range "0 <= val <= 100" (section 2.8). A value out of the
//     range wraps [ErrInvalidValue].
func NewBatteryDataType(
	fields BatteryDataTypeFields,
) (BatteryDataType, error) {
	batteryData := BatteryDataType{
		evseId:         fields.EvseId,
		serialNumber:   fields.SerialNumber,
		soC:            fields.SoC,
		soH:            fields.SoH,
		productionDate: copyPointer(fields.ProductionDate),
		vendorInfo:     copyPointer(fields.VendorInfo),
		customData:     copyPointer(fields.CustomData),
	}

	err := batteryData.validate()
	if err != nil {
		return BatteryDataType{}, err
	}

	return batteryData, nil
}

// EvseId returns evseId (section 2.8).
func (b BatteryDataType) EvseId() Integer {
	return b.evseId
}

// SerialNumber returns serialNumber (section 2.8).
func (b BatteryDataType) SerialNumber() String50 {
	return b.serialNumber
}

// SoC returns soC (section 2.8).
func (b BatteryDataType) SoC() Decimal {
	return b.soC
}

// SoH returns soH (section 2.8).
func (b BatteryDataType) SoH() Decimal {
	return b.soH
}

// ProductionDate returns a copy of productionDate (section 2.8), or nil if the
// field is absent.
func (b BatteryDataType) ProductionDate() *DateTime {
	return copyPointer(b.productionDate)
}

// VendorInfo returns a copy of vendorInfo (section 2.8), or nil if the field
// is absent.
func (b BatteryDataType) VendorInfo() *String500 {
	return copyPointer(b.vendorInfo)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (b BatteryDataType) CustomData() *CustomDataType {
	return copyPointer(b.customData)
}

// String returns a text form of the [BatteryDataType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	BatteryDataType{evseId: 1, serialNumber: BAT-0042, soC: 85.5, soH: 97}
//
// The format may change between releases; do not parse it.
func (b BatteryDataType) String() string {
	text := newClassText("BatteryDataType")
	text.add("evseId", b.evseId.String())
	text.add("serialNumber", b.serialNumber.String())
	text.add("soC", b.soC.String())
	text.add("soH", b.soH.String())
	addOptional(text, "productionDate", b.productionDate)
	addOptional(text, "vendorInfo", b.vendorInfo)
	addOptional(text, "customData", b.customData)

	return text.String()
}

// validate reports whether the [BatteryDataType] meets the rules of section
// 2.8 and of the sections of its fields. It returns nil for every value from
// [NewBatteryDataType]. validate never panics.
func (b BatteryDataType) validate() error {
	return errors.Join(
		integerRange(
			"evseId",
			nonNegativeType,
			nonNegativeRule,
			batteryDataSection,
			&b.evseId,
			minNonNegative,
			math.MaxInt32,
		),
		decimalRange(
			"soC",
			percentDecimalType,
			percentRule,
			batteryDataSection,
			&b.soC,
			decimalZero,
			maxPercentText,
		),
		decimalRange(
			"soH",
			percentDecimalType,
			percentRule,
			batteryDataSection,
			&b.soH,
			decimalZero,
			maxPercentText,
		),
	)
}
