//go:build !functional && !integration

package ocpp21types

import "testing"

// Field names that the tests below use more than twice.
const (
	genDurationName                      = "duration"
	genRenewableGenerationPercentageName = "renewableGenerationPercentage"
	genTimeAnchorName                    = "timeAnchor"
)

// testRationalNumberType returns a valid RationalNumberType with every field
// set.
func testRationalNumberType(t *testing.T) RationalNumberType {
	t.Helper()

	return NewRationalNumberType(testRationalNumberTypeFields(t))
}

// testRationalNumberTypeFields returns the fields of a valid
// RationalNumberType with every field set.
func testRationalNumberTypeFields(t *testing.T) RationalNumberTypeFields {
	t.Helper()

	return RationalNumberTypeFields{
		Exponent:   mustInteger(t, genInteger),
		Value:      mustInteger(t, genInteger),
		CustomData: nil,
	}
}

func TestNewRationalNumberType(t *testing.T) {
	t.Parallel()

	fields := testRationalNumberTypeFields(t)
	value := testRationalNumberType(t)

	if value.Exponent() != fields.Exponent ||
		value.Value() != fields.Value ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("RationalNumberType",
		fieldText("exponent", genIntegerText),
		fieldText("value", genIntegerText),
	))
}

// testPriceRuleType returns a valid PriceRuleType with every field set.
func testPriceRuleType(t *testing.T) PriceRuleType {
	t.Helper()

	return must[PriceRuleType](t)(
		NewPriceRuleType(testPriceRuleTypeFields(t)),
	)
}

// testPriceRuleTypeFields returns the fields of a valid PriceRuleType with
// every field set.
func testPriceRuleTypeFields(t *testing.T) PriceRuleTypeFields {
	t.Helper()

	parkingFeePeriodValue := mustInteger(t, genInteger)
	carbonDioxideEmissionValue := mustInteger(t, genInteger)
	renewableGenerationPercentageValue := mustInteger(t, genInteger)
	parkingFeeValue := testRationalNumberType(t)

	return PriceRuleTypeFields{
		ParkingFeePeriod:              &parkingFeePeriodValue,
		CarbonDioxideEmission:         &carbonDioxideEmissionValue,
		RenewableGenerationPercentage: &renewableGenerationPercentageValue,
		EnergyFee:                     testRationalNumberType(t),
		ParkingFee:                    &parkingFeeValue,
		PowerRangeStart:               testRationalNumberType(t),
		CustomData:                    nil,
	}
}

func TestNewPriceRuleType(t *testing.T) {
	t.Parallel()

	fields := testPriceRuleTypeFields(t)
	value := testPriceRuleType(t)

	if *value.ParkingFeePeriod() != *fields.ParkingFeePeriod ||
		*value.CarbonDioxideEmission() != *fields.CarbonDioxideEmission ||
		*value.RenewableGenerationPercentage() !=
			*fields.RenewableGenerationPercentage ||
		value.EnergyFee().String() != fields.EnergyFee.String() ||
		value.ParkingFee().String() != fields.ParkingFee.String() ||
		value.PowerRangeStart().String() != fields.PowerRangeStart.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("PriceRuleType",
		fieldText("parkingFeePeriod", genIntegerText),
		fieldText("carbonDioxideEmission", genIntegerText),
		fieldText(genRenewableGenerationPercentageName, genIntegerText),
		fieldText("energyFee", fields.EnergyFee.String()),
		fieldText("parkingFee", fields.ParkingFee.String()),
		fieldText("powerRangeStart", fields.PowerRangeStart.String()),
	))
}

func TestNewPriceRuleType_CarbonDioxideEmissionLow(t *testing.T) {
	t.Parallel()

	fields := testPriceRuleTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.CarbonDioxideEmission = &bad

	_, err := NewPriceRuleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "carbonDioxideEmission")
}

func TestNewPriceRuleType_RenewableGenerationPercentageLow(t *testing.T) {
	t.Parallel()

	fields := testPriceRuleTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.RenewableGenerationPercentage = &bad

	_, err := NewPriceRuleType(fields)
	requireFieldErrors(
		t, err, ErrInvalidValue, genRenewableGenerationPercentageName,
	)
}

func TestNewPriceRuleType_RenewableGenerationPercentageHigh(t *testing.T) {
	t.Parallel()

	fields := testPriceRuleTypeFields(t)
	bad := mustInteger(t, overPercent)
	fields.RenewableGenerationPercentage = &bad

	_, err := NewPriceRuleType(fields)
	requireFieldErrors(
		t, err, ErrInvalidValue, genRenewableGenerationPercentageName,
	)
}

// testPriceRuleStackType returns a valid PriceRuleStackType with every field
// set.
func testPriceRuleStackType(t *testing.T) PriceRuleStackType {
	t.Helper()

	return must[PriceRuleStackType](t)(
		NewPriceRuleStackType(testPriceRuleStackTypeFields(t)),
	)
}

// testPriceRuleStackTypeFields returns the fields of a valid
// PriceRuleStackType with every field set.
func testPriceRuleStackTypeFields(t *testing.T) PriceRuleStackTypeFields {
	t.Helper()

	priceRuleValue := testPriceRuleType(t)

	return PriceRuleStackTypeFields{
		Duration:   mustInteger(t, genInteger),
		PriceRule:  []PriceRuleType{priceRuleValue},
		CustomData: nil,
	}
}

func TestNewPriceRuleStackType(t *testing.T) {
	t.Parallel()

	fields := testPriceRuleStackTypeFields(t)
	value := testPriceRuleStackType(t)

	if value.Duration() != fields.Duration ||
		len(value.PriceRule()) != len(fields.PriceRule) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("PriceRuleStackType",
		fieldText(genDurationName, genIntegerText),
		fieldText("priceRule", genOneItem),
	))
}

func TestNewPriceRuleStackType_PriceRuleEmpty(t *testing.T) {
	t.Parallel()

	fields := testPriceRuleStackTypeFields(t)
	fields.PriceRule = nil

	_, err := NewPriceRuleStackType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, priceRuleField)
}

func TestNewPriceRuleStackType_PriceRuleTooMany(t *testing.T) {
	t.Parallel()

	fields := testPriceRuleStackTypeFields(t)
	fields.PriceRule = tooMany(fields.PriceRule, priceRuleMax)

	_, err := NewPriceRuleStackType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, priceRuleField)
}

// testTaxRuleType returns a valid TaxRuleType with every field set.
func testTaxRuleType(t *testing.T) TaxRuleType {
	t.Helper()

	return must[TaxRuleType](t)(
		NewTaxRuleType(testTaxRuleTypeFields(t)),
	)
}

// testTaxRuleTypeFields returns the fields of a valid TaxRuleType with every
// field set.
func testTaxRuleTypeFields(t *testing.T) TaxRuleTypeFields {
	t.Helper()

	taxRuleNameValue := must[String100](t)(NewString100(genText))
	taxIncludedInPriceValue := true

	return TaxRuleTypeFields{
		TaxRuleID:                   mustInteger(t, genInteger),
		TaxRuleName:                 &taxRuleNameValue,
		TaxIncludedInPrice:          &taxIncludedInPriceValue,
		AppliesToEnergyFee:          true,
		AppliesToParkingFee:         true,
		AppliesToOverstayFee:        true,
		AppliesToMinimumMaximumCost: true,
		TaxRate:                     testRationalNumberType(t),
		CustomData:                  nil,
	}
}

func TestNewTaxRuleType(t *testing.T) {
	t.Parallel()

	fields := testTaxRuleTypeFields(t)
	value := testTaxRuleType(t)

	for _, differs := range []bool{
		value.TaxRuleID() != fields.TaxRuleID,
		*value.TaxRuleName() != *fields.TaxRuleName,
		*value.TaxIncludedInPrice() != *fields.TaxIncludedInPrice,
		value.AppliesToEnergyFee() != fields.AppliesToEnergyFee,
		value.AppliesToParkingFee() != fields.AppliesToParkingFee,
		value.AppliesToOverstayFee() != fields.AppliesToOverstayFee,
		value.AppliesToMinimumMaximumCost() !=
			fields.AppliesToMinimumMaximumCost,
		value.TaxRate().String() != fields.TaxRate.String(),
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}

	wantString(t, value.String(), classString("TaxRuleType",
		fieldText("taxRuleID", genIntegerText),
		fieldText("taxRuleName", genText),
		fieldText("taxIncludedInPrice", genBoolText),
		fieldText("appliesToEnergyFee", genBoolText),
		fieldText("appliesToParkingFee", genBoolText),
		fieldText("appliesToOverstayFee", genBoolText),
		fieldText("appliesToMinimumMaximumCost", genBoolText),
		fieldText("taxRate", fields.TaxRate.String()),
	))
}

func TestNewTaxRuleType_TaxRuleIDLow(t *testing.T) {
	t.Parallel()

	fields := testTaxRuleTypeFields(t)
	fields.TaxRuleID = mustInteger(t, testNegative)

	_, err := NewTaxRuleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "taxRuleID")
}

// testOverstayRuleType returns a valid OverstayRuleType with every field set.
func testOverstayRuleType(t *testing.T) OverstayRuleType {
	t.Helper()

	return NewOverstayRuleType(testOverstayRuleTypeFields(t))
}

// testOverstayRuleTypeFields returns the fields of a valid OverstayRuleType
// with every field set.
func testOverstayRuleTypeFields(t *testing.T) OverstayRuleTypeFields {
	t.Helper()

	overstayRuleDescriptionValue := must[String32](t)(NewString32(genText))

	return OverstayRuleTypeFields{
		OverstayRuleDescription: &overstayRuleDescriptionValue,
		StartTime:               mustInteger(t, genInteger),
		OverstayFeePeriod:       mustInteger(t, genInteger),
		OverstayFee:             testRationalNumberType(t),
		CustomData:              nil,
	}
}

func TestNewOverstayRuleType(t *testing.T) {
	t.Parallel()

	fields := testOverstayRuleTypeFields(t)
	value := testOverstayRuleType(t)

	if *value.OverstayRuleDescription() != *fields.OverstayRuleDescription ||
		value.StartTime() != fields.StartTime ||
		value.OverstayFeePeriod() != fields.OverstayFeePeriod ||
		value.OverstayFee().String() != fields.OverstayFee.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("OverstayRuleType",
		fieldText("overstayRuleDescription", genText),
		fieldText("startTime", genIntegerText),
		fieldText("overstayFeePeriod", genIntegerText),
		fieldText("overstayFee", fields.OverstayFee.String()),
	))
}

// testOverstayRuleListType returns a valid OverstayRuleListType with every
// field set.
func testOverstayRuleListType(t *testing.T) OverstayRuleListType {
	t.Helper()

	return must[OverstayRuleListType](t)(
		NewOverstayRuleListType(testOverstayRuleListTypeFields(t)),
	)
}

// testOverstayRuleListTypeFields returns the fields of a valid
// OverstayRuleListType with every field set.
func testOverstayRuleListTypeFields(t *testing.T) OverstayRuleListTypeFields {
	t.Helper()

	overstayTimeThresholdValue := mustInteger(t, genInteger)
	overstayPowerThresholdValue := testRationalNumberType(t)
	overstayRuleValue := testOverstayRuleType(t)

	return OverstayRuleListTypeFields{
		OverstayTimeThreshold:  &overstayTimeThresholdValue,
		OverstayPowerThreshold: &overstayPowerThresholdValue,
		OverstayRule:           []OverstayRuleType{overstayRuleValue},
		CustomData:             nil,
	}
}

func TestNewOverstayRuleListType(t *testing.T) {
	t.Parallel()

	fields := testOverstayRuleListTypeFields(t)
	value := testOverstayRuleListType(t)

	if *value.OverstayTimeThreshold() != *fields.OverstayTimeThreshold ||
		value.OverstayPowerThreshold().String() !=
			fields.OverstayPowerThreshold.String() ||
		len(value.OverstayRule()) != len(fields.OverstayRule) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("OverstayRuleListType",
		fieldText("overstayTimeThreshold", genIntegerText),
		fieldText("overstayPowerThreshold",
			fields.OverstayPowerThreshold.String(),
		),
		fieldText("overstayRule", genOneItem),
	))
}

func TestNewOverstayRuleListType_OverstayRuleEmpty(t *testing.T) {
	t.Parallel()

	fields := testOverstayRuleListTypeFields(t)
	fields.OverstayRule = nil

	_, err := NewOverstayRuleListType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, overstayRuleField)
}

func TestNewOverstayRuleListType_OverstayRuleTooMany(t *testing.T) {
	t.Parallel()

	fields := testOverstayRuleListTypeFields(t)
	fields.OverstayRule = tooMany(fields.OverstayRule, overstayRuleMax)

	_, err := NewOverstayRuleListType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, overstayRuleField)
}

// testAdditionalSelectedServicesType returns a valid
// AdditionalSelectedServicesType with every field set.
func testAdditionalSelectedServicesType(
	t *testing.T,
) AdditionalSelectedServicesType {
	t.Helper()

	return NewAdditionalSelectedServicesType(
		testAdditionalSelectedServicesTypeFields(t),
	)
}

// testAdditionalSelectedServicesTypeFields returns the fields of a valid
// AdditionalSelectedServicesType with every field set.
func testAdditionalSelectedServicesTypeFields(
	t *testing.T,
) AdditionalSelectedServicesTypeFields {
	t.Helper()

	return AdditionalSelectedServicesTypeFields{
		ServiceName: must[String80](t)(NewString80(genText)),
		ServiceFee:  testRationalNumberType(t),
		CustomData:  nil,
	}
}

func TestNewAdditionalSelectedServicesType(t *testing.T) {
	t.Parallel()

	fields := testAdditionalSelectedServicesTypeFields(t)
	value := testAdditionalSelectedServicesType(t)

	if value.ServiceName() != fields.ServiceName ||
		value.ServiceFee().String() != fields.ServiceFee.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("AdditionalSelectedServicesType",
		fieldText("serviceName", genText),
		fieldText("serviceFee", fields.ServiceFee.String()),
	))
}

// testAbsolutePriceScheduleType returns a valid AbsolutePriceScheduleType with
// every field set.
func testAbsolutePriceScheduleType(t *testing.T) AbsolutePriceScheduleType {
	t.Helper()

	return must[AbsolutePriceScheduleType](t)(
		NewAbsolutePriceScheduleType(testAbsolutePriceScheduleTypeFields(t)),
	)
}

// testAbsolutePriceScheduleTypeFields returns the fields of a valid
// AbsolutePriceScheduleType with every field set.
func testAbsolutePriceScheduleTypeFields(
	t *testing.T,
) AbsolutePriceScheduleTypeFields {
	t.Helper()

	priceScheduleDescriptionValue := must[String160](t)(NewString160(genText))
	priceRuleStacksValue := testPriceRuleStackType(t)
	taxRulesValue := testTaxRuleType(t)
	additionalSelectedServicesValue := testAdditionalSelectedServicesType(t)
	overstayRuleListValue := testOverstayRuleListType(t)
	minimumCostValue := testRationalNumberType(t)
	maximumCostValue := testRationalNumberType(t)

	return AbsolutePriceScheduleTypeFields{
		TimeAnchor:               genTime(t),
		PriceScheduleID:          mustInteger(t, genInteger),
		PriceScheduleDescription: &priceScheduleDescriptionValue,
		Currency:                 must[String3](t)(NewString3(genText)),
		Language:                 must[String8](t)(NewString8(genText)),
		PriceAlgorithm:           must[String2000](t)(NewString2000(genText)),
		PriceRuleStacks:          []PriceRuleStackType{priceRuleStacksValue},
		TaxRules:                 []TaxRuleType{taxRulesValue},
		AdditionalSelectedServices: []AdditionalSelectedServicesType{
			additionalSelectedServicesValue,
		},
		OverstayRuleList: &overstayRuleListValue,
		MinimumCost:      &minimumCostValue,
		MaximumCost:      &maximumCostValue,
		CustomData:       nil,
	}
}

func TestNewAbsolutePriceScheduleType(t *testing.T) {
	t.Parallel()

	fields := testAbsolutePriceScheduleTypeFields(t)
	value := testAbsolutePriceScheduleType(t)

	for _, differs := range []bool{
		value.TimeAnchor() != fields.TimeAnchor,
		value.PriceScheduleID() != fields.PriceScheduleID,
		*value.PriceScheduleDescription() != *fields.PriceScheduleDescription,
		value.Currency() != fields.Currency,
		value.Language() != fields.Language,
		value.PriceAlgorithm() != fields.PriceAlgorithm,
		len(value.PriceRuleStacks()) != len(fields.PriceRuleStacks),
		len(value.TaxRules()) != len(fields.TaxRules),
		len(value.AdditionalSelectedServices()) !=
			len(fields.AdditionalSelectedServices),
		value.OverstayRuleList().String() != fields.OverstayRuleList.String(),
		value.MinimumCost().String() != fields.MinimumCost.String(),
		value.MaximumCost().String() != fields.MaximumCost.String(),
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}

	wantString(t, value.String(), classString("AbsolutePriceScheduleType",
		fieldText(genTimeAnchorName, genDateTime),
		fieldText("priceScheduleID", genIntegerText),
		fieldText("priceScheduleDescription", genText),
		fieldText("currency", genText),
		fieldText("language", genText),
		fieldText("priceAlgorithm", genText),
		fieldText("priceRuleStacks", genOneItem),
		fieldText("taxRules", genOneItem),
		fieldText("additionalSelectedServices", genOneItem),
		fieldText("overstayRuleList", fields.OverstayRuleList.String()),
		fieldText("minimumCost", fields.MinimumCost.String()),
		fieldText("maximumCost", fields.MaximumCost.String()),
	))
}

func TestNewAbsolutePriceScheduleType_PriceScheduleIDLow(t *testing.T) {
	t.Parallel()

	fields := testAbsolutePriceScheduleTypeFields(t)
	fields.PriceScheduleID = mustInteger(t, testNegative)

	_, err := NewAbsolutePriceScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "priceScheduleID")
}

func TestNewAbsolutePriceScheduleType_PriceRuleStacksEmpty(t *testing.T) {
	t.Parallel()

	fields := testAbsolutePriceScheduleTypeFields(t)
	fields.PriceRuleStacks = nil

	_, err := NewAbsolutePriceScheduleType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, priceRuleStacksField)
}

func TestNewAbsolutePriceScheduleType_PriceRuleStacksTooMany(t *testing.T) {
	t.Parallel()

	fields := testAbsolutePriceScheduleTypeFields(t)
	fields.PriceRuleStacks = tooMany(fields.PriceRuleStacks, priceRuleStacksMax)

	_, err := NewAbsolutePriceScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, priceRuleStacksField)
}

func TestNewAbsolutePriceScheduleType_PriceRuleStacksItem(t *testing.T) {
	t.Parallel()

	fields := testAbsolutePriceScheduleTypeFields(t)
	fields.PriceRuleStacks = append(
		fields.PriceRuleStacks, PriceRuleStackType{},
	)

	_, err := NewAbsolutePriceScheduleType(fields)
	requireFieldPrefix(t, err, "priceRuleStacks[1].")
}

func TestNewAbsolutePriceScheduleType_TaxRulesTooMany(t *testing.T) {
	t.Parallel()

	fields := testAbsolutePriceScheduleTypeFields(t)
	fields.TaxRules = tooMany(fields.TaxRules, taxRulesMax)

	_, err := NewAbsolutePriceScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, taxRulesField)
}

func TestNewAbsolutePriceScheduleType_AdditionalSelectedServicesTooMany(
	t *testing.T,
) {
	t.Parallel()

	fields := testAbsolutePriceScheduleTypeFields(t)
	fields.AdditionalSelectedServices = tooMany(
		fields.AdditionalSelectedServices, additionalSelectedServicesMax,
	)

	_, err := NewAbsolutePriceScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, additionalSelectedServicesField)
}

func TestNewAbsolutePriceScheduleType_OverstayRuleListInvalid(t *testing.T) {
	t.Parallel()

	fields := testAbsolutePriceScheduleTypeFields(t)
	fields.OverstayRuleList = &OverstayRuleListType{}

	_, err := NewAbsolutePriceScheduleType(fields)
	requireFieldPrefix(t, err, "overstayRuleList.")
}

// testPriceLevelScheduleEntryType returns a valid PriceLevelScheduleEntryType
// with every field set.
func testPriceLevelScheduleEntryType(t *testing.T) PriceLevelScheduleEntryType {
	t.Helper()

	return must[PriceLevelScheduleEntryType](t)(
		NewPriceLevelScheduleEntryType(
			testPriceLevelScheduleEntryTypeFields(t),
		),
	)
}

// testPriceLevelScheduleEntryTypeFields returns the fields of a valid
// PriceLevelScheduleEntryType with every field set.
func testPriceLevelScheduleEntryTypeFields(
	t *testing.T,
) PriceLevelScheduleEntryTypeFields {
	t.Helper()

	return PriceLevelScheduleEntryTypeFields{
		Duration:   mustInteger(t, genInteger),
		PriceLevel: mustInteger(t, genInteger),
		CustomData: nil,
	}
}

func TestNewPriceLevelScheduleEntryType(t *testing.T) {
	t.Parallel()

	fields := testPriceLevelScheduleEntryTypeFields(t)
	value := testPriceLevelScheduleEntryType(t)

	if value.Duration() != fields.Duration ||
		value.PriceLevel() != fields.PriceLevel ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("PriceLevelScheduleEntryType",
		fieldText(genDurationName, genIntegerText),
		fieldText("priceLevel", genIntegerText),
	))
}

func TestNewPriceLevelScheduleEntryType_PriceLevelLow(t *testing.T) {
	t.Parallel()

	fields := testPriceLevelScheduleEntryTypeFields(t)
	fields.PriceLevel = mustInteger(t, testNegative)

	_, err := NewPriceLevelScheduleEntryType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "priceLevel")
}

// testPriceLevelScheduleType returns a valid PriceLevelScheduleType with every
// field set.
func testPriceLevelScheduleType(t *testing.T) PriceLevelScheduleType {
	t.Helper()

	return must[PriceLevelScheduleType](t)(
		NewPriceLevelScheduleType(testPriceLevelScheduleTypeFields(t)),
	)
}

// testPriceLevelScheduleTypeFields returns the fields of a valid
// PriceLevelScheduleType with every field set.
func testPriceLevelScheduleTypeFields(
	t *testing.T,
) PriceLevelScheduleTypeFields {
	t.Helper()

	priceScheduleDescriptionValue := must[String32](t)(NewString32(genText))
	priceLevelScheduleEntriesValue := testPriceLevelScheduleEntryType(t)

	return PriceLevelScheduleTypeFields{
		TimeAnchor:               genTime(t),
		PriceScheduleId:          mustInteger(t, genInteger),
		PriceScheduleDescription: &priceScheduleDescriptionValue,
		NumberOfPriceLevels:      mustInteger(t, genInteger),
		PriceLevelScheduleEntries: []PriceLevelScheduleEntryType{
			priceLevelScheduleEntriesValue,
		},
		CustomData: nil,
	}
}

func TestNewPriceLevelScheduleType(t *testing.T) {
	t.Parallel()

	fields := testPriceLevelScheduleTypeFields(t)
	value := testPriceLevelScheduleType(t)

	if value.TimeAnchor() != fields.TimeAnchor ||
		value.PriceScheduleId() != fields.PriceScheduleId ||
		*value.PriceScheduleDescription() != *fields.PriceScheduleDescription ||
		value.NumberOfPriceLevels() != fields.NumberOfPriceLevels ||
		len(value.PriceLevelScheduleEntries()) !=
			len(fields.PriceLevelScheduleEntries) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("PriceLevelScheduleType",
		fieldText(genTimeAnchorName, genDateTime),
		fieldText("priceScheduleId", genIntegerText),
		fieldText("priceScheduleDescription", genText),
		fieldText("numberOfPriceLevels", genIntegerText),
		fieldText("priceLevelScheduleEntries", genOneItem),
	))
}

func TestNewPriceLevelScheduleType_PriceScheduleIdLow(t *testing.T) {
	t.Parallel()

	fields := testPriceLevelScheduleTypeFields(t)
	fields.PriceScheduleId = mustInteger(t, testNegative)

	_, err := NewPriceLevelScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "priceScheduleId")
}

func TestNewPriceLevelScheduleType_NumberOfPriceLevelsLow(t *testing.T) {
	t.Parallel()

	fields := testPriceLevelScheduleTypeFields(t)
	fields.NumberOfPriceLevels = mustInteger(t, testNegative)

	_, err := NewPriceLevelScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "numberOfPriceLevels")
}

func TestNewPriceLevelScheduleType_PriceLevelScheduleEntriesEmpty(
	t *testing.T,
) {
	t.Parallel()

	fields := testPriceLevelScheduleTypeFields(t)
	fields.PriceLevelScheduleEntries = nil

	_, err := NewPriceLevelScheduleType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, priceLevelScheduleEntriesField)
}

func TestNewPriceLevelScheduleType_PriceLevelScheduleEntriesTooMany(
	t *testing.T,
) {
	t.Parallel()

	fields := testPriceLevelScheduleTypeFields(t)
	fields.PriceLevelScheduleEntries = tooMany(
		fields.PriceLevelScheduleEntries, priceLevelScheduleEntriesMax,
	)

	_, err := NewPriceLevelScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, priceLevelScheduleEntriesField)
}

// testEVPriceRuleType returns a valid EVPriceRuleType with every field set.
func testEVPriceRuleType(t *testing.T) EVPriceRuleType {
	t.Helper()

	return NewEVPriceRuleType(testEVPriceRuleTypeFields(t))
}

// testEVPriceRuleTypeFields returns the fields of a valid EVPriceRuleType with
// every field set.
func testEVPriceRuleTypeFields(t *testing.T) EVPriceRuleTypeFields {
	t.Helper()

	return EVPriceRuleTypeFields{
		EnergyFee:       genDec(t),
		PowerRangeStart: genDec(t),
		CustomData:      nil,
	}
}

func TestNewEVPriceRuleType(t *testing.T) {
	t.Parallel()

	fields := testEVPriceRuleTypeFields(t)
	value := testEVPriceRuleType(t)

	if value.EnergyFee() != fields.EnergyFee ||
		value.PowerRangeStart() != fields.PowerRangeStart ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("EVPriceRuleType",
		fieldText("energyFee", genDecimal),
		fieldText("powerRangeStart", genDecimal),
	))
}

// testEVAbsolutePriceScheduleEntryType returns a valid
// EVAbsolutePriceScheduleEntryType with every field set.
func testEVAbsolutePriceScheduleEntryType(
	t *testing.T,
) EVAbsolutePriceScheduleEntryType {
	t.Helper()

	return must[EVAbsolutePriceScheduleEntryType](t)(
		NewEVAbsolutePriceScheduleEntryType(
			testEVAbsolutePriceScheduleEntryTypeFields(t),
		),
	)
}

// testEVAbsolutePriceScheduleEntryTypeFields returns the fields of a valid
// EVAbsolutePriceScheduleEntryType with every field set.
func testEVAbsolutePriceScheduleEntryTypeFields(
	t *testing.T,
) EVAbsolutePriceScheduleEntryTypeFields {
	t.Helper()

	evPriceRuleValue := testEVPriceRuleType(t)

	return EVAbsolutePriceScheduleEntryTypeFields{
		Duration:    mustInteger(t, genInteger),
		EvPriceRule: []EVPriceRuleType{evPriceRuleValue},
		CustomData:  nil,
	}
}

func TestNewEVAbsolutePriceScheduleEntryType(t *testing.T) {
	t.Parallel()

	fields := testEVAbsolutePriceScheduleEntryTypeFields(t)
	value := testEVAbsolutePriceScheduleEntryType(t)

	if value.Duration() != fields.Duration ||
		len(value.EvPriceRule()) != len(fields.EvPriceRule) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString(
		"EVAbsolutePriceScheduleEntryType",
		fieldText(genDurationName, genIntegerText),
		fieldText("evPriceRule", genOneItem),
	))
}

func TestNewEVAbsolutePriceScheduleEntryType_EvPriceRuleEmpty(t *testing.T) {
	t.Parallel()

	fields := testEVAbsolutePriceScheduleEntryTypeFields(t)
	fields.EvPriceRule = nil

	_, err := NewEVAbsolutePriceScheduleEntryType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, evPriceRuleField)
}

func TestNewEVAbsolutePriceScheduleEntryType_EvPriceRuleTooMany(t *testing.T) {
	t.Parallel()

	fields := testEVAbsolutePriceScheduleEntryTypeFields(t)
	fields.EvPriceRule = tooMany(fields.EvPriceRule, evPriceRuleMax)

	_, err := NewEVAbsolutePriceScheduleEntryType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, evPriceRuleField)
}

// testEVAbsolutePriceScheduleType returns a valid EVAbsolutePriceScheduleType
// with every field set.
func testEVAbsolutePriceScheduleType(t *testing.T) EVAbsolutePriceScheduleType {
	t.Helper()

	return must[EVAbsolutePriceScheduleType](t)(
		NewEVAbsolutePriceScheduleType(
			testEVAbsolutePriceScheduleTypeFields(t),
		),
	)
}

// testEVAbsolutePriceScheduleTypeFields returns the fields of a valid
// EVAbsolutePriceScheduleType with every field set.
func testEVAbsolutePriceScheduleTypeFields(
	t *testing.T,
) EVAbsolutePriceScheduleTypeFields {
	t.Helper()

	evAbsolutePriceScheduleEntriesValue := testEVAbsolutePriceScheduleEntryType(
		t,
	)

	return EVAbsolutePriceScheduleTypeFields{
		TimeAnchor:     genTime(t),
		Currency:       must[String3](t)(NewString3(genText)),
		PriceAlgorithm: must[String2000](t)(NewString2000(genText)),
		EvAbsolutePriceScheduleEntries: []EVAbsolutePriceScheduleEntryType{
			evAbsolutePriceScheduleEntriesValue,
		},
		CustomData: nil,
	}
}

func TestNewEVAbsolutePriceScheduleType(t *testing.T) {
	t.Parallel()

	fields := testEVAbsolutePriceScheduleTypeFields(t)
	value := testEVAbsolutePriceScheduleType(t)

	if value.TimeAnchor() != fields.TimeAnchor ||
		value.Currency() != fields.Currency ||
		value.PriceAlgorithm() != fields.PriceAlgorithm ||
		len(value.EvAbsolutePriceScheduleEntries()) !=
			len(fields.EvAbsolutePriceScheduleEntries) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("EVAbsolutePriceScheduleType",
		fieldText(genTimeAnchorName, genDateTime),
		fieldText("currency", genText),
		fieldText("priceAlgorithm", genText),
		fieldText("evAbsolutePriceScheduleEntries", genOneItem),
	))
}

func TestNewEVAbsolutePriceScheduleType_EvAbsolutePriceScheduleEntriesEmpty(
	t *testing.T,
) {
	t.Parallel()

	fields := testEVAbsolutePriceScheduleTypeFields(t)
	fields.EvAbsolutePriceScheduleEntries = nil

	_, err := NewEVAbsolutePriceScheduleType(fields)
	requireFieldErrors(
		t, err, ErrEmptyValue, evAbsolutePriceScheduleEntriesField,
	)
}

func TestNewEVAbsolutePriceScheduleType_EvAbsolutePriceScheduleEntriesTooMany(
	t *testing.T,
) {
	t.Parallel()

	fields := testEVAbsolutePriceScheduleTypeFields(t)
	fields.EvAbsolutePriceScheduleEntries = tooMany(
		fields.EvAbsolutePriceScheduleEntries,
		evAbsolutePriceScheduleEntriesMax,
	)

	_, err := NewEVAbsolutePriceScheduleType(fields)
	requireFieldErrors(
		t, err, ErrInvalidValue, evAbsolutePriceScheduleEntriesField,
	)
}

func TestNewEVAbsolutePriceScheduleType_EvAbsolutePriceScheduleEntriesItem(
	t *testing.T,
) {
	t.Parallel()

	fields := testEVAbsolutePriceScheduleTypeFields(t)
	fields.EvAbsolutePriceScheduleEntries = append(
		fields.EvAbsolutePriceScheduleEntries,
		EVAbsolutePriceScheduleEntryType{},
	)

	_, err := NewEVAbsolutePriceScheduleType(fields)
	requireFieldPrefix(t, err, "evAbsolutePriceScheduleEntries[1].")
}

// testEVPowerScheduleEntryType returns a valid EVPowerScheduleEntryType with
// every field set.
func testEVPowerScheduleEntryType(t *testing.T) EVPowerScheduleEntryType {
	t.Helper()

	return NewEVPowerScheduleEntryType(testEVPowerScheduleEntryTypeFields(t))
}

// testEVPowerScheduleEntryTypeFields returns the fields of a valid
// EVPowerScheduleEntryType with every field set.
func testEVPowerScheduleEntryTypeFields(
	t *testing.T,
) EVPowerScheduleEntryTypeFields {
	t.Helper()

	return EVPowerScheduleEntryTypeFields{
		Duration:   mustInteger(t, genInteger),
		Power:      genDec(t),
		CustomData: nil,
	}
}

func TestNewEVPowerScheduleEntryType(t *testing.T) {
	t.Parallel()

	fields := testEVPowerScheduleEntryTypeFields(t)
	value := testEVPowerScheduleEntryType(t)

	if value.Duration() != fields.Duration ||
		value.Power() != fields.Power ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("EVPowerScheduleEntryType",
		fieldText(genDurationName, genIntegerText),
		fieldText("power", genDecimal),
	))
}

// testEVPowerScheduleType returns a valid EVPowerScheduleType with every field
// set.
func testEVPowerScheduleType(t *testing.T) EVPowerScheduleType {
	t.Helper()

	return must[EVPowerScheduleType](t)(
		NewEVPowerScheduleType(testEVPowerScheduleTypeFields(t)),
	)
}

// testEVPowerScheduleTypeFields returns the fields of a valid
// EVPowerScheduleType with every field set.
func testEVPowerScheduleTypeFields(t *testing.T) EVPowerScheduleTypeFields {
	t.Helper()

	evPowerScheduleEntriesValue := testEVPowerScheduleEntryType(t)

	return EVPowerScheduleTypeFields{
		TimeAnchor: genTime(t),
		EvPowerScheduleEntries: []EVPowerScheduleEntryType{
			evPowerScheduleEntriesValue,
		},
		CustomData: nil,
	}
}

func TestNewEVPowerScheduleType(t *testing.T) {
	t.Parallel()

	fields := testEVPowerScheduleTypeFields(t)
	value := testEVPowerScheduleType(t)

	if value.TimeAnchor() != fields.TimeAnchor ||
		len(value.EvPowerScheduleEntries()) !=
			len(fields.EvPowerScheduleEntries) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("EVPowerScheduleType",
		fieldText(genTimeAnchorName, genDateTime),
		fieldText("evPowerScheduleEntries", genOneItem),
	))
}

func TestNewEVPowerScheduleType_EvPowerScheduleEntriesEmpty(t *testing.T) {
	t.Parallel()

	fields := testEVPowerScheduleTypeFields(t)
	fields.EvPowerScheduleEntries = nil

	_, err := NewEVPowerScheduleType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, evPowerScheduleEntriesField)
}

func TestNewEVPowerScheduleType_EvPowerScheduleEntriesTooMany(t *testing.T) {
	t.Parallel()

	fields := testEVPowerScheduleTypeFields(t)
	fields.EvPowerScheduleEntries = tooMany(
		fields.EvPowerScheduleEntries, evPowerScheduleEntriesMax,
	)

	_, err := NewEVPowerScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, evPowerScheduleEntriesField)
}

// testEVEnergyOfferType returns a valid EVEnergyOfferType with every field
// set.
func testEVEnergyOfferType(t *testing.T) EVEnergyOfferType {
	t.Helper()

	return must[EVEnergyOfferType](t)(
		NewEVEnergyOfferType(testEVEnergyOfferTypeFields(t)),
	)
}

// testEVEnergyOfferTypeFields returns the fields of a valid EVEnergyOfferType
// with every field set.
func testEVEnergyOfferTypeFields(t *testing.T) EVEnergyOfferTypeFields {
	t.Helper()

	evAbsolutePriceScheduleValue := testEVAbsolutePriceScheduleType(t)

	return EVEnergyOfferTypeFields{
		EvPowerSchedule:         testEVPowerScheduleType(t),
		EvAbsolutePriceSchedule: &evAbsolutePriceScheduleValue,
		CustomData:              nil,
	}
}

func TestNewEVEnergyOfferType(t *testing.T) {
	t.Parallel()

	fields := testEVEnergyOfferTypeFields(t)
	value := testEVEnergyOfferType(t)

	if value.EvPowerSchedule().String() != fields.EvPowerSchedule.String() ||
		value.EvAbsolutePriceSchedule().String() !=
			fields.EvAbsolutePriceSchedule.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("EVEnergyOfferType",
		fieldText("evPowerSchedule", fields.EvPowerSchedule.String()),
		fieldText("evAbsolutePriceSchedule",
			fields.EvAbsolutePriceSchedule.String(),
		),
	))
}

func TestNewEVEnergyOfferType_EvPowerScheduleInvalid(t *testing.T) {
	t.Parallel()

	fields := testEVEnergyOfferTypeFields(t)
	fields.EvPowerSchedule = EVPowerScheduleType{}

	_, err := NewEVEnergyOfferType(fields)
	requireFieldPrefix(t, err, "evPowerSchedule.")
}

func TestNewEVEnergyOfferType_EvAbsolutePriceScheduleInvalid(t *testing.T) {
	t.Parallel()

	fields := testEVEnergyOfferTypeFields(t)
	fields.EvAbsolutePriceSchedule = &EVAbsolutePriceScheduleType{}

	_, err := NewEVEnergyOfferType(fields)
	requireFieldPrefix(t, err, "evAbsolutePriceSchedule.")
}
