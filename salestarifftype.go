package ocpp21types

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*SalesTariffType)(nil)

const (
	// salesTariffSection is the section of Part 2 that defines SalesTariffType.
	salesTariffSection = "Datatypes 2.86"
	// salesTariffEntryRule is the description of salesTariffEntry in section
	// 2.86, with its cardinality.
	salesTariffEntryRule = "Required. Encapsulating element describing all " +
		"relevant details for one time interval of the SalesTariff. The " +
		"number of SalesTariffEntry elements is limited by the parameter " +
		"maxScheduleTuples. [cardinality 1..1024]"
	// salesTariffEntryField is the spec name of the field salesTariffEntry.
	salesTariffEntryField = "salesTariffEntry"
	// salesTariffEntryMax is the most items salesTariffEntry can hold
	// (cardinality 1..1024).
	salesTariffEntryMax = 1024
)

// SalesTariffTypeFields holds the validated fields of a [SalesTariffType]
// (section 2.86). Build each field with its own constructor;
// [NewSalesTariffType] checks them.
type SalesTariffTypeFields struct {
	// Id is id, integer, 0 <= val, 1..1. Spec: "Required. SalesTariff
	// identifier used to identify one sales tariff. An SAID remains a unique
	// identifier for one schedule throughout a charging session."
	Id Integer
	// SalesTariffDescription is salesTariffDescription, string[0..32], 0..1.
	// Spec: "Optional. A human readable title/short description of the sales
	// tariff e.g. for HMI display purposes." Set it to nil to leave the field
	// absent.
	SalesTariffDescription *String32
	// NumEPriceLevels is numEPriceLevels, integer, 0 <= val, 0..1. Spec:
	// "Optional. Defines the overall number of distinct price levels used
	// across all provided SalesTariff elements." Set it to nil to leave the
	// field absent.
	NumEPriceLevels *Integer
	// SalesTariffEntry is salesTariffEntry, [SalesTariffEntryType], 1..1024
	// (section 2.85). Spec: "Required. Encapsulating element describing all
	// relevant details for one time interval of the SalesTariff. The number of
	// SalesTariffEntry elements is limited by the parameter maxScheduleTuples."
	SalesTariffEntry []SalesTariffEntryType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// SalesTariffType is the OCPP 2.1 class SalesTariffType: "A SalesTariff
// provided by a Mobility Operator (EMSP) . NOTE: This dataType is based on
// dataTypes from ISO 15118-2."
//
// Fields: id (integer, 0 <= val, 1..1), salesTariffDescription (string[0..32],
// 0..1), numEPriceLevels (integer, 0 <= val, 0..1), salesTariffEntry
// ([SalesTariffEntryType], 1..1024) and customData ([CustomDataType], 0..1).
//
// The zero value SalesTariffType{} is not valid.
//
// SalesTariffType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.86 SalesTariffType.
type SalesTariffType struct {
	id                     Integer
	salesTariffDescription *String32
	numEPriceLevels        *Integer
	salesTariffEntry       []SalesTariffEntryType
	customData             *CustomDataType
}

// NewSalesTariffType creates a new [SalesTariffType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Id is in the range "0 <= val" (section 2.86). A value out of the range
//     wraps [ErrInvalidValue].
//   - NumEPriceLevels, when set, is in the range "0 <= val" (section 2.86). A
//     value out of the range wraps [ErrInvalidValue].
//   - SalesTariffEntry has 1 to 1024 items (section 2.86, cardinality
//     1..1024). An empty list wraps ErrEmptyValue; more items wrap
//     ErrInvalidValue.
//   - Each item of SalesTariffEntry meets the rules of [SalesTariffEntryType]
//     (section 2.85). The Field of each error starts with
//     "salesTariffEntry[i].".
func NewSalesTariffType(
	fields SalesTariffTypeFields,
) (SalesTariffType, error) {
	salesTariff := SalesTariffType{
		id:                     fields.Id,
		salesTariffDescription: copyPointer(fields.SalesTariffDescription),
		numEPriceLevels:        copyPointer(fields.NumEPriceLevels),
		salesTariffEntry:       cloneList(fields.SalesTariffEntry),
		customData:             copyPointer(fields.CustomData),
	}

	err := salesTariff.validate()
	if err != nil {
		return SalesTariffType{}, err
	}

	return salesTariff, nil
}

// Id returns id (section 2.86).
func (s SalesTariffType) Id() Integer {
	return s.id
}

// SalesTariffDescription returns a copy of salesTariffDescription (section
// 2.86), or nil if the field is absent.
func (s SalesTariffType) SalesTariffDescription() *String32 {
	return copyPointer(s.salesTariffDescription)
}

// NumEPriceLevels returns a copy of numEPriceLevels (section 2.86), or nil if
// the field is absent.
func (s SalesTariffType) NumEPriceLevels() *Integer {
	return copyPointer(s.numEPriceLevels)
}

// SalesTariffEntry returns a copy of salesTariffEntry (section 2.86). A change
// to the returned slice does not change the [SalesTariffType].
func (s SalesTariffType) SalesTariffEntry() []SalesTariffEntryType {
	return slices.Clone(s.salesTariffEntry)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (s SalesTariffType) CustomData() *CustomDataType {
	return copyPointer(s.customData)
}

// String returns a text form of the [SalesTariffType] for debugging. It lists
// each field that is set, in spec order, under its spec field name, and a list
// only by its length. For example:
//
//	SalesTariffType{id: 1, salesTariffEntry: [2 items]}
//
// The format may change between releases; do not parse it.
func (s SalesTariffType) String() string {
	text := newClassText("SalesTariffType")
	text.add("id", s.id.String())
	addOptional(text, "salesTariffDescription", s.salesTariffDescription)
	addOptional(text, "numEPriceLevels", s.numEPriceLevels)
	text.list(salesTariffEntryField, len(s.salesTariffEntry))
	addOptional(text, "customData", s.customData)

	return text.String()
}

// validate reports whether the [SalesTariffType] meets the rules of section
// 2.86 and of the sections of its fields. It returns nil for every value from
// [NewSalesTariffType]. validate never panics.
func (s SalesTariffType) validate() error {
	return errors.Join(
		integerRange(
			"id",
			nonNegativeType,
			nonNegativeRule,
			salesTariffSection,
			&s.id,
			minNonNegative,
			math.MaxInt32,
		),
		integerRange(
			"numEPriceLevels",
			nonNegativeType,
			nonNegativeRule,
			salesTariffSection,
			s.numEPriceLevels,
			minNonNegative,
			math.MaxInt32,
		),
		s.checkSalesTariffEntryCount(),
		classItems(salesTariffEntryField, s.salesTariffEntry),
	)
}

// checkSalesTariffEntryCount reports whether salesTariffEntry has 1 to 1024
// items (cardinality 1..1024).
func (s SalesTariffType) checkSalesTariffEntryCount() error {
	count := len(s.salesTariffEntry)
	if count == noLength {
		return emptyValue(
			salesTariffEntryField,
			"SalesTariffEntryType",
			salesTariffEntryRule,
			salesTariffSection,
		)
	}

	return maxItems(
		salesTariffEntryField,
		"SalesTariffEntryType",
		salesTariffEntryRule,
		salesTariffSection,
		count,
		salesTariffEntryMax,
	)
}
