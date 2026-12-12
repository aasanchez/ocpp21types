package ocpp21types

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*AbsolutePriceScheduleType)(nil)

const (
	// absolutePriceScheduleSection is the section of Part 2 that defines
	// AbsolutePriceScheduleType.
	absolutePriceScheduleSection = "Datatypes 2.1"
	// priceRuleStacksRule is the description of priceRuleStacks in section 2.1,
	// with its cardinality.
	priceRuleStacksRule = "Required. A set of pricing rules for parking and" +
		" energy costs. [cardinality 1..1024]"
	// taxRulesRule is the description of taxRules in section 2.1, with its
	// cardinality.
	//nolint:dupword // The spec text repeats the word.
	taxRulesRule = "Optional. Optional. Describes the applicable tax " +
		"rule(s) for this price schedule. [cardinality 0..10]"
	// additionalSelectedServicesRule is the description of
	// additionalSelectedServices in section 2.1, with its cardinality.
	//nolint:dupword // The spec text repeats the word.
	additionalSelectedServicesRule = "Optional. Optional. A set of prices " +
		"for optional services (e.g. valet, carwash). [cardinality 0..5]"
	// priceRuleStacksField is the spec name of the field priceRuleStacks.
	priceRuleStacksField = "priceRuleStacks"
	// priceRuleStacksMax is the most items priceRuleStacks can hold
	// (cardinality 1..1024).
	priceRuleStacksMax = 1024
	// taxRulesField is the spec name of the field taxRules.
	taxRulesField = "taxRules"
	// taxRulesMax is the most items taxRules can hold (cardinality 0..10).
	taxRulesMax = 10
	// additionalSelectedServicesField is the spec name of the field
	// additionalSelectedServices.
	additionalSelectedServicesField = "additionalSelectedServices"
	// additionalSelectedServicesMax is the most items
	// additionalSelectedServices can hold (cardinality 0..5).
	additionalSelectedServicesMax = 5
)

// AbsolutePriceScheduleTypeFields holds the validated fields of an
// [AbsolutePriceScheduleType] (section 2.1). Build each field with its own
// constructor; [NewAbsolutePriceScheduleType] checks them.
type AbsolutePriceScheduleTypeFields struct {
	// TimeAnchor is timeAnchor, dateTime, 1..1. Spec: "Required. Starting point
	// of price schedule."
	TimeAnchor DateTime
	// PriceScheduleID is priceScheduleID, integer, 0 <= val, 1..1. Spec:
	// "Required. Unique ID of price schedule"
	PriceScheduleID Integer
	// PriceScheduleDescription is priceScheduleDescription, string[0..160],
	// 0..1. Spec: "Optional. Description of the price schedule." Set it to nil
	// to leave the field absent.
	PriceScheduleDescription *String160
	// Currency is currency, string[0..3], 1..1. Spec: "Required. Currency
	// according to ISO 4217."
	Currency String3
	// Language is language, string[0..8], 1..1. Spec: "Required. String that
	// indicates what language is used for the human readable strings in the
	// price schedule. Based on ISO 639."
	Language String8
	// PriceAlgorithm is priceAlgorithm, string[0..2000], 1..1. Spec: "Required.
	// A string in URN notation which shall uniquely identify an algorithm that
	// defines how to compute an energy fee sum for a specific power profile
	// based on the EnergyFee information from the PriceRule elements."
	PriceAlgorithm String2000
	// PriceRuleStacks is priceRuleStacks, [PriceRuleStackType], 1..1024
	// (section 2.78). Spec: "Required. A set of pricing rules for parking and
	// energy costs."
	PriceRuleStacks []PriceRuleStackType
	// TaxRules is taxRules, [TaxRuleType], 0..10 (section 2.106). Spec:
	// "Optional. Optional. Describes the applicable tax rule(s) for this price
	// schedule." Set it to nil to leave the field absent; an empty list also
	// leaves it absent.
	TaxRules []TaxRuleType
	// AdditionalSelectedServices is additionalSelectedServices,
	// [AdditionalSelectedServicesType], 0..5 (section 2.4). Spec: "Optional.
	// Optional. A set of prices for optional services (e.g. valet, carwash)."
	// Set it to nil to leave the field absent; an empty list also leaves it
	// absent.
	AdditionalSelectedServices []AdditionalSelectedServicesType
	// OverstayRuleList is overstayRuleList, [OverstayRuleListType], 0..1
	// (section 2.73). Spec: "Optional. Optional. A set of overstay rules that
	// allows for escalation of charges after the overstay is triggered." Set it
	// to nil to leave the field absent.
	OverstayRuleList *OverstayRuleListType
	// MinimumCost is minimumCost, [RationalNumberType], 0..1 (section 2.81).
	// Spec: "Optional. Optional. Minimum amount to be billed for the overall
	// charging session (e.g. including energy, parking, and overstay)." Set it
	// to nil to leave the field absent.
	MinimumCost *RationalNumberType
	// MaximumCost is maximumCost, [RationalNumberType], 0..1 (section 2.81).
	// Spec: "Optional. Optional. Maximum amount to be billed for the overall
	// charging session (e.g. including energy, parking, and overstay)." Set it
	// to nil to leave the field absent.
	MaximumCost *RationalNumberType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// AbsolutePriceScheduleType is the OCPP 2.1 class AbsolutePriceScheduleType:
// "The AbsolutePriceScheduleType is modeled after the same type that is
// defined in ISO 15118-20, such that if it is supplied by an EMSP as a signed
// EXI message, the conversion from EXI to JSON (in OCPP) and back to EXI (for
// ISO 15118-20) does not change the digest and therefore does not invalidate
// the signature."
//
// Fields: timeAnchor (dateTime, 1..1), priceScheduleID (integer, 0 <= val,
// 1..1), priceScheduleDescription (string[0..160], 0..1), currency
// (string[0..3], 1..1), language (string[0..8], 1..1), priceAlgorithm
// (string[0..2000], 1..1), priceRuleStacks ([PriceRuleStackType], 1..1024),
// taxRules ([TaxRuleType], 0..10), additionalSelectedServices
// ([AdditionalSelectedServicesType], 0..5), overstayRuleList
// ([OverstayRuleListType], 0..1), minimumCost ([RationalNumberType], 0..1),
// maximumCost ([RationalNumberType], 0..1) and customData ([CustomDataType],
// 0..1).
//
// The zero value AbsolutePriceScheduleType{} is not valid.
//
// AbsolutePriceScheduleType holds a list, so == does not compile for it.
// Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.1
// AbsolutePriceScheduleType.
type AbsolutePriceScheduleType struct {
	timeAnchor                 DateTime
	priceScheduleID            Integer
	priceScheduleDescription   *String160
	currency                   String3
	language                   String8
	priceAlgorithm             String2000
	priceRuleStacks            []PriceRuleStackType
	taxRules                   []TaxRuleType
	additionalSelectedServices []AdditionalSelectedServicesType
	overstayRuleList           *OverstayRuleListType
	minimumCost                *RationalNumberType
	maximumCost                *RationalNumberType
	customData                 *CustomDataType
}

// NewAbsolutePriceScheduleType creates a new [AbsolutePriceScheduleType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - PriceScheduleID is in the range "0 <= val" (section 2.1). A value out of
//     the range wraps [ErrInvalidValue].
//   - PriceRuleStacks has 1 to 1024 items (section 2.1, cardinality 1..1024).
//     An empty list wraps ErrEmptyValue; more items wrap ErrInvalidValue.
//   - Each item of PriceRuleStacks meets the rules of [PriceRuleStackType]
//     (section 2.78). The Field of each error starts with
//     "priceRuleStacks[i].".
//   - TaxRules has at most 10 items (section 2.1, cardinality 0..10). More
//     items wrap ErrInvalidValue.
//   - Each item of TaxRules meets the rules of [TaxRuleType] (section 2.106).
//     The Field of each error starts with "taxRules[i].".
//   - AdditionalSelectedServices has at most 5 items (section 2.1, cardinality
//     0..5). More items wrap ErrInvalidValue.
//   - OverstayRuleList, when set, meets the rules of [OverstayRuleListType]
//     (section 2.73). The Field of its error starts with "overstayRuleList.".
func NewAbsolutePriceScheduleType(
	fields AbsolutePriceScheduleTypeFields,
) (AbsolutePriceScheduleType, error) {
	absolutePriceSchedule := AbsolutePriceScheduleType{
		timeAnchor:      fields.TimeAnchor,
		priceScheduleID: fields.PriceScheduleID,
		priceScheduleDescription: copyPointer(
			fields.PriceScheduleDescription,
		),
		currency:        fields.Currency,
		language:        fields.Language,
		priceAlgorithm:  fields.PriceAlgorithm,
		priceRuleStacks: cloneList(fields.PriceRuleStacks),
		taxRules:        cloneList(fields.TaxRules),
		additionalSelectedServices: cloneList(
			fields.AdditionalSelectedServices,
		),
		overstayRuleList: copyPointer(fields.OverstayRuleList),
		minimumCost:      copyPointer(fields.MinimumCost),
		maximumCost:      copyPointer(fields.MaximumCost),
		customData:       copyPointer(fields.CustomData),
	}

	err := absolutePriceSchedule.validate()
	if err != nil {
		return AbsolutePriceScheduleType{}, err
	}

	return absolutePriceSchedule, nil
}

// TimeAnchor returns timeAnchor (section 2.1).
func (a AbsolutePriceScheduleType) TimeAnchor() DateTime {
	return a.timeAnchor
}

// PriceScheduleID returns priceScheduleID (section 2.1).
func (a AbsolutePriceScheduleType) PriceScheduleID() Integer {
	return a.priceScheduleID
}

// PriceScheduleDescription returns a copy of priceScheduleDescription (section
// 2.1), or nil if the field is absent.
func (a AbsolutePriceScheduleType) PriceScheduleDescription() *String160 {
	return copyPointer(a.priceScheduleDescription)
}

// Currency returns currency (section 2.1).
func (a AbsolutePriceScheduleType) Currency() String3 {
	return a.currency
}

// Language returns language (section 2.1).
func (a AbsolutePriceScheduleType) Language() String8 {
	return a.language
}

// PriceAlgorithm returns priceAlgorithm (section 2.1).
func (a AbsolutePriceScheduleType) PriceAlgorithm() String2000 {
	return a.priceAlgorithm
}

// PriceRuleStacks returns a copy of priceRuleStacks (section 2.1). A change to
// the returned slice does not change the [AbsolutePriceScheduleType].
func (a AbsolutePriceScheduleType) PriceRuleStacks() []PriceRuleStackType {
	return slices.Clone(a.priceRuleStacks)
}

// TaxRules returns a copy of taxRules (section 2.1), or nil if the field is
// absent. A change to the returned slice does not change the
// [AbsolutePriceScheduleType].
func (a AbsolutePriceScheduleType) TaxRules() []TaxRuleType {
	return slices.Clone(a.taxRules)
}

// AdditionalSelectedServices returns a copy of additionalSelectedServices
// (section 2.1), or nil if the field is absent. A change to the returned slice
// does not change the [AbsolutePriceScheduleType].
func (a AbsolutePriceScheduleType) AdditionalSelectedServices() []AdditionalSelectedServicesType {
	return slices.Clone(a.additionalSelectedServices)
}

// OverstayRuleList returns a copy of overstayRuleList (section 2.1), or nil if
// the field is absent.
func (a AbsolutePriceScheduleType) OverstayRuleList() *OverstayRuleListType {
	return copyPointer(a.overstayRuleList)
}

// MinimumCost returns a copy of minimumCost (section 2.1), or nil if the field
// is absent.
func (a AbsolutePriceScheduleType) MinimumCost() *RationalNumberType {
	return copyPointer(a.minimumCost)
}

// MaximumCost returns a copy of maximumCost (section 2.1), or nil if the field
// is absent.
func (a AbsolutePriceScheduleType) MaximumCost() *RationalNumberType {
	return copyPointer(a.maximumCost)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (a AbsolutePriceScheduleType) CustomData() *CustomDataType {
	return copyPointer(a.customData)
}

// String returns a text form of the [AbsolutePriceScheduleType] for debugging.
// It lists each field that is set, in spec order, under its spec field name,
// and a list only by its length. For example:
//
//	AbsolutePriceScheduleType{timeAnchor: 2026-01-02T03:04:05Z,
//		priceScheduleID: 1, currency: EUR, language: en,
//		priceAlgorithm: urn:example:price-algorithm,
//		priceRuleStacks: [2 items], taxRules: [1 item]}
//
// The format may change between releases; do not parse it.
func (a AbsolutePriceScheduleType) String() string {
	text := newClassText("AbsolutePriceScheduleType")
	text.add("timeAnchor", a.timeAnchor.String())
	text.add("priceScheduleID", a.priceScheduleID.String())
	addOptional(text, "priceScheduleDescription", a.priceScheduleDescription)
	text.add("currency", a.currency.String())
	text.add("language", a.language.String())
	text.add("priceAlgorithm", a.priceAlgorithm.String())
	text.list(priceRuleStacksField, len(a.priceRuleStacks))
	text.list(taxRulesField, len(a.taxRules))
	text.list(
		additionalSelectedServicesField, len(a.additionalSelectedServices),
	)
	addOptional(text, "overstayRuleList", a.overstayRuleList)
	addOptional(text, "minimumCost", a.minimumCost)
	addOptional(text, "maximumCost", a.maximumCost)
	addOptional(text, "customData", a.customData)

	return text.String()
}

// validate reports whether the [AbsolutePriceScheduleType] meets the rules of
// section 2.1 and of the sections of its fields. It returns nil for every
// value from [NewAbsolutePriceScheduleType]. validate never panics.
func (a AbsolutePriceScheduleType) validate() error {
	return errors.Join(
		integerRange(
			"priceScheduleID",
			nonNegativeType,
			nonNegativeRule,
			absolutePriceScheduleSection,
			&a.priceScheduleID,
			minNonNegative,
			math.MaxInt32,
		),
		a.checkPriceRuleStacksCount(),
		classItems(priceRuleStacksField, a.priceRuleStacks),
		maxItems(
			taxRulesField,
			"TaxRuleType",
			taxRulesRule,
			absolutePriceScheduleSection,
			len(a.taxRules),
			taxRulesMax,
		),
		classItems(taxRulesField, a.taxRules),
		maxItems(
			additionalSelectedServicesField,
			"AdditionalSelectedServicesType",
			additionalSelectedServicesRule,
			absolutePriceScheduleSection,
			len(a.additionalSelectedServices),
			additionalSelectedServicesMax,
		),
		optionalClass("overstayRuleList", a.overstayRuleList),
	)
}

// checkPriceRuleStacksCount reports whether priceRuleStacks has 1 to 1024
// items (cardinality 1..1024).
func (a AbsolutePriceScheduleType) checkPriceRuleStacksCount() error {
	count := len(a.priceRuleStacks)
	if count == noLength {
		return emptyValue(
			priceRuleStacksField,
			"PriceRuleStackType",
			priceRuleStacksRule,
			absolutePriceScheduleSection,
		)
	}

	return maxItems(
		priceRuleStacksField,
		"PriceRuleStackType",
		priceRuleStacksRule,
		absolutePriceScheduleSection,
		count,
		priceRuleStacksMax,
	)
}
