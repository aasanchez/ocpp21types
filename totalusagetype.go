package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*TotalUsageType)(nil)

// TotalUsageTypeFields holds the validated fields of a [TotalUsageType]
// (section 2.109). Build each field with its own constructor.
type TotalUsageTypeFields struct {
	// Energy is energy, decimal, 1..1. Spec: "Required."
	Energy Decimal
	// ChargingTime is chargingTime, integer, 1..1. Spec: "Required. Total
	// duration of the charging session (including the duration of charging and
	// not charging), in seconds."
	ChargingTime Integer
	// IdleTime is idleTime, integer, 1..1. Spec: "Required. Total duration of
	// the charging session where the EV was not charging (no energy was
	// transferred between EVSE and EV), in seconds."
	IdleTime Integer
	// ReservationTime is reservationTime, integer, 0..1. Spec: "Optional. Total
	// time of reservation in seconds." Set it to nil to leave the field absent.
	ReservationTime *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TotalUsageType is the OCPP 2.1 class TotalUsageType: "This contains the
// calculated usage of energy, charging time and idle time during a
// transaction."
//
// Fields: energy (decimal, 1..1), chargingTime (integer, 1..1), idleTime
// (integer, 1..1), reservationTime (integer, 0..1) and customData
// ([CustomDataType], 0..1).
//
// Section 2.109 states no rule beyond the field types, so every
// TotalUsageType, including the zero value TotalUsageType{}, is valid.
//
// Do not compare two TotalUsageType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.109 TotalUsageType.
type TotalUsageType struct {
	energy          Decimal
	chargingTime    Integer
	idleTime        Integer
	reservationTime *Integer
	customData      *CustomDataType
}

// NewTotalUsageType creates a new [TotalUsageType] from validated fields
// (section 2.109). It cannot fail: section 2.109 states no rule beyond the
// field types, which the field constructors check.
func NewTotalUsageType(fields TotalUsageTypeFields) TotalUsageType {
	return TotalUsageType{
		energy:          fields.Energy,
		chargingTime:    fields.ChargingTime,
		idleTime:        fields.IdleTime,
		reservationTime: copyPointer(fields.ReservationTime),
		customData:      copyPointer(fields.CustomData),
	}
}

// Energy returns energy (section 2.109).
func (t TotalUsageType) Energy() Decimal {
	return t.energy
}

// ChargingTime returns chargingTime (section 2.109).
func (t TotalUsageType) ChargingTime() Integer {
	return t.chargingTime
}

// IdleTime returns idleTime (section 2.109).
func (t TotalUsageType) IdleTime() Integer {
	return t.idleTime
}

// ReservationTime returns a copy of reservationTime (section 2.109), or nil if
// the field is absent.
func (t TotalUsageType) ReservationTime() *Integer {
	return copyPointer(t.reservationTime)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TotalUsageType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TotalUsageType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	TotalUsageType{energy: 12500, chargingTime: 3600, idleTime: 600}
//
// The format may change between releases; do not parse it.
func (t TotalUsageType) String() string {
	text := newClassText("TotalUsageType")
	text.add("energy", t.energy.String())
	text.add("chargingTime", t.chargingTime.String())
	text.add("idleTime", t.idleTime.String())
	addOptional(text, "reservationTime", t.reservationTime)
	addOptional(text, "customData", t.customData)

	return text.String()
}
