package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*TransactionLimitType)(nil)

const (
	// transactionLimitSection is the section of Part 2 that defines
	// TransactionLimitType.
	transactionLimitSection = "Datatypes 2.110"
	// percentType is an integer field type that the spec writes as
	// "integer, 0 <= val <= 100".
	percentType = "integer, 0 <= val <= 100"
	// percentRule is the range of a percentType field.
	percentRule = "0 <= val <= 100"
	// maxPercent is the largest value of a percentType field.
	maxPercent = 100
)

// TransactionLimitTypeFields holds the validated fields of a
// [TransactionLimitType] (section 2.110). Build each field with its own
// constructor; [NewTransactionLimitType] checks them.
type TransactionLimitTypeFields struct {
	// MaxCost is maxCost, decimal, 0..1. Spec: "Optional. Maximum allowed
	// cost of transaction in currency of tariff." Set it to nil to leave
	// the field absent.
	MaxCost *Decimal
	// MaxEnergy is maxEnergy, decimal, 0..1. Spec: "Optional. Maximum
	// allowed energy in Wh to charge in transaction." Set it to nil to
	// leave the field absent.
	MaxEnergy *Decimal
	// MaxTime is maxTime, integer, 0..1. Spec: "Optional. Maximum duration
	// of transaction in seconds from start to end." Set it to nil to leave
	// the field absent.
	MaxTime *Integer
	// MaxSoC is maxSoC, integer, 0 <= val <= 100, 0..1. Spec: "Optional.
	// Maximum State of Charge of EV in percentage." Set it to nil to leave
	// the field absent.
	MaxSoC *Integer
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TransactionLimitType is the OCPP 2.1 class TransactionLimitType: "Cost,
// energy, time or SoC limit for a transaction."
//
// Fields: maxCost (decimal, 0..1), maxEnergy (decimal, 0..1), maxTime
// (integer, 0..1), maxSoC (integer, 0 <= val <= 100, 0..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value TransactionLimitType{} is valid: every field is optional.
//
// Do not compare two TransactionLimitType values with ==: each optional
// field is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.110
// TransactionLimitType.
type TransactionLimitType struct {
	maxCost    *Decimal
	maxEnergy  *Decimal
	maxTime    *Integer
	maxSoC     *Integer
	customData *CustomDataType
}

// NewTransactionLimitType creates a new [TransactionLimitType] from
// validated fields.
//
// It returns a [*ValidationError] for the field "maxSoC" if:
//   - MaxSoC is set and is not from 0 to 100 ("integer, 0 <= val <= 100",
//     section 2.110). The error wraps [ErrInvalidValue].
func NewTransactionLimitType(
	fields TransactionLimitTypeFields,
) (TransactionLimitType, error) {
	limit := TransactionLimitType{
		maxCost:    copyPointer(fields.MaxCost),
		maxEnergy:  copyPointer(fields.MaxEnergy),
		maxTime:    copyPointer(fields.MaxTime),
		maxSoC:     copyPointer(fields.MaxSoC),
		customData: copyPointer(fields.CustomData),
	}

	err := limit.validate()
	if err != nil {
		return TransactionLimitType{}, err
	}

	return limit, nil
}

// MaxCost returns a copy of maxCost (section 2.110), or nil if the field is
// absent.
func (t TransactionLimitType) MaxCost() *Decimal {
	return copyPointer(t.maxCost)
}

// MaxEnergy returns a copy of maxEnergy (section 2.110), or nil if the
// field is absent.
func (t TransactionLimitType) MaxEnergy() *Decimal {
	return copyPointer(t.maxEnergy)
}

// MaxTime returns a copy of maxTime (section 2.110), or nil if the field is
// absent.
func (t TransactionLimitType) MaxTime() *Integer {
	return copyPointer(t.maxTime)
}

// MaxSoC returns a copy of maxSoC (section 2.110), or nil if the field is
// absent.
func (t TransactionLimitType) MaxSoC() *Integer {
	return copyPointer(t.maxSoC)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TransactionLimitType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TransactionLimitType] for debugging.
// It lists each field that is set, in spec order, under its spec field
// name. For example:
//
//	TransactionLimitType{maxEnergy: 20000, maxSoC: 80}
//
// The format may change between releases; do not parse it.
func (t TransactionLimitType) String() string {
	text := newClassText("TransactionLimitType")
	addOptional(text, "maxCost", t.maxCost)
	addOptional(text, "maxEnergy", t.maxEnergy)
	addOptional(text, "maxTime", t.maxTime)
	addOptional(text, "maxSoC", t.maxSoC)
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TransactionLimitType] meets the rules of
// section 2.110. It returns nil for every value from
// [NewTransactionLimitType] and for the zero value TransactionLimitType{}.
// validate never panics.
func (t TransactionLimitType) validate() error {
	return integerRange(
		"maxSoC",
		percentType,
		percentRule,
		transactionLimitSection,
		t.maxSoC,
		minNonNegative,
		maxPercent,
	)
}
