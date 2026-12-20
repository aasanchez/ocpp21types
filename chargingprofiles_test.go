//go:build !functional && !integration

package ocpp21types

import "testing"

// Field names and values that the tests below use.
const (
	genChargingProfileKindName = "chargingProfileKind"
	genChargingRateUnitName    = "chargingRateUnit"
	genCostKindName            = "costKind"
	genDischargeLimitName      = "dischargeLimit"
	genDischargeLimitL2Name    = "dischargeLimit_L2"
	genDischargeLimitL3Name    = "dischargeLimit_L3"
	genIdName                  = "id"
	genLimitName               = "limit"
	genNumberPhasesName        = "numberPhases"
	genPhaseToUseName          = "phaseToUse"
	genSocName                 = "soc"
	genAbove3                  = 4
)

// testV2XFreqWattPointType returns a valid V2XFreqWattPointType with every
// field set.
func testV2XFreqWattPointType(t *testing.T) V2XFreqWattPointType {
	t.Helper()

	return NewV2XFreqWattPointType(testV2XFreqWattPointTypeFields(t))
}

// testV2XFreqWattPointTypeFields returns the fields of a valid
// V2XFreqWattPointType with every field set.
func testV2XFreqWattPointTypeFields(t *testing.T) V2XFreqWattPointTypeFields {
	t.Helper()

	return V2XFreqWattPointTypeFields{
		Frequency:  genDec(t),
		Power:      genDec(t),
		CustomData: nil,
	}
}

func TestNewV2XFreqWattPointType(t *testing.T) {
	t.Parallel()

	fields := testV2XFreqWattPointTypeFields(t)
	value := testV2XFreqWattPointType(t)

	if value.Frequency() != fields.Frequency ||
		value.Power() != fields.Power ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("V2XFreqWattPointType",
		fieldText("frequency", genDecimal),
		fieldText("power", genDecimal),
	))
}

// testV2XSignalWattPointType returns a valid V2XSignalWattPointType with every
// field set.
func testV2XSignalWattPointType(t *testing.T) V2XSignalWattPointType {
	t.Helper()

	return NewV2XSignalWattPointType(testV2XSignalWattPointTypeFields(t))
}

// testV2XSignalWattPointTypeFields returns the fields of a valid
// V2XSignalWattPointType with every field set.
func testV2XSignalWattPointTypeFields(
	t *testing.T,
) V2XSignalWattPointTypeFields {
	t.Helper()

	return V2XSignalWattPointTypeFields{
		Signal:     mustInteger(t, genInteger),
		Power:      genDec(t),
		CustomData: nil,
	}
}

func TestNewV2XSignalWattPointType(t *testing.T) {
	t.Parallel()

	fields := testV2XSignalWattPointTypeFields(t)
	value := testV2XSignalWattPointType(t)

	if value.Signal() != fields.Signal ||
		value.Power() != fields.Power ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("V2XSignalWattPointType",
		fieldText("signal", genIntegerText),
		fieldText("power", genDecimal),
	))
}

// testChargingSchedulePeriodType returns a valid ChargingSchedulePeriodType
// with every field set.
func testChargingSchedulePeriodType(t *testing.T) ChargingSchedulePeriodType {
	t.Helper()

	return must[ChargingSchedulePeriodType](t)(
		NewChargingSchedulePeriodType(testChargingSchedulePeriodTypeFields(t)),
	)
}

// testChargingSchedulePeriodTypeFields returns the fields of a valid
// ChargingSchedulePeriodType with every field set.
func testChargingSchedulePeriodTypeFields(
	t *testing.T,
) ChargingSchedulePeriodTypeFields {
	t.Helper()

	v2xFreqWattCurveValue := testV2XFreqWattPointType(t)
	v2xSignalWattCurveValue := testV2XSignalWattPointType(t)

	return ChargingSchedulePeriodTypeFields{
		StartPeriod:  mustInteger(t, genInteger),
		Limit:        new(genDec(t)),
		LimitL2:      new(genDec(t)),
		LimitL3:      new(genDec(t)),
		NumberPhases: new(mustInteger(t, singlePhase)),
		PhaseToUse:   new(mustInteger(t, genInteger)),
		DischargeLimit: new(
			must[Decimal](t)(NewDecimal(testNegativeDecimal)),
		),
		DischargeLimitL2: new(
			must[Decimal](t)(NewDecimal(testNegativeDecimal)),
		),
		DischargeLimitL3: new(
			must[Decimal](t)(NewDecimal(testNegativeDecimal)),
		),
		Setpoint:               new(genDec(t)),
		SetpointL2:             new(genDec(t)),
		SetpointL3:             new(genDec(t)),
		SetpointReactive:       new(genDec(t)),
		SetpointReactiveL2:     new(genDec(t)),
		SetpointReactiveL3:     new(genDec(t)),
		PreconditioningRequest: new(true),
		EvseSleep:              new(true),
		V2xBaseline:            new(genDec(t)),
		OperationMode:          new(OperationModeEnumTypeIdle),
		V2xFreqWattCurve: []V2XFreqWattPointType{
			v2xFreqWattCurveValue, v2xFreqWattCurveValue,
		},
		V2xSignalWattCurve: []V2XSignalWattPointType{
			v2xSignalWattCurveValue, v2xSignalWattCurveValue,
		},
		CustomData: nil,
	}
}

func TestNewChargingSchedulePeriodType(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	value := testChargingSchedulePeriodType(t)

	for _, differs := range []bool{
		value.StartPeriod() != fields.StartPeriod,
		*value.Limit() != *fields.Limit,
		*value.LimitL2() != *fields.LimitL2,
		*value.LimitL3() != *fields.LimitL3,
		*value.NumberPhases() != *fields.NumberPhases,
		*value.PhaseToUse() != *fields.PhaseToUse,
		*value.DischargeLimit() != *fields.DischargeLimit,
		*value.DischargeLimitL2() != *fields.DischargeLimitL2,
		*value.DischargeLimitL3() != *fields.DischargeLimitL3,
		*value.Setpoint() != *fields.Setpoint,
		*value.SetpointL2() != *fields.SetpointL2,
		*value.SetpointL3() != *fields.SetpointL3,
		*value.SetpointReactive() != *fields.SetpointReactive,
		*value.SetpointReactiveL2() != *fields.SetpointReactiveL2,
		*value.SetpointReactiveL3() != *fields.SetpointReactiveL3,
		*value.PreconditioningRequest() != *fields.PreconditioningRequest,
		*value.EvseSleep() != *fields.EvseSleep,
		*value.V2xBaseline() != *fields.V2xBaseline,
		*value.OperationMode() != *fields.OperationMode,
		len(value.V2xFreqWattCurve()) != len(fields.V2xFreqWattCurve),
		len(value.V2xSignalWattCurve()) != len(fields.V2xSignalWattCurve),
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}
}

func TestNewChargingSchedulePeriodType_String(t *testing.T) {
	t.Parallel()

	value := testChargingSchedulePeriodType(t)

	wantString(t, value.String(), classString("ChargingSchedulePeriodType",
		fieldText("startPeriod", genIntegerText),
		fieldText(genLimitName, genDecimal),
		fieldText("limit_L2", genDecimal),
		fieldText("limit_L3", genDecimal),
		fieldText(genNumberPhasesName, "1"),
		fieldText(genPhaseToUseName, genIntegerText),
		fieldText(genDischargeLimitName, testNegativeDecimal),
		fieldText(genDischargeLimitL2Name, testNegativeDecimal),
		fieldText(genDischargeLimitL3Name, testNegativeDecimal),
		fieldText("setpoint", genDecimal),
		fieldText("setpoint_L2", genDecimal),
		fieldText("setpoint_L3", genDecimal),
		fieldText("setpointReactive", genDecimal),
		fieldText("setpointReactive_L2", genDecimal),
		fieldText("setpointReactive_L3", genDecimal),
		fieldText("preconditioningRequest", genBoolText),
		fieldText("evseSleep", genBoolText),
		fieldText("v2xBaseline", genDecimal),
		fieldText("operationMode", OperationModeEnumTypeIdle.String()),
		fieldText("v2xFreqWattCurve", "[2 items]"),
		fieldText("v2xSignalWattCurve", "[2 items]"),
	))
}

func TestNewChargingSchedulePeriodType_NumberPhasesLow(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.PhaseToUse = nil
	bad := mustInteger(t, testNegative)
	fields.NumberPhases = &bad

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genNumberPhasesName)
}

func TestNewChargingSchedulePeriodType_NumberPhasesHigh(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.PhaseToUse = nil
	bad := mustInteger(t, genAbove3)
	fields.NumberPhases = &bad

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genNumberPhasesName)
}

func TestNewChargingSchedulePeriodType_PhaseToUseLow(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.PhaseToUse = &bad

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genPhaseToUseName)
}

func TestNewChargingSchedulePeriodType_PhaseToUseHigh(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	bad := mustInteger(t, genAbove3)
	fields.PhaseToUse = &bad

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genPhaseToUseName)
}

func TestNewChargingSchedulePeriodType_DischargeLimitHigh(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.DischargeLimit = new(genDec(t))

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genDischargeLimitName)
}

func TestNewChargingSchedulePeriodType_DischargeLimitL2High(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.DischargeLimitL2 = new(genDec(t))

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genDischargeLimitL2Name)
}

func TestNewChargingSchedulePeriodType_DischargeLimitL3High(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.DischargeLimitL3 = new(genDec(t))

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genDischargeLimitL3Name)
}

func TestNewChargingSchedulePeriodType_OperationModeInvalid(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	bad := OperationModeEnumType(testUnknownValue)
	fields.OperationMode = &bad

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "operationMode")
}

func TestNewChargingSchedulePeriodType_V2xFreqWattCurveTooMany(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.V2xFreqWattCurve = tooMany(
		fields.V2xFreqWattCurve, v2xFreqWattCurveMax,
	)

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, v2xFreqWattCurveField)
}

func TestNewChargingSchedulePeriodType_V2xSignalWattCurveTooMany(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.V2xSignalWattCurve = tooMany(
		fields.V2xSignalWattCurve, v2xSignalWattCurveMax,
	)

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, v2xSignalWattCurveField)
}

// testLimitAtSoCType returns a valid LimitAtSoCType with every field set.
func testLimitAtSoCType(t *testing.T) LimitAtSoCType {
	t.Helper()

	return must[LimitAtSoCType](t)(
		NewLimitAtSoCType(testLimitAtSoCTypeFields(t)),
	)
}

// testLimitAtSoCTypeFields returns the fields of a valid LimitAtSoCType with
// every field set.
func testLimitAtSoCTypeFields(t *testing.T) LimitAtSoCTypeFields {
	t.Helper()

	return LimitAtSoCTypeFields{
		Soc:        mustInteger(t, genInteger),
		Limit:      genDec(t),
		CustomData: nil,
	}
}

func TestNewLimitAtSoCType(t *testing.T) {
	t.Parallel()

	fields := testLimitAtSoCTypeFields(t)
	value := testLimitAtSoCType(t)

	if value.Soc() != fields.Soc ||
		value.Limit() != fields.Limit ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("LimitAtSoCType",
		fieldText(genSocName, genIntegerText),
		fieldText(genLimitName, genDecimal),
	))
}

func TestNewLimitAtSoCType_SocLow(t *testing.T) {
	t.Parallel()

	fields := testLimitAtSoCTypeFields(t)
	fields.Soc = mustInteger(t, testNegative)

	_, err := NewLimitAtSoCType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genSocName)
}

func TestNewLimitAtSoCType_SocHigh(t *testing.T) {
	t.Parallel()

	fields := testLimitAtSoCTypeFields(t)
	fields.Soc = mustInteger(t, overPercent)

	_, err := NewLimitAtSoCType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genSocName)
}

// testRelativeTimeIntervalType returns a valid RelativeTimeIntervalType with
// every field set.
func testRelativeTimeIntervalType(t *testing.T) RelativeTimeIntervalType {
	t.Helper()

	return NewRelativeTimeIntervalType(testRelativeTimeIntervalTypeFields(t))
}

// testRelativeTimeIntervalTypeFields returns the fields of a valid
// RelativeTimeIntervalType with every field set.
func testRelativeTimeIntervalTypeFields(
	t *testing.T,
) RelativeTimeIntervalTypeFields {
	t.Helper()

	return RelativeTimeIntervalTypeFields{
		Start:      mustInteger(t, genInteger),
		Duration:   new(mustInteger(t, genInteger)),
		CustomData: nil,
	}
}

func TestNewRelativeTimeIntervalType(t *testing.T) {
	t.Parallel()

	fields := testRelativeTimeIntervalTypeFields(t)
	value := testRelativeTimeIntervalType(t)

	if value.Start() != fields.Start ||
		*value.Duration() != *fields.Duration ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("RelativeTimeIntervalType",
		fieldText("start", genIntegerText),
		fieldText(genDurationName, genIntegerText),
	))
}

// testCostType returns a valid CostType with every field set.
func testCostType(t *testing.T) CostType {
	t.Helper()

	return must[CostType](t)(
		NewCostType(testCostTypeFields(t)),
	)
}

// testCostTypeFields returns the fields of a valid CostType with every field
// set.
func testCostTypeFields(t *testing.T) CostTypeFields {
	t.Helper()

	return CostTypeFields{
		CostKind:         CostKindEnumTypeCarbonDioxideEmission,
		Amount:           mustInteger(t, genInteger),
		AmountMultiplier: new(mustInteger(t, genInteger)),
		CustomData:       nil,
	}
}

func TestNewCostType(t *testing.T) {
	t.Parallel()

	fields := testCostTypeFields(t)
	value := testCostType(t)

	if value.CostKind() != fields.CostKind ||
		value.Amount() != fields.Amount ||
		*value.AmountMultiplier() != *fields.AmountMultiplier ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("CostType",
		fieldText(
			genCostKindName, CostKindEnumTypeCarbonDioxideEmission.String(),
		),
		fieldText("amount", genIntegerText),
		fieldText("amountMultiplier", genIntegerText),
	))
}

func TestNewCostType_CostKindEmpty(t *testing.T) {
	t.Parallel()

	fields := testCostTypeFields(t)
	fields.CostKind = ""

	_, err := NewCostType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genCostKindName)
}

func TestNewCostType_CostKindInvalid(t *testing.T) {
	t.Parallel()

	fields := testCostTypeFields(t)
	fields.CostKind = testUnknownValue

	_, err := NewCostType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genCostKindName)
}

// testConsumptionCostType returns a valid ConsumptionCostType with every field
// set.
func testConsumptionCostType(t *testing.T) ConsumptionCostType {
	t.Helper()

	return must[ConsumptionCostType](t)(
		NewConsumptionCostType(testConsumptionCostTypeFields(t)),
	)
}

// testConsumptionCostTypeFields returns the fields of a valid
// ConsumptionCostType with every field set.
func testConsumptionCostTypeFields(t *testing.T) ConsumptionCostTypeFields {
	t.Helper()

	costValue := testCostType(t)

	return ConsumptionCostTypeFields{
		StartValue: genDec(t),
		Cost:       []CostType{costValue},
		CustomData: nil,
	}
}

func TestNewConsumptionCostType(t *testing.T) {
	t.Parallel()

	fields := testConsumptionCostTypeFields(t)
	value := testConsumptionCostType(t)

	if value.StartValue() != fields.StartValue ||
		len(value.Cost()) != len(fields.Cost) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("ConsumptionCostType",
		fieldText("startValue", genDecimal),
		fieldText("cost", genOneItem),
	))
}

func TestNewConsumptionCostType_CostEmpty(t *testing.T) {
	t.Parallel()

	fields := testConsumptionCostTypeFields(t)
	fields.Cost = nil

	_, err := NewConsumptionCostType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, costField)
}

func TestNewConsumptionCostType_CostTooMany(t *testing.T) {
	t.Parallel()

	fields := testConsumptionCostTypeFields(t)
	fields.Cost = tooMany(fields.Cost, costMax)

	_, err := NewConsumptionCostType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, costField)
}

func TestNewConsumptionCostType_CostItem(t *testing.T) {
	t.Parallel()

	fields := testConsumptionCostTypeFields(t)
	fields.Cost = append(fields.Cost, CostType{})

	_, err := NewConsumptionCostType(fields)
	requireFieldPrefix(t, err, "cost[1].")
}

// testSalesTariffEntryType returns a valid SalesTariffEntryType with every
// field set.
func testSalesTariffEntryType(t *testing.T) SalesTariffEntryType {
	t.Helper()

	return must[SalesTariffEntryType](t)(
		NewSalesTariffEntryType(testSalesTariffEntryTypeFields(t)),
	)
}

// testSalesTariffEntryTypeFields returns the fields of a valid
// SalesTariffEntryType with every field set.
func testSalesTariffEntryTypeFields(t *testing.T) SalesTariffEntryTypeFields {
	t.Helper()

	consumptionCostValue := testConsumptionCostType(t)

	return SalesTariffEntryTypeFields{
		EPriceLevel:          new(mustInteger(t, genInteger)),
		RelativeTimeInterval: testRelativeTimeIntervalType(t),
		ConsumptionCost:      []ConsumptionCostType{consumptionCostValue},
		CustomData:           nil,
	}
}

func TestNewSalesTariffEntryType(t *testing.T) {
	t.Parallel()

	fields := testSalesTariffEntryTypeFields(t)
	value := testSalesTariffEntryType(t)

	if *value.EPriceLevel() != *fields.EPriceLevel ||
		value.RelativeTimeInterval().String() !=
			fields.RelativeTimeInterval.String() ||
		len(value.ConsumptionCost()) != len(fields.ConsumptionCost) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("SalesTariffEntryType",
		fieldText("ePriceLevel", genIntegerText),
		fieldText("relativeTimeInterval", fields.RelativeTimeInterval.String()),
		fieldText("consumptionCost", genOneItem),
	))
}

func TestNewSalesTariffEntryType_EPriceLevelLow(t *testing.T) {
	t.Parallel()

	fields := testSalesTariffEntryTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.EPriceLevel = &bad

	_, err := NewSalesTariffEntryType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "ePriceLevel")
}

func TestNewSalesTariffEntryType_ConsumptionCostTooMany(t *testing.T) {
	t.Parallel()

	fields := testSalesTariffEntryTypeFields(t)
	fields.ConsumptionCost = tooMany(fields.ConsumptionCost, consumptionCostMax)

	_, err := NewSalesTariffEntryType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, consumptionCostField)
}

func TestNewSalesTariffEntryType_ConsumptionCostItem(t *testing.T) {
	t.Parallel()

	fields := testSalesTariffEntryTypeFields(t)
	fields.ConsumptionCost = append(
		fields.ConsumptionCost, ConsumptionCostType{},
	)

	_, err := NewSalesTariffEntryType(fields)
	requireFieldPrefix(t, err, "consumptionCost[1].")
}

// testSalesTariffType returns a valid SalesTariffType with every field set.
func testSalesTariffType(t *testing.T) SalesTariffType {
	t.Helper()

	return must[SalesTariffType](t)(
		NewSalesTariffType(testSalesTariffTypeFields(t)),
	)
}

// testSalesTariffTypeFields returns the fields of a valid SalesTariffType with
// every field set.
func testSalesTariffTypeFields(t *testing.T) SalesTariffTypeFields {
	t.Helper()

	salesTariffEntryValue := testSalesTariffEntryType(t)

	return SalesTariffTypeFields{
		Id:                     mustInteger(t, genInteger),
		SalesTariffDescription: new(must[String32](t)(NewString32(genText))),
		NumEPriceLevels:        new(mustInteger(t, genInteger)),
		SalesTariffEntry:       []SalesTariffEntryType{salesTariffEntryValue},
		CustomData:             nil,
	}
}

func TestNewSalesTariffType(t *testing.T) {
	t.Parallel()

	fields := testSalesTariffTypeFields(t)
	value := testSalesTariffType(t)

	if value.Id() != fields.Id ||
		*value.SalesTariffDescription() != *fields.SalesTariffDescription ||
		*value.NumEPriceLevels() != *fields.NumEPriceLevels ||
		len(value.SalesTariffEntry()) != len(fields.SalesTariffEntry) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("SalesTariffType",
		fieldText(genIdName, genIntegerText),
		fieldText("salesTariffDescription", genText),
		fieldText("numEPriceLevels", genIntegerText),
		fieldText("salesTariffEntry", genOneItem),
	))
}

func TestNewSalesTariffType_IdLow(t *testing.T) {
	t.Parallel()

	fields := testSalesTariffTypeFields(t)
	fields.Id = mustInteger(t, testNegative)

	_, err := NewSalesTariffType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genIdName)
}

func TestNewSalesTariffType_NumEPriceLevelsLow(t *testing.T) {
	t.Parallel()

	fields := testSalesTariffTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.NumEPriceLevels = &bad

	_, err := NewSalesTariffType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "numEPriceLevels")
}

func TestNewSalesTariffType_SalesTariffEntryEmpty(t *testing.T) {
	t.Parallel()

	fields := testSalesTariffTypeFields(t)
	fields.SalesTariffEntry = nil

	_, err := NewSalesTariffType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, salesTariffEntryField)
}

func TestNewSalesTariffType_SalesTariffEntryTooMany(t *testing.T) {
	t.Parallel()

	fields := testSalesTariffTypeFields(t)
	fields.SalesTariffEntry = tooMany(
		fields.SalesTariffEntry, salesTariffEntryMax,
	)

	_, err := NewSalesTariffType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, salesTariffEntryField)
}

// testChargingScheduleType returns a valid ChargingScheduleType with every
// field set.
func testChargingScheduleType(t *testing.T) ChargingScheduleType {
	t.Helper()

	return must[ChargingScheduleType](t)(
		NewChargingScheduleType(testChargingScheduleTypeFields(t)),
	)
}

// testChargingScheduleTypeFields returns the fields of a valid
// ChargingScheduleType with every field set.
func testChargingScheduleTypeFields(t *testing.T) ChargingScheduleTypeFields {
	t.Helper()

	chargingSchedulePeriodValue := testChargingSchedulePeriodType(t)

	return ChargingScheduleTypeFields{
		Id:               mustInteger(t, genInteger),
		StartSchedule:    new(genTime(t)),
		Duration:         new(mustInteger(t, genInteger)),
		ChargingRateUnit: ChargingRateUnitEnumTypeW,
		MinChargingRate:  new(genDec(t)),
		PowerTolerance:   new(genDec(t)),
		SignatureId:      new(mustInteger(t, genInteger)),
		DigestValue:      new(must[String88](t)(NewString88(genText))),
		UseLocalTime:     new(true),
		RandomizedDelay:  new(mustInteger(t, genInteger)),
		SalesTariff:      new(testSalesTariffType(t)),
		ChargingSchedulePeriod: []ChargingSchedulePeriodType{
			chargingSchedulePeriodValue,
		},
		AbsolutePriceSchedule: new(testAbsolutePriceScheduleType(t)),
		PriceLevelSchedule:    new(testPriceLevelScheduleType(t)),
		LimitAtSoC:            new(testLimitAtSoCType(t)),
		CustomData:            nil,
	}
}

func TestNewChargingScheduleType(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleTypeFields(t)
	value := testChargingScheduleType(t)

	for _, differs := range []bool{
		value.Id() != fields.Id,
		*value.StartSchedule() != *fields.StartSchedule,
		*value.Duration() != *fields.Duration,
		value.ChargingRateUnit() != fields.ChargingRateUnit,
		*value.MinChargingRate() != *fields.MinChargingRate,
		*value.PowerTolerance() != *fields.PowerTolerance,
		*value.SignatureId() != *fields.SignatureId,
		*value.DigestValue() != *fields.DigestValue,
		*value.UseLocalTime() != *fields.UseLocalTime,
		*value.RandomizedDelay() != *fields.RandomizedDelay,
		value.SalesTariff().String() != fields.SalesTariff.String(),
		len(value.ChargingSchedulePeriod()) !=
			len(fields.ChargingSchedulePeriod),
		value.AbsolutePriceSchedule().String() !=
			fields.AbsolutePriceSchedule.String(),
		value.PriceLevelSchedule().String() !=
			fields.PriceLevelSchedule.String(),
		value.LimitAtSoC().String() != fields.LimitAtSoC.String(),
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}
}

func TestNewChargingScheduleType_String(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleTypeFields(t)
	value := testChargingScheduleType(t)

	wantString(t, value.String(), classString("ChargingScheduleType",
		fieldText(genIdName, genIntegerText),
		fieldText("startSchedule", genDateTime),
		fieldText(genDurationName, genIntegerText),
		fieldText(genChargingRateUnitName, ChargingRateUnitEnumTypeW.String()),
		fieldText("minChargingRate", genDecimal),
		fieldText("powerTolerance", genDecimal),
		fieldText("signatureId", genIntegerText),
		fieldText("digestValue", genText),
		fieldText("useLocalTime", genBoolText),
		fieldText("randomizedDelay", genIntegerText),
		fieldText("salesTariff", fields.SalesTariff.String()),
		fieldText("chargingSchedulePeriod", genOneItem),
		fieldText("absolutePriceSchedule",
			fields.AbsolutePriceSchedule.String(),
		),
		fieldText("priceLevelSchedule", fields.PriceLevelSchedule.String()),
		fieldText("limitAtSoC", fields.LimitAtSoC.String()),
	))
}

func TestNewChargingScheduleType_ChargingRateUnitEmpty(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleTypeFields(t)
	fields.ChargingRateUnit = ""

	_, err := NewChargingScheduleType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genChargingRateUnitName)
}

func TestNewChargingScheduleType_ChargingRateUnitInvalid(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleTypeFields(t)
	fields.ChargingRateUnit = testUnknownValue

	_, err := NewChargingScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genChargingRateUnitName)
}

func TestNewChargingScheduleType_SignatureIdLow(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.SignatureId = &bad

	_, err := NewChargingScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "signatureId")
}

func TestNewChargingScheduleType_RandomizedDelayLow(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.RandomizedDelay = &bad

	_, err := NewChargingScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "randomizedDelay")
}

func TestNewChargingScheduleType_SalesTariffInvalid(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleTypeFields(t)
	fields.SalesTariff = &SalesTariffType{}

	_, err := NewChargingScheduleType(fields)
	requireFieldPrefix(t, err, "salesTariff.")
}

func TestNewChargingScheduleType_ChargingSchedulePeriodEmpty(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleTypeFields(t)
	fields.ChargingSchedulePeriod = nil

	_, err := NewChargingScheduleType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, chargingSchedulePeriodField)
}

func TestNewChargingScheduleType_ChargingSchedulePeriodTooMany(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleTypeFields(t)
	fields.ChargingSchedulePeriod = tooMany(
		fields.ChargingSchedulePeriod, chargingSchedulePeriodMax,
	)

	_, err := NewChargingScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, chargingSchedulePeriodField)
}

func TestNewChargingScheduleType_AbsolutePriceScheduleInvalid(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleTypeFields(t)
	fields.AbsolutePriceSchedule = &AbsolutePriceScheduleType{}

	_, err := NewChargingScheduleType(fields)
	requireFieldPrefix(t, err, "absolutePriceSchedule.")
}

func TestNewChargingScheduleType_PriceLevelScheduleInvalid(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleTypeFields(t)
	fields.PriceLevelSchedule = &PriceLevelScheduleType{}

	_, err := NewChargingScheduleType(fields)
	requireFieldPrefix(t, err, "priceLevelSchedule.")
}

// testChargingProfileType returns a valid ChargingProfileType with every field
// set.
func testChargingProfileType(t *testing.T) ChargingProfileType {
	t.Helper()

	return must[ChargingProfileType](t)(
		NewChargingProfileType(testChargingProfileTypeFields(t)),
	)
}

// testChargingProfileTypeFields returns the fields of a valid
// ChargingProfileType with every field set.
func testChargingProfileTypeFields(t *testing.T) ChargingProfileTypeFields {
	t.Helper()

	chargingScheduleValue := testChargingScheduleType(t)

	return ChargingProfileTypeFields{
		Id:                     mustInteger(t, genInteger),
		StackLevel:             mustInteger(t, genInteger),
		ChargingProfilePurpose: ChargingProfilePurposeEnumTypeTxProfile,
		ChargingProfileKind:    ChargingProfileKindEnumTypeDynamic,
		RecurrencyKind:         new(RecurrencyKindEnumTypeDaily),
		ValidFrom:              new(genTime(t)),
		ValidTo:                new(genTime(t)),
		TransactionId: new(
			must[IdentifierString36](t)(NewIdentifierString36(genText)),
		),
		MaxOfflineDuration:          new(mustInteger(t, genInteger)),
		InvalidAfterOfflineDuration: new(true),
		DynUpdateInterval:           new(mustInteger(t, genInteger)),
		DynUpdateTime:               new(genTime(t)),
		PriceScheduleSignature: new(
			must[String256](t)(NewString256(genText)),
		),
		ChargingSchedule: []ChargingScheduleType{
			chargingScheduleValue,
		},
		CustomData: nil,
	}
}

func TestNewChargingProfileType(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	value := testChargingProfileType(t)

	for _, differs := range []bool{
		value.Id() != fields.Id,
		value.StackLevel() != fields.StackLevel,
		value.ChargingProfilePurpose() != fields.ChargingProfilePurpose,
		value.ChargingProfileKind() != fields.ChargingProfileKind,
		*value.RecurrencyKind() != *fields.RecurrencyKind,
		*value.ValidFrom() != *fields.ValidFrom,
		*value.ValidTo() != *fields.ValidTo,
		*value.TransactionId() != *fields.TransactionId,
		*value.MaxOfflineDuration() != *fields.MaxOfflineDuration,
		*value.InvalidAfterOfflineDuration() !=
			*fields.InvalidAfterOfflineDuration,
		*value.DynUpdateInterval() != *fields.DynUpdateInterval,
		*value.DynUpdateTime() != *fields.DynUpdateTime,
		*value.PriceScheduleSignature() != *fields.PriceScheduleSignature,
		len(value.ChargingSchedule()) != len(fields.ChargingSchedule),
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}
}

func TestNewChargingProfileType_String(t *testing.T) {
	t.Parallel()

	value := testChargingProfileType(t)

	wantString(t, value.String(), classString("ChargingProfileType",
		fieldText(genIdName, genIntegerText),
		fieldText("stackLevel", genIntegerText),
		fieldText(genChargingProfilePurposeName,
			ChargingProfilePurposeEnumTypeTxProfile.String(),
		),
		fieldText(genChargingProfileKindName,
			ChargingProfileKindEnumTypeDynamic.String(),
		),
		fieldText("recurrencyKind", RecurrencyKindEnumTypeDaily.String()),
		fieldText("validFrom", genDateTime),
		fieldText("validTo", genDateTime),
		fieldText("transactionId", genText),
		fieldText("maxOfflineDuration", genIntegerText),
		fieldText("invalidAfterOfflineDuration", genBoolText),
		fieldText("dynUpdateInterval", genIntegerText),
		fieldText("dynUpdateTime", genDateTime),
		fieldText("priceScheduleSignature", genText),
		fieldText("chargingSchedule", genOneItem),
	))
}

func TestNewChargingProfileType_StackLevelLow(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	fields.StackLevel = mustInteger(t, testNegative)

	_, err := NewChargingProfileType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "stackLevel")
}

func TestNewChargingProfileType_ChargingProfilePurposeEmpty(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	fields.ChargingProfilePurpose = ""

	_, err := NewChargingProfileType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genChargingProfilePurposeName)
}

func TestNewChargingProfileType_ChargingProfilePurposeInvalid(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	fields.ChargingProfilePurpose = testUnknownValue

	_, err := NewChargingProfileType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genChargingProfilePurposeName)
}

func TestNewChargingProfileType_ChargingProfileKindEmpty(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	fields.ChargingProfileKind = ""

	_, err := NewChargingProfileType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genChargingProfileKindName)
}

func TestNewChargingProfileType_ChargingProfileKindInvalid(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	fields.ChargingProfileKind = testUnknownValue

	_, err := NewChargingProfileType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genChargingProfileKindName)
}

func TestNewChargingProfileType_RecurrencyKindInvalid(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	bad := RecurrencyKindEnumType(testUnknownValue)
	fields.RecurrencyKind = &bad

	_, err := NewChargingProfileType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "recurrencyKind")
}

func TestNewChargingProfileType_ChargingScheduleEmpty(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	fields.ChargingSchedule = nil

	_, err := NewChargingProfileType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, chargingScheduleField)
}

func TestNewChargingProfileType_ChargingScheduleTooMany(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	fields.ChargingSchedule = tooMany(
		fields.ChargingSchedule, chargingScheduleMax,
	)

	_, err := NewChargingProfileType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, chargingScheduleField)
}

func TestNewChargingProfileType_ChargingScheduleItem(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	fields.ChargingSchedule = append(
		fields.ChargingSchedule, ChargingScheduleType{},
	)

	_, err := NewChargingProfileType(fields)
	requireFieldPrefix(t, err, "chargingSchedule[1].")
}

// testChargingScheduleUpdateType returns a valid ChargingScheduleUpdateType
// with every field set.
func testChargingScheduleUpdateType(t *testing.T) ChargingScheduleUpdateType {
	t.Helper()

	return must[ChargingScheduleUpdateType](t)(
		NewChargingScheduleUpdateType(testChargingScheduleUpdateTypeFields(t)),
	)
}

// testChargingScheduleUpdateTypeFields returns the fields of a valid
// ChargingScheduleUpdateType with every field set.
func testChargingScheduleUpdateTypeFields(
	t *testing.T,
) ChargingScheduleUpdateTypeFields {
	t.Helper()

	return ChargingScheduleUpdateTypeFields{
		Limit:   new(genDec(t)),
		LimitL2: new(genDec(t)),
		LimitL3: new(genDec(t)),
		DischargeLimit: new(
			must[Decimal](t)(NewDecimal(testNegativeDecimal)),
		),
		DischargeLimitL2: new(
			must[Decimal](t)(NewDecimal(testNegativeDecimal)),
		),
		DischargeLimitL3: new(
			must[Decimal](t)(NewDecimal(testNegativeDecimal)),
		),
		Setpoint:           new(genDec(t)),
		SetpointL2:         new(genDec(t)),
		SetpointL3:         new(genDec(t)),
		SetpointReactive:   new(genDec(t)),
		SetpointReactiveL2: new(genDec(t)),
		SetpointReactiveL3: new(genDec(t)),
		CustomData:         nil,
	}
}

func TestNewChargingScheduleUpdateType(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleUpdateTypeFields(t)
	value := testChargingScheduleUpdateType(t)

	for _, differs := range []bool{
		*value.Limit() != *fields.Limit,
		*value.LimitL2() != *fields.LimitL2,
		*value.LimitL3() != *fields.LimitL3,
		*value.DischargeLimit() != *fields.DischargeLimit,
		*value.DischargeLimitL2() != *fields.DischargeLimitL2,
		*value.DischargeLimitL3() != *fields.DischargeLimitL3,
		*value.Setpoint() != *fields.Setpoint,
		*value.SetpointL2() != *fields.SetpointL2,
		*value.SetpointL3() != *fields.SetpointL3,
		*value.SetpointReactive() != *fields.SetpointReactive,
		*value.SetpointReactiveL2() != *fields.SetpointReactiveL2,
		*value.SetpointReactiveL3() != *fields.SetpointReactiveL3,
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}
}

func TestNewChargingScheduleUpdateType_String(t *testing.T) {
	t.Parallel()

	value := testChargingScheduleUpdateType(t)

	wantString(t, value.String(), classString("ChargingScheduleUpdateType",
		fieldText(genLimitName, genDecimal),
		fieldText("limit_L2", genDecimal),
		fieldText("limit_L3", genDecimal),
		fieldText(genDischargeLimitName, testNegativeDecimal),
		fieldText(genDischargeLimitL2Name, testNegativeDecimal),
		fieldText(genDischargeLimitL3Name, testNegativeDecimal),
		fieldText("setpoint", genDecimal),
		fieldText("setpoint_L2", genDecimal),
		fieldText("setpoint_L3", genDecimal),
		fieldText("setpointReactive", genDecimal),
		fieldText("setpointReactive_L2", genDecimal),
		fieldText("setpointReactive_L3", genDecimal),
	))
}

func TestNewChargingScheduleUpdateType_DischargeLimitHigh(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleUpdateTypeFields(t)
	fields.DischargeLimit = new(genDec(t))

	_, err := NewChargingScheduleUpdateType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genDischargeLimitName)
}

func TestNewChargingScheduleUpdateType_DischargeLimitL2High(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleUpdateTypeFields(t)
	fields.DischargeLimitL2 = new(genDec(t))

	_, err := NewChargingScheduleUpdateType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genDischargeLimitL2Name)
}

func TestNewChargingScheduleUpdateType_DischargeLimitL3High(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleUpdateTypeFields(t)
	fields.DischargeLimitL3 = new(genDec(t))

	_, err := NewChargingScheduleUpdateType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genDischargeLimitL3Name)
}

// testCompositeScheduleType returns a valid CompositeScheduleType with every
// field set.
func testCompositeScheduleType(t *testing.T) CompositeScheduleType {
	t.Helper()

	return must[CompositeScheduleType](t)(
		NewCompositeScheduleType(testCompositeScheduleTypeFields(t)),
	)
}

// testCompositeScheduleTypeFields returns the fields of a valid
// CompositeScheduleType with every field set.
func testCompositeScheduleTypeFields(t *testing.T) CompositeScheduleTypeFields {
	t.Helper()

	chargingSchedulePeriodValue := testChargingSchedulePeriodType(t)

	return CompositeScheduleTypeFields{
		EvseId:           mustInteger(t, genInteger),
		Duration:         mustInteger(t, genInteger),
		ScheduleStart:    genTime(t),
		ChargingRateUnit: ChargingRateUnitEnumTypeW,
		ChargingSchedulePeriod: []ChargingSchedulePeriodType{
			chargingSchedulePeriodValue,
		},
		CustomData: nil,
	}
}

func TestNewCompositeScheduleType(t *testing.T) {
	t.Parallel()

	fields := testCompositeScheduleTypeFields(t)
	value := testCompositeScheduleType(t)

	if value.EvseId() != fields.EvseId ||
		value.Duration() != fields.Duration ||
		value.ScheduleStart() != fields.ScheduleStart ||
		value.ChargingRateUnit() != fields.ChargingRateUnit ||
		len(value.ChargingSchedulePeriod()) !=
			len(fields.ChargingSchedulePeriod) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("CompositeScheduleType",
		fieldText("evseId", genIntegerText),
		fieldText(genDurationName, genIntegerText),
		fieldText("scheduleStart", genDateTime),
		fieldText(genChargingRateUnitName, ChargingRateUnitEnumTypeW.String()),
		fieldText("chargingSchedulePeriod", genOneItem),
	))
}

func TestNewCompositeScheduleType_EvseIdLow(t *testing.T) {
	t.Parallel()

	fields := testCompositeScheduleTypeFields(t)
	fields.EvseId = mustInteger(t, testNegative)

	_, err := NewCompositeScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "evseId")
}

func TestNewCompositeScheduleType_ChargingRateUnitEmpty(t *testing.T) {
	t.Parallel()

	fields := testCompositeScheduleTypeFields(t)
	fields.ChargingRateUnit = ""

	_, err := NewCompositeScheduleType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genChargingRateUnitName)
}

func TestNewCompositeScheduleType_ChargingRateUnitInvalid(t *testing.T) {
	t.Parallel()

	fields := testCompositeScheduleTypeFields(t)
	fields.ChargingRateUnit = testUnknownValue

	_, err := NewCompositeScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genChargingRateUnitName)
}

func TestNewCompositeScheduleType_ChargingSchedulePeriodEmpty(t *testing.T) {
	t.Parallel()

	fields := testCompositeScheduleTypeFields(t)
	fields.ChargingSchedulePeriod = nil

	_, err := NewCompositeScheduleType(fields)
	requireFieldErrors(
		t, err, ErrEmptyValue, compositeScheduleChargingSchedulePeriodField,
	)
}

func TestNewChargingSchedulePeriodType_PhaseToUseZero(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.PhaseToUse = new(mustInteger(t, minNonNegative))

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "phaseToUse")
}

func TestNewChargingSchedulePeriodType_PhaseToUseWithoutSinglePhase(
	t *testing.T,
) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.NumberPhases = nil

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "phaseToUse")
}

func TestNewChargingSchedulePeriodType_CurvesWithOnePoint(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.V2xFreqWattCurve = fields.V2xFreqWattCurve[:oneItem]
	fields.V2xSignalWattCurve = fields.V2xSignalWattCurve[:oneItem]

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(
		t, err, ErrInvalidValue, v2xFreqWattCurveField, v2xSignalWattCurveField,
	)
}

func TestNewChargingSchedulePeriodType_CurvesAbsent(t *testing.T) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.V2xFreqWattCurve = nil
	fields.V2xSignalWattCurve = nil

	_, err := NewChargingSchedulePeriodType(fields)
	if err != nil {
		t.Errorf(errUnexpectedFmt, err)
	}
}

func TestNewChargingProfileType_SchedulesNeedTxProfile(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	fields.ChargingProfilePurpose = testMaxProfile
	fields.ChargingSchedule[firstIndex] = testScheduleWithoutDelay(t)
	fields.ChargingSchedule = append(
		fields.ChargingSchedule, fields.ChargingSchedule[firstIndex],
	)

	_, err := NewChargingProfileType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, chargingScheduleField)
}

func TestNewChargingProfileType_RandomizedDelayNeedsTxPurpose(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	fields.ChargingProfilePurpose = testMaxProfile

	_, err := NewChargingProfileType(fields)
	requireFieldErrors(
		t, err, ErrInvalidValue, "chargingSchedule[0].randomizedDelay",
	)
}

func TestNewChargingProfileType_RandomizedDelayTxDefaultProfile(
	t *testing.T,
) {
	t.Parallel()

	fields := testChargingProfileTypeFields(t)
	fields.ChargingProfilePurpose = testTxDefaultProfile

	_, err := NewChargingProfileType(fields)
	if err != nil {
		t.Errorf(errUnexpectedFmt, err)
	}
}

func TestNewChargingProfileType_RandomizedDelayZero(t *testing.T) {
	t.Parallel()

	scheduleFields := testChargingScheduleTypeFields(t)
	scheduleFields.RandomizedDelay = new(mustInteger(t, minNonNegative))

	fields := testChargingProfileTypeFields(t)
	fields.ChargingProfilePurpose = testMaxProfile
	fields.ChargingSchedule[firstIndex] = must[ChargingScheduleType](t)(
		NewChargingScheduleType(scheduleFields),
	)

	_, err := NewChargingProfileType(fields)
	if err != nil {
		t.Errorf(errUnexpectedFmt, err)
	}
}

// testMaxProfile is a purpose other than TxProfile and TxDefaultProfile.
const testMaxProfile = ChargingProfilePurposeEnumTypeChargingStationMaxProfile

// testTxDefaultProfile is the purpose TxDefaultProfile.
const testTxDefaultProfile = ChargingProfilePurposeEnumTypeTxDefaultProfile

// testScheduleWithoutDelay returns a valid ChargingScheduleType without
// randomizedDelay.
func testScheduleWithoutDelay(t *testing.T) ChargingScheduleType {
	t.Helper()

	fields := testChargingScheduleTypeFields(t)
	fields.RandomizedDelay = nil

	return must[ChargingScheduleType](t)(NewChargingScheduleType(fields))
}

// testBelowMultiplier and testAboveMultiplier are just out of the range of
// amountMultiplier (section 2.32).
const (
	testBelowMultiplier = minAmountMultiplier - 1
	testAboveMultiplier = maxAmountMultiplier + 1
)

func TestNewCostType_AmountMultiplierRange(t *testing.T) {
	t.Parallel()

	for _, multiplier := range []int{
		testBelowMultiplier, testAboveMultiplier,
	} {
		fields := testCostTypeFields(t)
		fields.AmountMultiplier = new(mustInteger(t, multiplier))

		_, err := NewCostType(fields)
		requireFieldErrors(t, err, ErrInvalidValue, "amountMultiplier")
	}
}

func TestNewCostType_AmountMultiplierBounds(t *testing.T) {
	t.Parallel()

	for _, multiplier := range []int{
		minAmountMultiplier, maxAmountMultiplier,
	} {
		fields := testCostTypeFields(t)
		fields.AmountMultiplier = new(mustInteger(t, multiplier))

		_, err := NewCostType(fields)
		if err != nil {
			t.Errorf(errUnexpectedFmt, err)
		}
	}
}

// testLocalFrequencyPeriod returns a valid ChargingSchedulePeriodType with
// operationMode LocalFrequency.
func testLocalFrequencyPeriod(t *testing.T) ChargingSchedulePeriodType {
	t.Helper()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.OperationMode = new(OperationModeEnumTypeLocalFrequency)

	return must[ChargingSchedulePeriodType](t)(
		NewChargingSchedulePeriodType(fields),
	)
}

func TestNewChargingSchedulePeriodType_LocalFrequencyNeedsCurve(
	t *testing.T,
) {
	t.Parallel()

	fields := testChargingSchedulePeriodTypeFields(t)
	fields.OperationMode = new(OperationModeEnumTypeLocalFrequency)
	fields.V2xFreqWattCurve = nil

	_, err := NewChargingSchedulePeriodType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, v2xFreqWattCurveField)
}

func TestNewChargingScheduleType_LocalFrequencyNeedsWatts(t *testing.T) {
	t.Parallel()

	fields := testChargingScheduleTypeFields(t)
	fields.ChargingSchedulePeriod = append(
		fields.ChargingSchedulePeriod, testLocalFrequencyPeriod(t),
	)

	_, err := NewChargingScheduleType(fields)
	if err != nil {
		t.Errorf(errUnexpectedFmt, err)
	}

	fields.ChargingRateUnit = ChargingRateUnitEnumTypeA

	_, err = NewChargingScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genChargingRateUnitName)
}

func TestNewCompositeScheduleType_LocalFrequencyNeedsWatts(t *testing.T) {
	t.Parallel()

	fields := testCompositeScheduleTypeFields(t)
	fields.ChargingRateUnit = ChargingRateUnitEnumTypeA

	_, err := NewCompositeScheduleType(fields)
	if err != nil {
		t.Errorf(errUnexpectedFmt, err)
	}

	fields.ChargingSchedulePeriod = []ChargingSchedulePeriodType{
		testLocalFrequencyPeriod(t),
	}

	_, err = NewCompositeScheduleType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genChargingRateUnitName)
}
