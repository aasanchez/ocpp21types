package ocpp21types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TotalCostType)(nil)

const (
	// totalCostSection is the section of Part 2 that defines TotalCostType.
	totalCostSection = "Datatypes 2.107"
	// typeOfCostRule is the description of typeOfCost in section 2.107.
	typeOfCostRule = "Required. Type of cost: normal or the minimum or " +
		"maximum cost."
)

// TotalCostTypeFields holds the validated fields of a [TotalCostType] (section
// 2.107). Build each field with its own constructor; [NewTotalCostType] checks
// them.
type TotalCostTypeFields struct {
	// Currency is currency, string[0..3], 1..1. Spec: "Required. Currency of
	// the costs in ISO 4217 Code."
	Currency String3
	// TypeOfCost is typeOfCost, [TariffCostEnumType], 1..1 (section 3.98).
	// Spec: "Required. Type of cost: normal or the minimum or maximum cost."
	TypeOfCost TariffCostEnumType
	// Fixed is fixed, [PriceType], 0..1 (section 2.80). Spec: "Optional. Total
	// sum of all flat fees in the specified currency, except for
	// TariffFixedPriceTypes with conditions.isReservation = true (counted in
	// reservation)." Set it to nil to leave the field absent.
	Fixed *PriceType
	// Energy is energy, [PriceType], 0..1 (section 2.80). Spec: "Optional.
	// Total sum of all the cost of all the energy used, in the specified
	// currency." Set it to nil to leave the field absent.
	Energy *PriceType
	// ChargingTime is chargingTime, [PriceType], 0..1 (section 2.80). Spec:
	// "Optional. Total sum of all the cost related to duration of charging
	// during this transaction, in the specified currency." Set it to nil to
	// leave the field absent.
	ChargingTime *PriceType
	// IdleTime is idleTime, [PriceType], 0..1 (section 2.80). Spec: "Optional.
	// Total sum of all the cost related to idle time of this transaction,
	// including fixed price components, in the specified currency." Set it to
	// nil to leave the field absent.
	IdleTime *PriceType
	// ReservationTime is reservationTime, [PriceType], 0..1 (section 2.80).
	// Spec: "Optional. Sum of all time-based cost related to reservation, i.e.
	// TariffType.reservationTime, in the specified currency." Set it to nil to
	// leave the field absent.
	ReservationTime *PriceType
	// Total is total, [TotalPriceType], 1..1 (section 2.108). Spec: "Required.
	// Total of associated cost elements for fixed, energy, chargingTime,
	// idleTime and reservation."
	Total TotalPriceType
	// ReservationFixed is reservationFixed, [PriceType], 0..1 (section 2.80).
	// Spec: "Optional. Sum of fixed cost related to reservation, i.e.
	// TariffType.reservationFixed, in the specified currency." Set it to nil to
	// leave the field absent.
	ReservationFixed *PriceType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TotalCostType is the OCPP 2.1 class TotalCostType: "This contains the cost
// calculated during a transaction. It is used both for running cost and final
// cost of the transaction."
//
// Fields: currency (string[0..3], 1..1), typeOfCost ([TariffCostEnumType],
// 1..1), fixed ([PriceType], 0..1), energy ([PriceType], 0..1), chargingTime
// ([PriceType], 0..1), idleTime ([PriceType], 0..1), reservationTime
// ([PriceType], 0..1), total ([TotalPriceType], 1..1), reservationFixed
// ([PriceType], 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value TotalCostType{} is not valid.
//
// Do not compare two TotalCostType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.107 TotalCostType.
type TotalCostType struct {
	currency         String3
	typeOfCost       TariffCostEnumType
	fixed            *PriceType
	energy           *PriceType
	chargingTime     *PriceType
	idleTime         *PriceType
	reservationTime  *PriceType
	total            TotalPriceType
	reservationFixed *PriceType
	customData       *CustomDataType
}

// NewTotalCostType creates a new [TotalCostType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - TypeOfCost is "Required" and is a [TariffCostEnumType] value (sections
//     2.107 and 3.98). An empty value wraps [ErrEmptyValue]; any other value
//     wraps [ErrInvalidValue].
//   - Fixed, when set, meets the rules of [PriceType] (section 2.80). The
//     Field of its error starts with "fixed.".
//   - Energy, when set, meets the rules of [PriceType] (section 2.80). The
//     Field of its error starts with "energy.".
//   - ChargingTime, when set, meets the rules of [PriceType] (section 2.80).
//     The Field of its error starts with "chargingTime.".
//   - IdleTime, when set, meets the rules of [PriceType] (section 2.80). The
//     Field of its error starts with "idleTime.".
//   - ReservationTime, when set, meets the rules of [PriceType] (section
//     2.80). The Field of its error starts with "reservationTime.".
//   - Total meets the rules of [TotalPriceType] (section 2.108). The Field of
//     its error starts with "total.".
//   - ReservationFixed, when set, meets the rules of [PriceType] (section
//     2.80). The Field of its error starts with "reservationFixed.".
func NewTotalCostType(
	fields TotalCostTypeFields,
) (TotalCostType, error) {
	totalCost := TotalCostType{
		currency:         fields.Currency,
		typeOfCost:       fields.TypeOfCost,
		fixed:            copyPointer(fields.Fixed),
		energy:           copyPointer(fields.Energy),
		chargingTime:     copyPointer(fields.ChargingTime),
		idleTime:         copyPointer(fields.IdleTime),
		reservationTime:  copyPointer(fields.ReservationTime),
		total:            fields.Total,
		reservationFixed: copyPointer(fields.ReservationFixed),
		customData:       copyPointer(fields.CustomData),
	}

	err := totalCost.validate()
	if err != nil {
		return TotalCostType{}, err
	}

	return totalCost, nil
}

// Currency returns currency (section 2.107).
func (t TotalCostType) Currency() String3 {
	return t.currency
}

// TypeOfCost returns typeOfCost (section 2.107).
func (t TotalCostType) TypeOfCost() TariffCostEnumType {
	return t.typeOfCost
}

// Fixed returns a copy of fixed (section 2.107), or nil if the field is
// absent.
func (t TotalCostType) Fixed() *PriceType {
	return copyPointer(t.fixed)
}

// Energy returns a copy of energy (section 2.107), or nil if the field is
// absent.
func (t TotalCostType) Energy() *PriceType {
	return copyPointer(t.energy)
}

// ChargingTime returns a copy of chargingTime (section 2.107), or nil if the
// field is absent.
func (t TotalCostType) ChargingTime() *PriceType {
	return copyPointer(t.chargingTime)
}

// IdleTime returns a copy of idleTime (section 2.107), or nil if the field is
// absent.
func (t TotalCostType) IdleTime() *PriceType {
	return copyPointer(t.idleTime)
}

// ReservationTime returns a copy of reservationTime (section 2.107), or nil if
// the field is absent.
func (t TotalCostType) ReservationTime() *PriceType {
	return copyPointer(t.reservationTime)
}

// Total returns total (section 2.107).
func (t TotalCostType) Total() TotalPriceType {
	return t.total
}

// ReservationFixed returns a copy of reservationFixed (section 2.107), or nil
// if the field is absent.
func (t TotalCostType) ReservationFixed() *PriceType {
	return copyPointer(t.reservationFixed)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TotalCostType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TotalCostType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	TotalCostType{currency: EUR, typeOfCost: NormalCost,
//		total: TotalPriceType{inclTax: 3.78}}
//
// The format may change between releases; do not parse it.
func (t TotalCostType) String() string {
	text := newClassText("TotalCostType")
	text.add("currency", t.currency.String())
	text.add("typeOfCost", t.typeOfCost.String())
	addOptional(text, "fixed", t.fixed)
	addOptional(text, "energy", t.energy)
	addOptional(text, "chargingTime", t.chargingTime)
	addOptional(text, "idleTime", t.idleTime)
	addOptional(text, "reservationTime", t.reservationTime)
	text.add("total", t.total.String())
	addOptional(text, "reservationFixed", t.reservationFixed)
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TotalCostType] meets the rules of section
// 2.107 and of the sections of its fields. It returns nil for every value from
// [NewTotalCostType]. validate never panics.
func (t TotalCostType) validate() error {
	return errors.Join(
		requiredEnum(
			"typeOfCost",
			"TariffCostEnumType",
			t.typeOfCost,
			typeOfCostRule,
			totalCostSection,
			"Enumerations 3.98",
		),
		optionalClass("fixed", t.fixed),
		optionalClass("energy", t.energy),
		optionalClass("chargingTime", t.chargingTime),
		optionalClass("idleTime", t.idleTime),
		optionalClass("reservationTime", t.reservationTime),
		inField("total", t.total.validate()),
		optionalClass("reservationFixed", t.reservationFixed),
	)
}
