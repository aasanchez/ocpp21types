//go:build !functional && !integration

package ocpp21types

import "testing"

// Field names and values that the tests below use.
const (
	genChargingTimeName    = "chargingTime"
	genConditionsName      = "conditions"
	genEnergyName          = "energy"
	genEvseKindName        = "evseKind"
	genIdleTimeName        = "idleTime"
	genPricesName          = "prices"
	genReservationTimeName = "reservationTime"
	genStatusName          = "status"
	genTariffIdName        = "tariffId"
	genTariffKindName      = "tariffKind"
	genTaxRatesName        = "taxRates"
	genTypeName            = "type"
	genTypeOfCostName      = "typeOfCost"
)

// testTaxRateType returns a valid TaxRateType with every field set.
func testTaxRateType(t *testing.T) TaxRateType {
	t.Helper()

	return must[TaxRateType](t)(
		NewTaxRateType(testTaxRateTypeFields(t)),
	)
}

// testTaxRateTypeFields returns the fields of a valid TaxRateType with every
// field set.
func testTaxRateTypeFields(t *testing.T) TaxRateTypeFields {
	t.Helper()

	return TaxRateTypeFields{
		Type:       must[String20](t)(NewString20(genText)),
		Tax:        genDec(t),
		Stack:      new(mustInteger(t, genInteger)),
		CustomData: nil,
	}
}

func TestNewTaxRateType(t *testing.T) {
	t.Parallel()

	fields := testTaxRateTypeFields(t)
	value := testTaxRateType(t)

	if value.Type() != fields.Type ||
		value.Tax() != fields.Tax ||
		*value.Stack() != *fields.Stack ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("TaxRateType",
		fieldText(genTypeName, genText),
		fieldText("tax", genDecimal),
		fieldText("stack", genIntegerText),
	))
}

func TestNewTaxRateType_StackLow(t *testing.T) {
	t.Parallel()

	fields := testTaxRateTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.Stack = &bad

	_, err := NewTaxRateType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "stack")
}

// testPriceType returns a valid PriceType with every field set.
func testPriceType(t *testing.T) PriceType {
	t.Helper()

	return must[PriceType](t)(
		NewPriceType(testPriceTypeFields(t)),
	)
}

// testPriceTypeFields returns the fields of a valid PriceType with every field
// set.
func testPriceTypeFields(t *testing.T) PriceTypeFields {
	t.Helper()

	taxRatesValue := testTaxRateType(t)

	return PriceTypeFields{
		ExclTax:    new(genDec(t)),
		InclTax:    new(genDec(t)),
		TaxRates:   []TaxRateType{taxRatesValue},
		CustomData: nil,
	}
}

func TestNewPriceType(t *testing.T) {
	t.Parallel()

	fields := testPriceTypeFields(t)
	value := testPriceType(t)

	if *value.ExclTax() != *fields.ExclTax ||
		*value.InclTax() != *fields.InclTax ||
		len(value.TaxRates()) != len(fields.TaxRates) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("PriceType",
		fieldText("exclTax", genDecimal),
		fieldText("inclTax", genDecimal),
		fieldText(genTaxRatesName, genOneItem),
	))
}

func TestNewPriceType_TaxRatesTooMany(t *testing.T) {
	t.Parallel()

	fields := testPriceTypeFields(t)
	fields.TaxRates = tooMany(fields.TaxRates, taxRatesMax)

	_, err := NewPriceType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, taxRatesField)
}

// testTariffConditionsType returns a valid TariffConditionsType with every
// field set.
func testTariffConditionsType(t *testing.T) TariffConditionsType {
	t.Helper()

	return must[TariffConditionsType](t)(
		NewTariffConditionsType(testTariffConditionsTypeFields(t)),
	)
}

// testTariffConditionsTypeFields returns the fields of a valid
// TariffConditionsType with every field set.
func testTariffConditionsTypeFields(t *testing.T) TariffConditionsTypeFields {
	t.Helper()

	dayOfWeekValue := DayOfWeekEnumTypeMonday

	return TariffConditionsTypeFields{
		StartTimeOfDay:  new(testTimeOfDay),
		EndTimeOfDay:    new(testTimeOfDay),
		DayOfWeek:       []DayOfWeekEnumType{dayOfWeekValue},
		ValidFromDate:   new(testDate),
		ValidToDate:     new(testDate),
		EvseKind:        new(EvseKindEnumTypeAC),
		MinEnergy:       new(genDec(t)),
		MaxEnergy:       new(genDec(t)),
		MinCurrent:      new(genDec(t)),
		MaxCurrent:      new(genDec(t)),
		MinPower:        new(genDec(t)),
		MaxPower:        new(genDec(t)),
		MinTime:         new(mustInteger(t, genInteger)),
		MaxTime:         new(mustInteger(t, genInteger)),
		MinChargingTime: new(mustInteger(t, genInteger)),
		MaxChargingTime: new(mustInteger(t, genInteger)),
		MinIdleTime:     new(mustInteger(t, genInteger)),
		MaxIdleTime:     new(mustInteger(t, genInteger)),
		CustomData:      nil,
	}
}

func TestNewTariffConditionsType(t *testing.T) {
	t.Parallel()

	fields := testTariffConditionsTypeFields(t)
	value := testTariffConditionsType(t)

	for _, differs := range []bool{
		*value.StartTimeOfDay() != *fields.StartTimeOfDay,
		*value.EndTimeOfDay() != *fields.EndTimeOfDay,
		len(value.DayOfWeek()) != len(fields.DayOfWeek),
		*value.ValidFromDate() != *fields.ValidFromDate,
		*value.ValidToDate() != *fields.ValidToDate,
		*value.EvseKind() != *fields.EvseKind,
		*value.MinEnergy() != *fields.MinEnergy,
		*value.MaxEnergy() != *fields.MaxEnergy,
		*value.MinCurrent() != *fields.MinCurrent,
		*value.MaxCurrent() != *fields.MaxCurrent,
		*value.MinPower() != *fields.MinPower,
		*value.MaxPower() != *fields.MaxPower,
		*value.MinTime() != *fields.MinTime,
		*value.MaxTime() != *fields.MaxTime,
		*value.MinChargingTime() != *fields.MinChargingTime,
		*value.MaxChargingTime() != *fields.MaxChargingTime,
		*value.MinIdleTime() != *fields.MinIdleTime,
		*value.MaxIdleTime() != *fields.MaxIdleTime,
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}
}

func TestNewTariffConditionsType_String(t *testing.T) {
	t.Parallel()

	value := testTariffConditionsType(t)

	wantString(t, value.String(), classString("TariffConditionsType",
		fieldText("startTimeOfDay", testTimeOfDay),
		fieldText("endTimeOfDay", testTimeOfDay),
		fieldText("dayOfWeek", genOneItem),
		fieldText("validFromDate", testDate),
		fieldText("validToDate", testDate),
		fieldText(genEvseKindName, EvseKindEnumTypeAC.String()),
		fieldText("minEnergy", genDecimal),
		fieldText("maxEnergy", genDecimal),
		fieldText("minCurrent", genDecimal),
		fieldText("maxCurrent", genDecimal),
		fieldText("minPower", genDecimal),
		fieldText("maxPower", genDecimal),
		fieldText("minTime", genIntegerText),
		fieldText("maxTime", genIntegerText),
		fieldText("minChargingTime", genIntegerText),
		fieldText("maxChargingTime", genIntegerText),
		fieldText("minIdleTime", genIntegerText),
		fieldText("maxIdleTime", genIntegerText),
	))
}

func TestNewTariffConditionsType_DayOfWeekItem(t *testing.T) {
	t.Parallel()

	fields := testTariffConditionsTypeFields(t)
	fields.DayOfWeek = append(fields.DayOfWeek, testUnknownValue)

	_, err := NewTariffConditionsType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "dayOfWeek[1]")
}

func TestNewTariffConditionsType_DayOfWeekTooMany(t *testing.T) {
	t.Parallel()

	fields := testTariffConditionsTypeFields(t)
	fields.DayOfWeek = tooMany(fields.DayOfWeek, dayOfWeekMax)

	_, err := NewTariffConditionsType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, dayOfWeekField)
}

func TestNewTariffConditionsType_EvseKindInvalid(t *testing.T) {
	t.Parallel()

	fields := testTariffConditionsTypeFields(t)
	bad := EvseKindEnumType(testUnknownValue)
	fields.EvseKind = &bad

	_, err := NewTariffConditionsType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genEvseKindName)
}

// testTariffConditionsFixedType returns a valid TariffConditionsFixedType with
// every field set.
func testTariffConditionsFixedType(t *testing.T) TariffConditionsFixedType {
	t.Helper()

	return must[TariffConditionsFixedType](t)(
		NewTariffConditionsFixedType(testTariffConditionsFixedTypeFields(t)),
	)
}

// testTariffConditionsFixedTypeFields returns the fields of a valid
// TariffConditionsFixedType with every field set.
func testTariffConditionsFixedTypeFields(
	t *testing.T,
) TariffConditionsFixedTypeFields {
	t.Helper()

	dayOfWeekValue := DayOfWeekEnumTypeMonday

	return TariffConditionsFixedTypeFields{
		StartTimeOfDay:     new(testTimeOfDay),
		EndTimeOfDay:       new(testTimeOfDay),
		DayOfWeek:          []DayOfWeekEnumType{dayOfWeekValue},
		ValidFromDate:      new(testDate),
		ValidToDate:        new(testDate),
		EvseKind:           new(EvseKindEnumTypeAC),
		PaymentBrand:       new(must[String20](t)(NewString20(genText))),
		PaymentRecognition: new(must[String20](t)(NewString20(genText))),
		CustomData:         nil,
	}
}

func TestNewTariffConditionsFixedType(t *testing.T) {
	t.Parallel()

	fields := testTariffConditionsFixedTypeFields(t)
	value := testTariffConditionsFixedType(t)

	for _, differs := range []bool{
		*value.StartTimeOfDay() != *fields.StartTimeOfDay,
		*value.EndTimeOfDay() != *fields.EndTimeOfDay,
		len(value.DayOfWeek()) != len(fields.DayOfWeek),
		*value.ValidFromDate() != *fields.ValidFromDate,
		*value.ValidToDate() != *fields.ValidToDate,
		*value.EvseKind() != *fields.EvseKind,
		*value.PaymentBrand() != *fields.PaymentBrand,
		*value.PaymentRecognition() != *fields.PaymentRecognition,
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}

	wantString(t, value.String(), classString("TariffConditionsFixedType",
		fieldText("startTimeOfDay", testTimeOfDay),
		fieldText("endTimeOfDay", testTimeOfDay),
		fieldText("dayOfWeek", genOneItem),
		fieldText("validFromDate", testDate),
		fieldText("validToDate", testDate),
		fieldText(genEvseKindName, EvseKindEnumTypeAC.String()),
		fieldText("paymentBrand", genText),
		fieldText("paymentRecognition", genText),
	))
}

func TestNewTariffConditionsFixedType_DayOfWeekItem(t *testing.T) {
	t.Parallel()

	fields := testTariffConditionsFixedTypeFields(t)
	fields.DayOfWeek = append(fields.DayOfWeek, testUnknownValue)

	_, err := NewTariffConditionsFixedType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "dayOfWeek[1]")
}

func TestNewTariffConditionsFixedType_DayOfWeekTooMany(t *testing.T) {
	t.Parallel()

	fields := testTariffConditionsFixedTypeFields(t)
	fields.DayOfWeek = tooMany(
		fields.DayOfWeek, tariffConditionsFixedDayOfWeekMax,
	)

	_, err := NewTariffConditionsFixedType(fields)
	requireFieldErrors(
		t, err, ErrInvalidValue, tariffConditionsFixedDayOfWeekField,
	)
}

func TestNewTariffConditionsFixedType_EvseKindInvalid(t *testing.T) {
	t.Parallel()

	fields := testTariffConditionsFixedTypeFields(t)
	bad := EvseKindEnumType(testUnknownValue)
	fields.EvseKind = &bad

	_, err := NewTariffConditionsFixedType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genEvseKindName)
}

// testTariffEnergyPriceType returns a valid TariffEnergyPriceType with every
// field set.
func testTariffEnergyPriceType(t *testing.T) TariffEnergyPriceType {
	t.Helper()

	return must[TariffEnergyPriceType](t)(
		NewTariffEnergyPriceType(testTariffEnergyPriceTypeFields(t)),
	)
}

// testTariffEnergyPriceTypeFields returns the fields of a valid
// TariffEnergyPriceType with every field set.
func testTariffEnergyPriceTypeFields(t *testing.T) TariffEnergyPriceTypeFields {
	t.Helper()

	return TariffEnergyPriceTypeFields{
		PriceKwh:   genDec(t),
		Conditions: new(testTariffConditionsType(t)),
		CustomData: nil,
	}
}

func TestNewTariffEnergyPriceType(t *testing.T) {
	t.Parallel()

	fields := testTariffEnergyPriceTypeFields(t)
	value := testTariffEnergyPriceType(t)

	if value.PriceKwh() != fields.PriceKwh ||
		value.Conditions().String() != fields.Conditions.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("TariffEnergyPriceType",
		fieldText("priceKwh", genDecimal),
		fieldText(genConditionsName, fields.Conditions.String()),
	))
}

// testTariffEnergyType returns a valid TariffEnergyType with every field set.
func testTariffEnergyType(t *testing.T) TariffEnergyType {
	t.Helper()

	return must[TariffEnergyType](t)(
		NewTariffEnergyType(testTariffEnergyTypeFields(t)),
	)
}

// testTariffEnergyTypeFields returns the fields of a valid TariffEnergyType
// with every field set.
func testTariffEnergyTypeFields(t *testing.T) TariffEnergyTypeFields {
	t.Helper()

	taxRatesValue := testTaxRateType(t)
	pricesValue := testTariffEnergyPriceType(t)

	return TariffEnergyTypeFields{
		TaxRates:   []TaxRateType{taxRatesValue},
		Prices:     []TariffEnergyPriceType{pricesValue},
		CustomData: nil,
	}
}

func TestNewTariffEnergyType(t *testing.T) {
	t.Parallel()

	fields := testTariffEnergyTypeFields(t)
	value := testTariffEnergyType(t)

	if len(value.TaxRates()) != len(fields.TaxRates) ||
		len(value.Prices()) != len(fields.Prices) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("TariffEnergyType",
		fieldText(genTaxRatesName, genOneItem),
		fieldText(genPricesName, genOneItem),
	))
}

func TestNewTariffEnergyType_TaxRatesTooMany(t *testing.T) {
	t.Parallel()

	fields := testTariffEnergyTypeFields(t)
	fields.TaxRates = tooMany(fields.TaxRates, tariffEnergyTaxRatesMax)

	_, err := NewTariffEnergyType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, tariffEnergyTaxRatesField)
}

func TestNewTariffEnergyType_PricesEmpty(t *testing.T) {
	t.Parallel()

	fields := testTariffEnergyTypeFields(t)
	fields.Prices = nil

	_, err := NewTariffEnergyType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, pricesField)
}

// testTariffTimePriceType returns a valid TariffTimePriceType with every field
// set.
func testTariffTimePriceType(t *testing.T) TariffTimePriceType {
	t.Helper()

	return must[TariffTimePriceType](t)(
		NewTariffTimePriceType(testTariffTimePriceTypeFields(t)),
	)
}

// testTariffTimePriceTypeFields returns the fields of a valid
// TariffTimePriceType with every field set.
func testTariffTimePriceTypeFields(t *testing.T) TariffTimePriceTypeFields {
	t.Helper()

	return TariffTimePriceTypeFields{
		PriceMinute: genDec(t),
		Conditions:  new(testTariffConditionsType(t)),
		CustomData:  nil,
	}
}

func TestNewTariffTimePriceType(t *testing.T) {
	t.Parallel()

	fields := testTariffTimePriceTypeFields(t)
	value := testTariffTimePriceType(t)

	if value.PriceMinute() != fields.PriceMinute ||
		value.Conditions().String() != fields.Conditions.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("TariffTimePriceType",
		fieldText("priceMinute", genDecimal),
		fieldText(genConditionsName, fields.Conditions.String()),
	))
}

// testTariffTimeType returns a valid TariffTimeType with every field set.
func testTariffTimeType(t *testing.T) TariffTimeType {
	t.Helper()

	return must[TariffTimeType](t)(
		NewTariffTimeType(testTariffTimeTypeFields(t)),
	)
}

// testTariffTimeTypeFields returns the fields of a valid TariffTimeType with
// every field set.
func testTariffTimeTypeFields(t *testing.T) TariffTimeTypeFields {
	t.Helper()

	pricesValue := testTariffTimePriceType(t)
	taxRatesValue := testTaxRateType(t)

	return TariffTimeTypeFields{
		Prices:     []TariffTimePriceType{pricesValue},
		TaxRates:   []TaxRateType{taxRatesValue},
		CustomData: nil,
	}
}

func TestNewTariffTimeType(t *testing.T) {
	t.Parallel()

	fields := testTariffTimeTypeFields(t)
	value := testTariffTimeType(t)

	if len(value.Prices()) != len(fields.Prices) ||
		len(value.TaxRates()) != len(fields.TaxRates) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("TariffTimeType",
		fieldText(genPricesName, genOneItem),
		fieldText(genTaxRatesName, genOneItem),
	))
}

func TestNewTariffTimeType_PricesEmpty(t *testing.T) {
	t.Parallel()

	fields := testTariffTimeTypeFields(t)
	fields.Prices = nil

	_, err := NewTariffTimeType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, tariffTimePricesField)
}

func TestNewTariffTimeType_TaxRatesTooMany(t *testing.T) {
	t.Parallel()

	fields := testTariffTimeTypeFields(t)
	fields.TaxRates = tooMany(fields.TaxRates, tariffTimeTaxRatesMax)

	_, err := NewTariffTimeType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, tariffTimeTaxRatesField)
}

// testTariffFixedPriceType returns a valid TariffFixedPriceType with every
// field set.
func testTariffFixedPriceType(t *testing.T) TariffFixedPriceType {
	t.Helper()

	return must[TariffFixedPriceType](t)(
		NewTariffFixedPriceType(testTariffFixedPriceTypeFields(t)),
	)
}

// testTariffFixedPriceTypeFields returns the fields of a valid
// TariffFixedPriceType with every field set.
func testTariffFixedPriceTypeFields(t *testing.T) TariffFixedPriceTypeFields {
	t.Helper()

	return TariffFixedPriceTypeFields{
		PriceFixed: genDec(t),
		Conditions: new(testTariffConditionsFixedType(t)),
		CustomData: nil,
	}
}

func TestNewTariffFixedPriceType(t *testing.T) {
	t.Parallel()

	fields := testTariffFixedPriceTypeFields(t)
	value := testTariffFixedPriceType(t)

	if value.PriceFixed() != fields.PriceFixed ||
		value.Conditions().String() != fields.Conditions.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("TariffFixedPriceType",
		fieldText("priceFixed", genDecimal),
		fieldText(genConditionsName, fields.Conditions.String()),
	))
}

// testTariffFixedType returns a valid TariffFixedType with every field set.
func testTariffFixedType(t *testing.T) TariffFixedType {
	t.Helper()

	return must[TariffFixedType](t)(
		NewTariffFixedType(testTariffFixedTypeFields(t)),
	)
}

// testTariffFixedTypeFields returns the fields of a valid TariffFixedType with
// every field set.
func testTariffFixedTypeFields(t *testing.T) TariffFixedTypeFields {
	t.Helper()

	pricesValue := testTariffFixedPriceType(t)
	taxRatesValue := testTaxRateType(t)

	return TariffFixedTypeFields{
		Prices:     []TariffFixedPriceType{pricesValue},
		TaxRates:   []TaxRateType{taxRatesValue},
		CustomData: nil,
	}
}

func TestNewTariffFixedType(t *testing.T) {
	t.Parallel()

	fields := testTariffFixedTypeFields(t)
	value := testTariffFixedType(t)

	if len(value.Prices()) != len(fields.Prices) ||
		len(value.TaxRates()) != len(fields.TaxRates) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("TariffFixedType",
		fieldText(genPricesName, genOneItem),
		fieldText(genTaxRatesName, genOneItem),
	))
}

func TestNewTariffFixedType_PricesEmpty(t *testing.T) {
	t.Parallel()

	fields := testTariffFixedTypeFields(t)
	fields.Prices = nil

	_, err := NewTariffFixedType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, tariffFixedPricesField)
}

func TestNewTariffFixedType_TaxRatesTooMany(t *testing.T) {
	t.Parallel()

	fields := testTariffFixedTypeFields(t)
	fields.TaxRates = tooMany(fields.TaxRates, tariffFixedTaxRatesMax)

	_, err := NewTariffFixedType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, tariffFixedTaxRatesField)
}

// testTariffType returns a valid TariffType with every field set.
func testTariffType(t *testing.T) TariffType {
	t.Helper()

	return must[TariffType](t)(
		NewTariffType(testTariffTypeFields(t)),
	)
}

// testTariffTypeFields returns the fields of a valid TariffType with every
// field set.
func testTariffTypeFields(t *testing.T) TariffTypeFields {
	t.Helper()

	descriptionValue := testMessageContentType(t)

	return TariffTypeFields{
		TariffId:         must[String60](t)(NewString60(genText)),
		Currency:         must[String3](t)(NewString3(genText)),
		ValidFrom:        new(genTime(t)),
		Description:      []MessageContentType{descriptionValue},
		Energy:           new(testTariffEnergyType(t)),
		ChargingTime:     new(testTariffTimeType(t)),
		IdleTime:         new(testTariffTimeType(t)),
		FixedFee:         new(testTariffFixedType(t)),
		MinCost:          new(testPriceType(t)),
		MaxCost:          new(testPriceType(t)),
		ReservationTime:  new(testTariffTimeType(t)),
		ReservationFixed: new(testTariffFixedType(t)),
		CustomData:       nil,
	}
}

func TestNewTariffType(t *testing.T) {
	t.Parallel()

	fields := testTariffTypeFields(t)
	value := testTariffType(t)

	for _, differs := range []bool{
		value.TariffId() != fields.TariffId,
		value.Currency() != fields.Currency,
		*value.ValidFrom() != *fields.ValidFrom,
		len(value.Description()) != len(fields.Description),
		value.Energy().String() != fields.Energy.String(),
		value.ChargingTime().String() != fields.ChargingTime.String(),
		value.IdleTime().String() != fields.IdleTime.String(),
		value.FixedFee().String() != fields.FixedFee.String(),
		value.MinCost().String() != fields.MinCost.String(),
		value.MaxCost().String() != fields.MaxCost.String(),
		value.ReservationTime().String() != fields.ReservationTime.String(),
		value.ReservationFixed().String() != fields.ReservationFixed.String(),
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}
}

func TestNewTariffType_String(t *testing.T) {
	t.Parallel()

	fields := testTariffTypeFields(t)
	value := testTariffType(t)

	wantString(t, value.String(), classString("TariffType",
		fieldText(genTariffIdName, genText),
		fieldText("currency", genText),
		fieldText("validFrom", genDateTime),
		fieldText("description", genOneItem),
		fieldText(genEnergyName, fields.Energy.String()),
		fieldText(genChargingTimeName, fields.ChargingTime.String()),
		fieldText(genIdleTimeName, fields.IdleTime.String()),
		fieldText("fixedFee", fields.FixedFee.String()),
		fieldText("minCost", fields.MinCost.String()),
		fieldText("maxCost", fields.MaxCost.String()),
		fieldText(genReservationTimeName, fields.ReservationTime.String()),
		fieldText("reservationFixed", fields.ReservationFixed.String()),
	))
}

func TestNewTariffType_DescriptionTooMany(t *testing.T) {
	t.Parallel()

	fields := testTariffTypeFields(t)
	fields.Description = tooMany(fields.Description, descriptionMax)

	_, err := NewTariffType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, descriptionField)
}

func TestNewTariffType_DescriptionItem(t *testing.T) {
	t.Parallel()

	fields := testTariffTypeFields(t)
	fields.Description = append(fields.Description, MessageContentType{})

	_, err := NewTariffType(fields)
	requireFieldPrefix(t, err, "description[1].")
}

func TestNewTariffType_EnergyInvalid(t *testing.T) {
	t.Parallel()

	fields := testTariffTypeFields(t)
	fields.Energy = &TariffEnergyType{}

	_, err := NewTariffType(fields)
	requireFieldPrefix(t, err, "energy.")
}

func TestNewTariffType_ChargingTimeInvalid(t *testing.T) {
	t.Parallel()

	fields := testTariffTypeFields(t)
	fields.ChargingTime = &TariffTimeType{}

	_, err := NewTariffType(fields)
	requireFieldPrefix(t, err, "chargingTime.")
}

func TestNewTariffType_IdleTimeInvalid(t *testing.T) {
	t.Parallel()

	fields := testTariffTypeFields(t)
	fields.IdleTime = &TariffTimeType{}

	_, err := NewTariffType(fields)
	requireFieldPrefix(t, err, "idleTime.")
}

func TestNewTariffType_FixedFeeInvalid(t *testing.T) {
	t.Parallel()

	fields := testTariffTypeFields(t)
	fields.FixedFee = &TariffFixedType{}

	_, err := NewTariffType(fields)
	requireFieldPrefix(t, err, "fixedFee.")
}

func TestNewTariffType_MinCostInvalid(t *testing.T) {
	t.Parallel()

	fields := testTariffTypeFields(t)
	fields.MinCost = &PriceType{}

	_, err := NewTariffType(fields)
	requireFieldPrefix(t, err, "minCost.")
}

func TestNewTariffType_MaxCostInvalid(t *testing.T) {
	t.Parallel()

	fields := testTariffTypeFields(t)
	fields.MaxCost = &PriceType{}

	_, err := NewTariffType(fields)
	requireFieldPrefix(t, err, "maxCost.")
}

func TestNewTariffType_ReservationTimeInvalid(t *testing.T) {
	t.Parallel()

	fields := testTariffTypeFields(t)
	fields.ReservationTime = &TariffTimeType{}

	_, err := NewTariffType(fields)
	requireFieldPrefix(t, err, "reservationTime.")
}

func TestNewTariffType_ReservationFixedInvalid(t *testing.T) {
	t.Parallel()

	fields := testTariffTypeFields(t)
	fields.ReservationFixed = &TariffFixedType{}

	_, err := NewTariffType(fields)
	requireFieldPrefix(t, err, "reservationFixed.")
}

// testTariffAssignmentType returns a valid TariffAssignmentType with every
// field set.
func testTariffAssignmentType(t *testing.T) TariffAssignmentType {
	t.Helper()

	return must[TariffAssignmentType](t)(
		NewTariffAssignmentType(testTariffAssignmentTypeFields(t)),
	)
}

// testTariffAssignmentTypeFields returns the fields of a valid
// TariffAssignmentType with every field set.
func testTariffAssignmentTypeFields(t *testing.T) TariffAssignmentTypeFields {
	t.Helper()

	evseIDValue := mustInteger(t, genInteger)
	idTokensValue := must[IdentifierString255](t)(
		NewIdentifierString255(genText),
	)

	return TariffAssignmentTypeFields{
		TariffId:   must[String60](t)(NewString60(genText)),
		TariffKind: TariffKindEnumTypeDriverTariff,
		ValidFrom:  new(genTime(t)),
		EvseIds:    []Integer{evseIDValue},
		IdTokens:   []IdentifierString255{idTokensValue},
		CustomData: nil,
	}
}

func TestNewTariffAssignmentType(t *testing.T) {
	t.Parallel()

	fields := testTariffAssignmentTypeFields(t)
	value := testTariffAssignmentType(t)

	if value.TariffId() != fields.TariffId ||
		value.TariffKind() != fields.TariffKind ||
		*value.ValidFrom() != *fields.ValidFrom ||
		len(value.EvseIds()) != len(fields.EvseIds) ||
		len(value.IdTokens()) != len(fields.IdTokens) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("TariffAssignmentType",
		fieldText(genTariffIdName, genText),
		fieldText(genTariffKindName, TariffKindEnumTypeDriverTariff.String()),
		fieldText("validFrom", genDateTime),
		fieldText("evseIds", genOneItem),
		fieldText("idTokens", genOneItem),
	))
}

func TestNewTariffAssignmentType_TariffKindEmpty(t *testing.T) {
	t.Parallel()

	fields := testTariffAssignmentTypeFields(t)
	fields.TariffKind = ""

	_, err := NewTariffAssignmentType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genTariffKindName)
}

func TestNewTariffAssignmentType_TariffKindInvalid(t *testing.T) {
	t.Parallel()

	fields := testTariffAssignmentTypeFields(t)
	fields.TariffKind = testUnknownValue

	_, err := NewTariffAssignmentType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genTariffKindName)
}

// testClearTariffsResultType returns a valid ClearTariffsResultType with every
// field set.
func testClearTariffsResultType(t *testing.T) ClearTariffsResultType {
	t.Helper()

	return must[ClearTariffsResultType](t)(
		NewClearTariffsResultType(testClearTariffsResultTypeFields(t)),
	)
}

// testClearTariffsResultTypeFields returns the fields of a valid
// ClearTariffsResultType with every field set.
func testClearTariffsResultTypeFields(
	t *testing.T,
) ClearTariffsResultTypeFields {
	t.Helper()

	return ClearTariffsResultTypeFields{
		TariffId:   new(must[String60](t)(NewString60(genText))),
		Status:     TariffClearStatusEnumTypeAccepted,
		StatusInfo: new(testStatusInfoType(t)),
		CustomData: nil,
	}
}

func TestNewClearTariffsResultType(t *testing.T) {
	t.Parallel()

	fields := testClearTariffsResultTypeFields(t)
	value := testClearTariffsResultType(t)

	if *value.TariffId() != *fields.TariffId ||
		value.Status() != fields.Status ||
		value.StatusInfo().String() != fields.StatusInfo.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("ClearTariffsResultType",
		fieldText(genTariffIdName, genText),
		fieldText(genStatusName, TariffClearStatusEnumTypeAccepted.String()),
		fieldText("statusInfo", fields.StatusInfo.String()),
	))
}

func TestNewClearTariffsResultType_StatusEmpty(t *testing.T) {
	t.Parallel()

	fields := testClearTariffsResultTypeFields(t)
	fields.Status = ""

	_, err := NewClearTariffsResultType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genStatusName)
}

func TestNewClearTariffsResultType_StatusInvalid(t *testing.T) {
	t.Parallel()

	fields := testClearTariffsResultTypeFields(t)
	fields.Status = testUnknownValue

	_, err := NewClearTariffsResultType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genStatusName)
}

// testCostDimensionType returns a valid CostDimensionType with every field
// set.
func testCostDimensionType(t *testing.T) CostDimensionType {
	t.Helper()

	return must[CostDimensionType](t)(
		NewCostDimensionType(testCostDimensionTypeFields(t)),
	)
}

// testCostDimensionTypeFields returns the fields of a valid CostDimensionType
// with every field set.
func testCostDimensionTypeFields(t *testing.T) CostDimensionTypeFields {
	t.Helper()

	return CostDimensionTypeFields{
		Type:       CostDimensionEnumTypeEnergy,
		Volume:     genDec(t),
		CustomData: nil,
	}
}

func TestNewCostDimensionType(t *testing.T) {
	t.Parallel()

	fields := testCostDimensionTypeFields(t)
	value := testCostDimensionType(t)

	if value.Type() != fields.Type ||
		value.Volume() != fields.Volume ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("CostDimensionType",
		fieldText(genTypeName, CostDimensionEnumTypeEnergy.String()),
		fieldText("volume", genDecimal),
	))
}

func TestNewCostDimensionType_TypeEmpty(t *testing.T) {
	t.Parallel()

	fields := testCostDimensionTypeFields(t)
	fields.Type = ""

	_, err := NewCostDimensionType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genTypeName)
}

func TestNewCostDimensionType_TypeInvalid(t *testing.T) {
	t.Parallel()

	fields := testCostDimensionTypeFields(t)
	fields.Type = testUnknownValue

	_, err := NewCostDimensionType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genTypeName)
}

// testChargingPeriodType returns a valid ChargingPeriodType with every field
// set.
func testChargingPeriodType(t *testing.T) ChargingPeriodType {
	t.Helper()

	return must[ChargingPeriodType](t)(
		NewChargingPeriodType(testChargingPeriodTypeFields(t)),
	)
}

// testChargingPeriodTypeFields returns the fields of a valid
// ChargingPeriodType with every field set.
func testChargingPeriodTypeFields(t *testing.T) ChargingPeriodTypeFields {
	t.Helper()

	dimensionsValue := testCostDimensionType(t)

	return ChargingPeriodTypeFields{
		TariffId:    new(must[String60](t)(NewString60(genText))),
		StartPeriod: genTime(t),
		Dimensions:  []CostDimensionType{dimensionsValue},
		CustomData:  nil,
	}
}

func TestNewChargingPeriodType(t *testing.T) {
	t.Parallel()

	fields := testChargingPeriodTypeFields(t)
	value := testChargingPeriodType(t)

	if *value.TariffId() != *fields.TariffId ||
		value.StartPeriod() != fields.StartPeriod ||
		len(value.Dimensions()) != len(fields.Dimensions) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("ChargingPeriodType",
		fieldText(genTariffIdName, genText),
		fieldText("startPeriod", genDateTime),
		fieldText("dimensions", genOneItem),
	))
}

func TestNewChargingPeriodType_DimensionsItem(t *testing.T) {
	t.Parallel()

	fields := testChargingPeriodTypeFields(t)
	fields.Dimensions = append(fields.Dimensions, CostDimensionType{})

	_, err := NewChargingPeriodType(fields)
	requireFieldPrefix(t, err, "dimensions[1].")
}

// testTotalPriceType returns a valid TotalPriceType with every field set.
func testTotalPriceType(t *testing.T) TotalPriceType {
	t.Helper()

	return must[TotalPriceType](t)(
		NewTotalPriceType(testTotalPriceTypeFields(t)),
	)
}

// testTotalPriceTypeFields returns the fields of a valid TotalPriceType with
// every field set.
func testTotalPriceTypeFields(t *testing.T) TotalPriceTypeFields {
	t.Helper()

	return TotalPriceTypeFields{
		ExclTax:    new(genDec(t)),
		InclTax:    new(genDec(t)),
		CustomData: nil,
	}
}

func TestNewTotalPriceType(t *testing.T) {
	t.Parallel()

	fields := testTotalPriceTypeFields(t)
	value := testTotalPriceType(t)

	if *value.ExclTax() != *fields.ExclTax ||
		*value.InclTax() != *fields.InclTax ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("TotalPriceType",
		fieldText("exclTax", genDecimal),
		fieldText("inclTax", genDecimal),
	))
}

// testTotalCostType returns a valid TotalCostType with every field set.
func testTotalCostType(t *testing.T) TotalCostType {
	t.Helper()

	return must[TotalCostType](t)(
		NewTotalCostType(testTotalCostTypeFields(t)),
	)
}

// testTotalCostTypeFields returns the fields of a valid TotalCostType with
// every field set.
func testTotalCostTypeFields(t *testing.T) TotalCostTypeFields {
	t.Helper()

	return TotalCostTypeFields{
		Currency:         must[String3](t)(NewString3(genText)),
		TypeOfCost:       TariffCostEnumTypeMinCost,
		Fixed:            new(testPriceType(t)),
		Energy:           new(testPriceType(t)),
		ChargingTime:     new(testPriceType(t)),
		IdleTime:         new(testPriceType(t)),
		ReservationTime:  new(testPriceType(t)),
		Total:            testTotalPriceType(t),
		ReservationFixed: new(testPriceType(t)),
		CustomData:       nil,
	}
}

func TestNewTotalCostType(t *testing.T) {
	t.Parallel()

	fields := testTotalCostTypeFields(t)
	value := testTotalCostType(t)

	for _, differs := range []bool{
		value.Currency() != fields.Currency,
		value.TypeOfCost() != fields.TypeOfCost,
		value.Fixed().String() != fields.Fixed.String(),
		value.Energy().String() != fields.Energy.String(),
		value.ChargingTime().String() != fields.ChargingTime.String(),
		value.IdleTime().String() != fields.IdleTime.String(),
		value.ReservationTime().String() != fields.ReservationTime.String(),
		value.Total().String() != fields.Total.String(),
		value.ReservationFixed().String() != fields.ReservationFixed.String(),
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}

	wantString(t, value.String(), classString("TotalCostType",
		fieldText("currency", genText),
		fieldText(genTypeOfCostName, TariffCostEnumTypeMinCost.String()),
		fieldText("fixed", fields.Fixed.String()),
		fieldText(genEnergyName, fields.Energy.String()),
		fieldText(genChargingTimeName, fields.ChargingTime.String()),
		fieldText(genIdleTimeName, fields.IdleTime.String()),
		fieldText(genReservationTimeName, fields.ReservationTime.String()),
		fieldText("total", fields.Total.String()),
		fieldText("reservationFixed", fields.ReservationFixed.String()),
	))
}

func TestNewTotalCostType_TypeOfCostEmpty(t *testing.T) {
	t.Parallel()

	fields := testTotalCostTypeFields(t)
	fields.TypeOfCost = ""

	_, err := NewTotalCostType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genTypeOfCostName)
}

func TestNewTotalCostType_TypeOfCostInvalid(t *testing.T) {
	t.Parallel()

	fields := testTotalCostTypeFields(t)
	fields.TypeOfCost = testUnknownValue

	_, err := NewTotalCostType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genTypeOfCostName)
}

func TestNewTotalCostType_FixedInvalid(t *testing.T) {
	t.Parallel()

	fields := testTotalCostTypeFields(t)
	fields.Fixed = &PriceType{}

	_, err := NewTotalCostType(fields)
	requireFieldPrefix(t, err, "fixed.")
}

func TestNewTotalCostType_EnergyInvalid(t *testing.T) {
	t.Parallel()

	fields := testTotalCostTypeFields(t)
	fields.Energy = &PriceType{}

	_, err := NewTotalCostType(fields)
	requireFieldPrefix(t, err, "energy.")
}

func TestNewTotalCostType_ChargingTimeInvalid(t *testing.T) {
	t.Parallel()

	fields := testTotalCostTypeFields(t)
	fields.ChargingTime = &PriceType{}

	_, err := NewTotalCostType(fields)
	requireFieldPrefix(t, err, "chargingTime.")
}

func TestNewTotalCostType_IdleTimeInvalid(t *testing.T) {
	t.Parallel()

	fields := testTotalCostTypeFields(t)
	fields.IdleTime = &PriceType{}

	_, err := NewTotalCostType(fields)
	requireFieldPrefix(t, err, "idleTime.")
}

func TestNewTotalCostType_ReservationTimeInvalid(t *testing.T) {
	t.Parallel()

	fields := testTotalCostTypeFields(t)
	fields.ReservationTime = &PriceType{}

	_, err := NewTotalCostType(fields)
	requireFieldPrefix(t, err, "reservationTime.")
}

func TestNewTotalCostType_TotalInvalid(t *testing.T) {
	t.Parallel()

	fields := testTotalCostTypeFields(t)
	fields.Total = TotalPriceType{}

	_, err := NewTotalCostType(fields)
	requireFieldPrefix(t, err, "total.")
}

func TestNewTotalCostType_ReservationFixedInvalid(t *testing.T) {
	t.Parallel()

	fields := testTotalCostTypeFields(t)
	fields.ReservationFixed = &PriceType{}

	_, err := NewTotalCostType(fields)
	requireFieldPrefix(t, err, "reservationFixed.")
}

// testTotalUsageType returns a valid TotalUsageType with every field set.
func testTotalUsageType(t *testing.T) TotalUsageType {
	t.Helper()

	return NewTotalUsageType(testTotalUsageTypeFields(t))
}

// testTotalUsageTypeFields returns the fields of a valid TotalUsageType with
// every field set.
func testTotalUsageTypeFields(t *testing.T) TotalUsageTypeFields {
	t.Helper()

	return TotalUsageTypeFields{
		Energy:          genDec(t),
		ChargingTime:    mustInteger(t, genInteger),
		IdleTime:        mustInteger(t, genInteger),
		ReservationTime: new(mustInteger(t, genInteger)),
		CustomData:      nil,
	}
}

func TestNewTotalUsageType(t *testing.T) {
	t.Parallel()

	fields := testTotalUsageTypeFields(t)
	value := testTotalUsageType(t)

	if value.Energy() != fields.Energy ||
		value.ChargingTime() != fields.ChargingTime ||
		value.IdleTime() != fields.IdleTime ||
		*value.ReservationTime() != *fields.ReservationTime ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("TotalUsageType",
		fieldText(genEnergyName, genDecimal),
		fieldText(genChargingTimeName, genIntegerText),
		fieldText(genIdleTimeName, genIntegerText),
		fieldText(genReservationTimeName, genIntegerText),
	))
}

// testCostDetailsType returns a valid CostDetailsType with every field set.
func testCostDetailsType(t *testing.T) CostDetailsType {
	t.Helper()

	return must[CostDetailsType](t)(
		NewCostDetailsType(testCostDetailsTypeFields(t)),
	)
}

// testCostDetailsTypeFields returns the fields of a valid CostDetailsType with
// every field set.
func testCostDetailsTypeFields(t *testing.T) CostDetailsTypeFields {
	t.Helper()

	chargingPeriodsValue := testChargingPeriodType(t)

	return CostDetailsTypeFields{
		FailureToCalculate: new(true),
		FailureReason:      new(must[String500](t)(NewString500(genText))),
		ChargingPeriods:    []ChargingPeriodType{chargingPeriodsValue},
		TotalCost:          testTotalCostType(t),
		TotalUsage:         testTotalUsageType(t),
		CustomData:         nil,
	}
}

func TestNewCostDetailsType(t *testing.T) {
	t.Parallel()

	fields := testCostDetailsTypeFields(t)
	value := testCostDetailsType(t)

	if *value.FailureToCalculate() != *fields.FailureToCalculate ||
		*value.FailureReason() != *fields.FailureReason ||
		len(value.ChargingPeriods()) != len(fields.ChargingPeriods) ||
		value.TotalCost().String() != fields.TotalCost.String() ||
		value.TotalUsage().String() != fields.TotalUsage.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("CostDetailsType",
		fieldText("failureToCalculate", genBoolText),
		fieldText("failureReason", genText),
		fieldText("chargingPeriods", genOneItem),
		fieldText("totalCost", fields.TotalCost.String()),
		fieldText("totalUsage", fields.TotalUsage.String()),
	))
}

func TestNewCostDetailsType_TotalCostInvalid(t *testing.T) {
	t.Parallel()

	fields := testCostDetailsTypeFields(t)
	fields.TotalCost = TotalCostType{}

	_, err := NewCostDetailsType(fields)
	requireFieldPrefix(t, err, "totalCost.")
}

func TestTariffConditions_TimeAndDate(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"", "24:00", "8:00", "08:60"} {
		fields := testTariffConditionsTypeFields(t)
		fields.StartTimeOfDay = new(value)
		fields.EndTimeOfDay = new(value)

		_, err := NewTariffConditionsType(fields)
		requireFieldErrors(
			t, err, timeOrDateErr(value), testStartTime, testEndTime,
		)

		fixed := testTariffConditionsFixedTypeFields(t)
		fixed.StartTimeOfDay = new(value)
		fixed.EndTimeOfDay = new(value)

		_, err = NewTariffConditionsFixedType(fixed)
		requireFieldErrors(
			t, err, timeOrDateErr(value), testStartTime, testEndTime,
		)
	}

	for _, value := range []string{"", "2026-13-01", "2026-12-32", "26-12-24"} {
		fields := testTariffConditionsTypeFields(t)
		fields.ValidFromDate = new(value)
		fields.ValidToDate = new(value)

		_, err := NewTariffConditionsType(fields)
		requireFieldErrors(
			t, err, timeOrDateErr(value), testFromDate, testToDate,
		)

		fixed := testTariffConditionsFixedTypeFields(t)
		fixed.ValidFromDate = new(value)
		fixed.ValidToDate = new(value)

		_, err = NewTariffConditionsFixedType(fixed)
		requireFieldErrors(
			t, err, timeOrDateErr(value), testFromDate, testToDate,
		)
	}
}

func TestTariffConditions_TimeAndDateBounds(t *testing.T) {
	t.Parallel()

	fields := testTariffConditionsTypeFields(t)
	fields.StartTimeOfDay = new(testMidnight)
	fields.EndTimeOfDay = new(testLastMinute)
	fields.ValidFromDate = new(testFirstDate)
	fields.ValidToDate = new(testLastDate)

	_, err := NewTariffConditionsType(fields)
	if err != nil {
		t.Errorf(errUnexpectedFmt, err)
	}
}

// timeOrDateErr returns the error that a bad time or date value wraps.
func timeOrDateErr(value string) error {
	if value == "" {
		return ErrEmptyValue
	}

	return ErrInvalidValue
}

// testMidnight, testLastMinute, testFirstDate and testLastDate are the
// bounds of the time and date regexes of section 2.97.
const (
	testMidnight   = "00:00"
	testLastMinute = "23:59"
	testFirstDate  = "1000-01-01"
	testLastDate   = "2999-12-31"
)

func TestNewPriceType_NoTax(t *testing.T) {
	t.Parallel()

	fields := testPriceTypeFields(t)
	fields.ExclTax = nil
	fields.InclTax = nil

	_, err := NewPriceType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, testExclTax)

	fields.InclTax = new(genDec(t))

	_, err = NewPriceType(fields)
	if err != nil {
		t.Errorf(errUnexpectedFmt, err)
	}
}

func TestNewTotalPriceType_NoTax(t *testing.T) {
	t.Parallel()

	fields := testTotalPriceTypeFields(t)
	fields.ExclTax = nil
	fields.InclTax = nil

	_, err := NewTotalPriceType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, testExclTax)

	fields.ExclTax = new(genDec(t))

	_, err = NewTotalPriceType(fields)
	if err != nil {
		t.Errorf(errUnexpectedFmt, err)
	}
}

func TestTariffConditions_Absent(t *testing.T) {
	t.Parallel()

	fields := testTariffConditionsFixedTypeFields(t)
	fields.StartTimeOfDay = nil
	fields.EndTimeOfDay = nil
	fields.ValidFromDate = nil
	fields.ValidToDate = nil

	_, err := NewTariffConditionsFixedType(fields)
	if err != nil {
		t.Errorf(errUnexpectedFmt, err)
	}
}

func TestTariffPrices_ConditionsInvalid(t *testing.T) {
	t.Parallel()

	conditions := testTariffConditionsType(t)
	conditions.startTimeOfDay = new(testLastDate)
	fixedConditions := testTariffConditionsFixedType(t)
	fixedConditions.startTimeOfDay = new(testLastDate)

	energy := testTariffEnergyPriceTypeFields(t)
	energy.Conditions = &conditions
	_, err := NewTariffEnergyPriceType(energy)
	requireFieldErrors(t, err, ErrInvalidValue, testConditionsTime)

	timePrice := testTariffTimePriceTypeFields(t)
	timePrice.Conditions = &conditions
	_, err = NewTariffTimePriceType(timePrice)
	requireFieldErrors(t, err, ErrInvalidValue, testConditionsTime)

	fixed := testTariffFixedPriceTypeFields(t)
	fixed.Conditions = &fixedConditions
	_, err = NewTariffFixedPriceType(fixed)
	requireFieldErrors(t, err, ErrInvalidValue, testConditionsTime)
}

// testConditionsTime is the Field of a bad startTimeOfDay in the conditions
// of a tariff price.
const testConditionsTime = "conditions.startTimeOfDay"

// testStartTime, testEndTime, testFromDate, testToDate and testExclTax are
// spec field names that the tariff tests check.
const (
	testStartTime = "startTimeOfDay"
	testEndTime   = "endTimeOfDay"
	testFromDate  = "validFromDate"
	testToDate    = "validToDate"
	testExclTax   = "exclTax"
)
