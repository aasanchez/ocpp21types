//go:build !functional && !integration

package ocpp21types

import "testing"

// Field names and values that the tests below use.
const (
	genCurveTypeName    = "curveType"
	genIsDefaultName    = "isDefault"
	genIsSupersededName = "isSuperseded"
	genPriorityName     = "priority"
	genStartTimeName    = "startTime"
	genUnitName         = "unit"
	genYUnitName        = "yUnit"
)

// testDERCurvePointsType returns a valid DERCurvePointsType with every field
// set.
func testDERCurvePointsType(t *testing.T) DERCurvePointsType {
	t.Helper()

	return NewDERCurvePointsType(testDERCurvePointsTypeFields(t))
}

// testDERCurvePointsTypeFields returns the fields of a valid
// DERCurvePointsType with every field set.
func testDERCurvePointsTypeFields(t *testing.T) DERCurvePointsTypeFields {
	t.Helper()

	return DERCurvePointsTypeFields{
		X:          genDec(t),
		Y:          genDec(t),
		CustomData: nil,
	}
}

func TestNewDERCurvePointsType(t *testing.T) {
	t.Parallel()

	fields := testDERCurvePointsTypeFields(t)
	value := testDERCurvePointsType(t)

	if value.X() != fields.X ||
		value.Y() != fields.Y ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("DERCurvePointsType",
		fieldText("x", genDecimal),
		fieldText("y", genDecimal),
	))
}

// testHysteresisType returns a valid HysteresisType with every field set.
func testHysteresisType(t *testing.T) HysteresisType {
	t.Helper()

	return NewHysteresisType(testHysteresisTypeFields(t))
}

// testHysteresisTypeFields returns the fields of a valid HysteresisType with
// every field set.
func testHysteresisTypeFields(t *testing.T) HysteresisTypeFields {
	t.Helper()

	return HysteresisTypeFields{
		HysteresisHigh:     new(genDec(t)),
		HysteresisLow:      new(genDec(t)),
		HysteresisDelay:    new(genDec(t)),
		HysteresisGradient: new(genDec(t)),
		CustomData:         nil,
	}
}

func TestNewHysteresisType(t *testing.T) {
	t.Parallel()

	fields := testHysteresisTypeFields(t)
	value := testHysteresisType(t)

	if *value.HysteresisHigh() != *fields.HysteresisHigh ||
		*value.HysteresisLow() != *fields.HysteresisLow ||
		*value.HysteresisDelay() != *fields.HysteresisDelay ||
		*value.HysteresisGradient() != *fields.HysteresisGradient ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("HysteresisType",
		fieldText("hysteresisHigh", genDecimal),
		fieldText("hysteresisLow", genDecimal),
		fieldText("hysteresisDelay", genDecimal),
		fieldText("hysteresisGradient", genDecimal),
	))
}

// testVoltageParamsType returns a valid VoltageParamsType with every field
// set.
func testVoltageParamsType(t *testing.T) VoltageParamsType {
	t.Helper()

	return must[VoltageParamsType](t)(
		NewVoltageParamsType(testVoltageParamsTypeFields(t)),
	)
}

// testVoltageParamsTypeFields returns the fields of a valid VoltageParamsType
// with every field set.
func testVoltageParamsTypeFields(t *testing.T) VoltageParamsTypeFields {
	t.Helper()

	return VoltageParamsTypeFields{
		Hv10MinMeanValue:     new(genDec(t)),
		Hv10MinMeanTripDelay: new(genDec(t)),
		PowerDuringCessation: new(PowerDuringCessationEnumTypeActive),
		CustomData:           nil,
	}
}

func TestNewVoltageParamsType(t *testing.T) {
	t.Parallel()

	fields := testVoltageParamsTypeFields(t)
	value := testVoltageParamsType(t)

	if *value.Hv10MinMeanValue() != *fields.Hv10MinMeanValue ||
		*value.Hv10MinMeanTripDelay() != *fields.Hv10MinMeanTripDelay ||
		*value.PowerDuringCessation() != *fields.PowerDuringCessation ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("VoltageParamsType",
		fieldText("hv10MinMeanValue", genDecimal),
		fieldText("hv10MinMeanTripDelay", genDecimal),
		fieldText("powerDuringCessation",
			PowerDuringCessationEnumTypeActive.String(),
		),
	))
}

func TestNewVoltageParamsType_PowerDuringCessationInvalid(t *testing.T) {
	t.Parallel()

	fields := testVoltageParamsTypeFields(t)
	bad := PowerDuringCessationEnumType(testUnknownValue)
	fields.PowerDuringCessation = &bad

	_, err := NewVoltageParamsType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "powerDuringCessation")
}

// testReactivePowerParamsType returns a valid ReactivePowerParamsType with
// every field set.
func testReactivePowerParamsType(t *testing.T) ReactivePowerParamsType {
	t.Helper()

	return NewReactivePowerParamsType(testReactivePowerParamsTypeFields(t))
}

// testReactivePowerParamsTypeFields returns the fields of a valid
// ReactivePowerParamsType with every field set.
func testReactivePowerParamsTypeFields(
	t *testing.T,
) ReactivePowerParamsTypeFields {
	t.Helper()

	return ReactivePowerParamsTypeFields{
		VRef:                       new(genDec(t)),
		AutonomousVRefEnable:       new(true),
		AutonomousVRefTimeConstant: new(genDec(t)),
		CustomData:                 nil,
	}
}

func TestNewReactivePowerParamsType(t *testing.T) {
	t.Parallel()

	fields := testReactivePowerParamsTypeFields(t)
	value := testReactivePowerParamsType(t)

	if *value.VRef() != *fields.VRef ||
		*value.AutonomousVRefEnable() != *fields.AutonomousVRefEnable ||
		*value.AutonomousVRefTimeConstant() !=
			*fields.AutonomousVRefTimeConstant ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("ReactivePowerParamsType",
		fieldText("vRef", genDecimal),
		fieldText("autonomousVRefEnable", genBoolText),
		fieldText("autonomousVRefTimeConstant", genDecimal),
	))
}

// testDERCurveType returns a valid DERCurveType with every field set.
func testDERCurveType(t *testing.T) DERCurveType {
	t.Helper()

	return must[DERCurveType](t)(
		NewDERCurveType(testDERCurveTypeFields(t)),
	)
}

// testDERCurveTypeFields returns the fields of a valid DERCurveType with every
// field set.
func testDERCurveTypeFields(t *testing.T) DERCurveTypeFields {
	t.Helper()

	curveDataValue := testDERCurvePointsType(t)

	return DERCurveTypeFields{
		Priority:            mustInteger(t, genInteger),
		YUnit:               DERUnitEnumTypePctMaxW,
		ResponseTime:        new(genDec(t)),
		StartTime:           new(genTime(t)),
		Duration:            new(genDec(t)),
		Hysteresis:          new(testHysteresisType(t)),
		VoltageParams:       new(testVoltageParamsType(t)),
		ReactivePowerParams: new(testReactivePowerParamsType(t)),
		CurveData:           []DERCurvePointsType{curveDataValue},
		CustomData:          nil,
	}
}

func TestNewDERCurveType(t *testing.T) {
	t.Parallel()

	fields := testDERCurveTypeFields(t)
	value := testDERCurveType(t)

	for _, differs := range []bool{
		value.Priority() != fields.Priority,
		value.YUnit() != fields.YUnit,
		*value.ResponseTime() != *fields.ResponseTime,
		*value.StartTime() != *fields.StartTime,
		*value.Duration() != *fields.Duration,
		value.Hysteresis().String() != fields.Hysteresis.String(),
		value.VoltageParams().String() != fields.VoltageParams.String(),
		value.ReactivePowerParams().String() !=
			fields.ReactivePowerParams.String(),
		len(value.CurveData()) != len(fields.CurveData),
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}

	wantString(t, value.String(), classString("DERCurveType",
		fieldText(genPriorityName, genIntegerText),
		fieldText(genYUnitName, DERUnitEnumTypePctMaxW.String()),
		fieldText("responseTime", genDecimal),
		fieldText(genStartTimeName, genDateTime),
		fieldText(genDurationName, genDecimal),
		fieldText("hysteresis", fields.Hysteresis.String()),
		fieldText("voltageParams", fields.VoltageParams.String()),
		fieldText("reactivePowerParams", fields.ReactivePowerParams.String()),
		fieldText("curveData", genOneItem),
	))
}

func TestNewDERCurveType_PriorityLow(t *testing.T) {
	t.Parallel()

	fields := testDERCurveTypeFields(t)
	fields.Priority = mustInteger(t, testNegative)

	_, err := NewDERCurveType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genPriorityName)
}

func TestNewDERCurveType_YUnitEmpty(t *testing.T) {
	t.Parallel()

	fields := testDERCurveTypeFields(t)
	fields.YUnit = ""

	_, err := NewDERCurveType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genYUnitName)
}

func TestNewDERCurveType_YUnitInvalid(t *testing.T) {
	t.Parallel()

	fields := testDERCurveTypeFields(t)
	fields.YUnit = testUnknownValue

	_, err := NewDERCurveType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genYUnitName)
}

func TestNewDERCurveType_CurveDataEmpty(t *testing.T) {
	t.Parallel()

	fields := testDERCurveTypeFields(t)
	fields.CurveData = nil

	_, err := NewDERCurveType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, curveDataField)
}

func TestNewDERCurveType_CurveDataTooMany(t *testing.T) {
	t.Parallel()

	fields := testDERCurveTypeFields(t)
	fields.CurveData = tooMany(fields.CurveData, curveDataMax)

	_, err := NewDERCurveType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, curveDataField)
}

// testDERCurveGetType returns a valid DERCurveGetType with every field set.
func testDERCurveGetType(t *testing.T) DERCurveGetType {
	t.Helper()

	return must[DERCurveGetType](t)(
		NewDERCurveGetType(testDERCurveGetTypeFields(t)),
	)
}

// testDERCurveGetTypeFields returns the fields of a valid DERCurveGetType with
// every field set.
func testDERCurveGetTypeFields(t *testing.T) DERCurveGetTypeFields {
	t.Helper()

	return DERCurveGetTypeFields{
		Id:           genIdentifier36(t),
		CurveType:    DERControlEnumTypeWattPF,
		IsDefault:    true,
		IsSuperseded: true,
		Curve:        testDERCurveType(t),
		CustomData:   nil,
	}
}

func TestNewDERCurveGetType(t *testing.T) {
	t.Parallel()

	fields := testDERCurveGetTypeFields(t)
	value := testDERCurveGetType(t)

	if value.Id() != fields.Id ||
		value.CurveType() != fields.CurveType ||
		value.IsDefault() != fields.IsDefault ||
		value.IsSuperseded() != fields.IsSuperseded ||
		value.Curve().String() != fields.Curve.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("DERCurveGetType",
		fieldText(genIdName, genText),
		fieldText(genCurveTypeName, DERControlEnumTypeWattPF.String()),
		fieldText(genIsDefaultName, genBoolText),
		fieldText(genIsSupersededName, genBoolText),
		fieldText("curve", fields.Curve.String()),
	))
}

func TestNewDERCurveGetType_CurveTypeEmpty(t *testing.T) {
	t.Parallel()

	fields := testDERCurveGetTypeFields(t)
	fields.CurveType = ""

	_, err := NewDERCurveGetType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genCurveTypeName)
}

func TestNewDERCurveGetType_CurveTypeInvalid(t *testing.T) {
	t.Parallel()

	fields := testDERCurveGetTypeFields(t)
	fields.CurveType = testUnknownValue

	_, err := NewDERCurveGetType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genCurveTypeName)
}

func TestNewDERCurveGetType_CurveInvalid(t *testing.T) {
	t.Parallel()

	fields := testDERCurveGetTypeFields(t)
	fields.Curve = DERCurveType{}

	_, err := NewDERCurveGetType(fields)
	requireFieldPrefix(t, err, "curve.")
}

// testEnterServiceType returns a valid EnterServiceType with every field set.
func testEnterServiceType(t *testing.T) EnterServiceType {
	t.Helper()

	return must[EnterServiceType](t)(
		NewEnterServiceType(testEnterServiceTypeFields(t)),
	)
}

// testEnterServiceTypeFields returns the fields of a valid EnterServiceType
// with every field set.
func testEnterServiceTypeFields(t *testing.T) EnterServiceTypeFields {
	t.Helper()

	return EnterServiceTypeFields{
		Priority:    mustInteger(t, genInteger),
		HighVoltage: genDec(t),
		LowVoltage:  genDec(t),
		HighFreq:    genDec(t),
		LowFreq:     genDec(t),
		Delay:       new(genDec(t)),
		RandomDelay: new(genDec(t)),
		RampRate:    new(genDec(t)),
		CustomData:  nil,
	}
}

func TestNewEnterServiceType(t *testing.T) {
	t.Parallel()

	fields := testEnterServiceTypeFields(t)
	value := testEnterServiceType(t)

	for _, differs := range []bool{
		value.Priority() != fields.Priority,
		value.HighVoltage() != fields.HighVoltage,
		value.LowVoltage() != fields.LowVoltage,
		value.HighFreq() != fields.HighFreq,
		value.LowFreq() != fields.LowFreq,
		*value.Delay() != *fields.Delay,
		*value.RandomDelay() != *fields.RandomDelay,
		*value.RampRate() != *fields.RampRate,
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}

	wantString(t, value.String(), classString("EnterServiceType",
		fieldText(genPriorityName, genIntegerText),
		fieldText("highVoltage", genDecimal),
		fieldText("lowVoltage", genDecimal),
		fieldText("highFreq", genDecimal),
		fieldText("lowFreq", genDecimal),
		fieldText("delay", genDecimal),
		fieldText("randomDelay", genDecimal),
		fieldText("rampRate", genDecimal),
	))
}

func TestNewEnterServiceType_PriorityLow(t *testing.T) {
	t.Parallel()

	fields := testEnterServiceTypeFields(t)
	fields.Priority = mustInteger(t, testNegative)

	_, err := NewEnterServiceType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genPriorityName)
}

// testEnterServiceGetType returns a valid EnterServiceGetType with every field
// set.
func testEnterServiceGetType(t *testing.T) EnterServiceGetType {
	t.Helper()

	return must[EnterServiceGetType](t)(
		NewEnterServiceGetType(testEnterServiceGetTypeFields(t)),
	)
}

// testEnterServiceGetTypeFields returns the fields of a valid
// EnterServiceGetType with every field set.
func testEnterServiceGetTypeFields(t *testing.T) EnterServiceGetTypeFields {
	t.Helper()

	return EnterServiceGetTypeFields{
		Id:           genIdentifier36(t),
		EnterService: testEnterServiceType(t),
		CustomData:   nil,
	}
}

func TestNewEnterServiceGetType(t *testing.T) {
	t.Parallel()

	fields := testEnterServiceGetTypeFields(t)
	value := testEnterServiceGetType(t)

	if value.Id() != fields.Id ||
		value.EnterService().String() != fields.EnterService.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("EnterServiceGetType",
		fieldText(genIdName, genText),
		fieldText("enterService", fields.EnterService.String()),
	))
}

// testFixedPFType returns a valid FixedPFType with every field set.
func testFixedPFType(t *testing.T) FixedPFType {
	t.Helper()

	return must[FixedPFType](t)(
		NewFixedPFType(testFixedPFTypeFields(t)),
	)
}

// testFixedPFTypeFields returns the fields of a valid FixedPFType with every
// field set.
func testFixedPFTypeFields(t *testing.T) FixedPFTypeFields {
	t.Helper()

	return FixedPFTypeFields{
		Priority:     mustInteger(t, genInteger),
		Displacement: must[Decimal](t)(NewDecimal(maxPowerFactorText)),
		Excitation:   true,
		StartTime:    new(genTime(t)),
		Duration:     new(genDec(t)),
		CustomData:   nil,
	}
}

func TestNewFixedPFType(t *testing.T) {
	t.Parallel()

	fields := testFixedPFTypeFields(t)
	value := testFixedPFType(t)

	if value.Priority() != fields.Priority ||
		value.Displacement() != fields.Displacement ||
		value.Excitation() != fields.Excitation ||
		*value.StartTime() != *fields.StartTime ||
		*value.Duration() != *fields.Duration ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("FixedPFType",
		fieldText(genPriorityName, genIntegerText),
		fieldText("displacement", maxPowerFactorText),
		fieldText("excitation", genBoolText),
		fieldText(genStartTimeName, genDateTime),
		fieldText(genDurationName, genDecimal),
	))
}

func TestNewFixedPFType_PriorityLow(t *testing.T) {
	t.Parallel()

	fields := testFixedPFTypeFields(t)
	fields.Priority = mustInteger(t, testNegative)

	_, err := NewFixedPFType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genPriorityName)
}

// testFixedPFGetType returns a valid FixedPFGetType with every field set.
func testFixedPFGetType(t *testing.T) FixedPFGetType {
	t.Helper()

	return must[FixedPFGetType](t)(
		NewFixedPFGetType(testFixedPFGetTypeFields(t)),
	)
}

// testFixedPFGetTypeFields returns the fields of a valid FixedPFGetType with
// every field set.
func testFixedPFGetTypeFields(t *testing.T) FixedPFGetTypeFields {
	t.Helper()

	return FixedPFGetTypeFields{
		Id:           genIdentifier36(t),
		IsDefault:    true,
		IsSuperseded: true,
		FixedPF:      testFixedPFType(t),
		CustomData:   nil,
	}
}

func TestNewFixedPFGetType(t *testing.T) {
	t.Parallel()

	fields := testFixedPFGetTypeFields(t)
	value := testFixedPFGetType(t)

	if value.Id() != fields.Id ||
		value.IsDefault() != fields.IsDefault ||
		value.IsSuperseded() != fields.IsSuperseded ||
		value.FixedPF().String() != fields.FixedPF.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("FixedPFGetType",
		fieldText(genIdName, genText),
		fieldText(genIsDefaultName, genBoolText),
		fieldText(genIsSupersededName, genBoolText),
		fieldText("fixedPF", fields.FixedPF.String()),
	))
}

// testFixedVarType returns a valid FixedVarType with every field set.
func testFixedVarType(t *testing.T) FixedVarType {
	t.Helper()

	return must[FixedVarType](t)(
		NewFixedVarType(testFixedVarTypeFields(t)),
	)
}

// testFixedVarTypeFields returns the fields of a valid FixedVarType with every
// field set.
func testFixedVarTypeFields(t *testing.T) FixedVarTypeFields {
	t.Helper()

	return FixedVarTypeFields{
		Priority:   mustInteger(t, genInteger),
		Setpoint:   genDec(t),
		Unit:       DERUnitEnumTypePctMaxW,
		StartTime:  new(genTime(t)),
		Duration:   new(genDec(t)),
		CustomData: nil,
	}
}

func TestNewFixedVarType(t *testing.T) {
	t.Parallel()

	fields := testFixedVarTypeFields(t)
	value := testFixedVarType(t)

	if value.Priority() != fields.Priority ||
		value.Setpoint() != fields.Setpoint ||
		value.Unit() != fields.Unit ||
		*value.StartTime() != *fields.StartTime ||
		*value.Duration() != *fields.Duration ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("FixedVarType",
		fieldText(genPriorityName, genIntegerText),
		fieldText("setpoint", genDecimal),
		fieldText(genUnitName, DERUnitEnumTypePctMaxW.String()),
		fieldText(genStartTimeName, genDateTime),
		fieldText(genDurationName, genDecimal),
	))
}

func TestNewFixedVarType_PriorityLow(t *testing.T) {
	t.Parallel()

	fields := testFixedVarTypeFields(t)
	fields.Priority = mustInteger(t, testNegative)

	_, err := NewFixedVarType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genPriorityName)
}

func TestNewFixedVarType_UnitEmpty(t *testing.T) {
	t.Parallel()

	fields := testFixedVarTypeFields(t)
	fields.Unit = ""

	_, err := NewFixedVarType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genUnitName)
}

func TestNewFixedVarType_UnitInvalid(t *testing.T) {
	t.Parallel()

	fields := testFixedVarTypeFields(t)
	fields.Unit = testUnknownValue

	_, err := NewFixedVarType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genUnitName)
}

// testFixedVarGetType returns a valid FixedVarGetType with every field set.
func testFixedVarGetType(t *testing.T) FixedVarGetType {
	t.Helper()

	return must[FixedVarGetType](t)(
		NewFixedVarGetType(testFixedVarGetTypeFields(t)),
	)
}

// testFixedVarGetTypeFields returns the fields of a valid FixedVarGetType with
// every field set.
func testFixedVarGetTypeFields(t *testing.T) FixedVarGetTypeFields {
	t.Helper()

	return FixedVarGetTypeFields{
		Id:           genIdentifier36(t),
		IsDefault:    true,
		IsSuperseded: true,
		FixedVar:     testFixedVarType(t),
		CustomData:   nil,
	}
}

func TestNewFixedVarGetType(t *testing.T) {
	t.Parallel()

	fields := testFixedVarGetTypeFields(t)
	value := testFixedVarGetType(t)

	if value.Id() != fields.Id ||
		value.IsDefault() != fields.IsDefault ||
		value.IsSuperseded() != fields.IsSuperseded ||
		value.FixedVar().String() != fields.FixedVar.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("FixedVarGetType",
		fieldText(genIdName, genText),
		fieldText(genIsDefaultName, genBoolText),
		fieldText(genIsSupersededName, genBoolText),
		fieldText("fixedVar", fields.FixedVar.String()),
	))
}

func TestNewFixedVarGetType_FixedVarInvalid(t *testing.T) {
	t.Parallel()

	fields := testFixedVarGetTypeFields(t)
	fields.FixedVar = FixedVarType{}

	_, err := NewFixedVarGetType(fields)
	requireFieldPrefix(t, err, "fixedVar.")
}

// testFreqDroopType returns a valid FreqDroopType with every field set.
func testFreqDroopType(t *testing.T) FreqDroopType {
	t.Helper()

	return must[FreqDroopType](t)(
		NewFreqDroopType(testFreqDroopTypeFields(t)),
	)
}

// testFreqDroopTypeFields returns the fields of a valid FreqDroopType with
// every field set.
func testFreqDroopTypeFields(t *testing.T) FreqDroopTypeFields {
	t.Helper()

	return FreqDroopTypeFields{
		Priority:     mustInteger(t, genInteger),
		OverFreq:     genDec(t),
		UnderFreq:    genDec(t),
		OverDroop:    genDec(t),
		UnderDroop:   genDec(t),
		ResponseTime: genDec(t),
		StartTime:    new(genTime(t)),
		Duration:     new(genDec(t)),
		CustomData:   nil,
	}
}

func TestNewFreqDroopType(t *testing.T) {
	t.Parallel()

	fields := testFreqDroopTypeFields(t)
	value := testFreqDroopType(t)

	for _, differs := range []bool{
		value.Priority() != fields.Priority,
		value.OverFreq() != fields.OverFreq,
		value.UnderFreq() != fields.UnderFreq,
		value.OverDroop() != fields.OverDroop,
		value.UnderDroop() != fields.UnderDroop,
		value.ResponseTime() != fields.ResponseTime,
		*value.StartTime() != *fields.StartTime,
		*value.Duration() != *fields.Duration,
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}

	wantString(t, value.String(), classString("FreqDroopType",
		fieldText(genPriorityName, genIntegerText),
		fieldText("overFreq", genDecimal),
		fieldText("underFreq", genDecimal),
		fieldText("overDroop", genDecimal),
		fieldText("underDroop", genDecimal),
		fieldText("responseTime", genDecimal),
		fieldText(genStartTimeName, genDateTime),
		fieldText(genDurationName, genDecimal),
	))
}

func TestNewFreqDroopType_PriorityLow(t *testing.T) {
	t.Parallel()

	fields := testFreqDroopTypeFields(t)
	fields.Priority = mustInteger(t, testNegative)

	_, err := NewFreqDroopType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genPriorityName)
}

// testFreqDroopGetType returns a valid FreqDroopGetType with every field set.
func testFreqDroopGetType(t *testing.T) FreqDroopGetType {
	t.Helper()

	return must[FreqDroopGetType](t)(
		NewFreqDroopGetType(testFreqDroopGetTypeFields(t)),
	)
}

// testFreqDroopGetTypeFields returns the fields of a valid FreqDroopGetType
// with every field set.
func testFreqDroopGetTypeFields(t *testing.T) FreqDroopGetTypeFields {
	t.Helper()

	return FreqDroopGetTypeFields{
		Id:           genIdentifier36(t),
		IsDefault:    true,
		IsSuperseded: true,
		FreqDroop:    testFreqDroopType(t),
		CustomData:   nil,
	}
}

func TestNewFreqDroopGetType(t *testing.T) {
	t.Parallel()

	fields := testFreqDroopGetTypeFields(t)
	value := testFreqDroopGetType(t)

	if value.Id() != fields.Id ||
		value.IsDefault() != fields.IsDefault ||
		value.IsSuperseded() != fields.IsSuperseded ||
		value.FreqDroop().String() != fields.FreqDroop.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("FreqDroopGetType",
		fieldText(genIdName, genText),
		fieldText(genIsDefaultName, genBoolText),
		fieldText(genIsSupersededName, genBoolText),
		fieldText("freqDroop", fields.FreqDroop.String()),
	))
}

// testGradientType returns a valid GradientType with every field set.
func testGradientType(t *testing.T) GradientType {
	t.Helper()

	return must[GradientType](t)(
		NewGradientType(testGradientTypeFields(t)),
	)
}

// testGradientTypeFields returns the fields of a valid GradientType with every
// field set.
func testGradientTypeFields(t *testing.T) GradientTypeFields {
	t.Helper()

	return GradientTypeFields{
		Priority:     mustInteger(t, genInteger),
		Gradient:     genDec(t),
		SoftGradient: genDec(t),
		CustomData:   nil,
	}
}

func TestNewGradientType(t *testing.T) {
	t.Parallel()

	fields := testGradientTypeFields(t)
	value := testGradientType(t)

	if value.Priority() != fields.Priority ||
		value.Gradient() != fields.Gradient ||
		value.SoftGradient() != fields.SoftGradient ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("GradientType",
		fieldText(genPriorityName, genIntegerText),
		fieldText("gradient", genDecimal),
		fieldText("softGradient", genDecimal),
	))
}

func TestNewGradientType_PriorityLow(t *testing.T) {
	t.Parallel()

	fields := testGradientTypeFields(t)
	fields.Priority = mustInteger(t, testNegative)

	_, err := NewGradientType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genPriorityName)
}

// testGradientGetType returns a valid GradientGetType with every field set.
func testGradientGetType(t *testing.T) GradientGetType {
	t.Helper()

	return must[GradientGetType](t)(
		NewGradientGetType(testGradientGetTypeFields(t)),
	)
}

// testGradientGetTypeFields returns the fields of a valid GradientGetType with
// every field set.
func testGradientGetTypeFields(t *testing.T) GradientGetTypeFields {
	t.Helper()

	return GradientGetTypeFields{
		Id:         genIdentifier36(t),
		Gradient:   testGradientType(t),
		CustomData: nil,
	}
}

func TestNewGradientGetType(t *testing.T) {
	t.Parallel()

	fields := testGradientGetTypeFields(t)
	value := testGradientGetType(t)

	if value.Id() != fields.Id ||
		value.Gradient().String() != fields.Gradient.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("GradientGetType",
		fieldText(genIdName, genText),
		fieldText("gradient", fields.Gradient.String()),
	))
}

// testLimitMaxDischargeType returns a valid LimitMaxDischargeType with every
// field set.
func testLimitMaxDischargeType(t *testing.T) LimitMaxDischargeType {
	t.Helper()

	return must[LimitMaxDischargeType](t)(
		NewLimitMaxDischargeType(testLimitMaxDischargeTypeFields(t)),
	)
}

// testLimitMaxDischargeTypeFields returns the fields of a valid
// LimitMaxDischargeType with every field set.
func testLimitMaxDischargeTypeFields(t *testing.T) LimitMaxDischargeTypeFields {
	t.Helper()

	return LimitMaxDischargeTypeFields{
		Priority:                mustInteger(t, genInteger),
		PctMaxDischargePower:    new(genDec(t)),
		StartTime:               new(genTime(t)),
		Duration:                new(genDec(t)),
		PowerMonitoringMustTrip: new(testDERCurveType(t)),
		CustomData:              nil,
	}
}

func TestNewLimitMaxDischargeType(t *testing.T) {
	t.Parallel()

	fields := testLimitMaxDischargeTypeFields(t)
	value := testLimitMaxDischargeType(t)

	if value.Priority() != fields.Priority ||
		*value.PctMaxDischargePower() != *fields.PctMaxDischargePower ||
		*value.StartTime() != *fields.StartTime ||
		*value.Duration() != *fields.Duration ||
		value.PowerMonitoringMustTrip().String() !=
			fields.PowerMonitoringMustTrip.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("LimitMaxDischargeType",
		fieldText(genPriorityName, genIntegerText),
		fieldText("pctMaxDischargePower", genDecimal),
		fieldText(genStartTimeName, genDateTime),
		fieldText(genDurationName, genDecimal),
		fieldText("powerMonitoringMustTrip",
			fields.PowerMonitoringMustTrip.String(),
		),
	))
}

func TestNewLimitMaxDischargeType_PriorityLow(t *testing.T) {
	t.Parallel()

	fields := testLimitMaxDischargeTypeFields(t)
	fields.Priority = mustInteger(t, testNegative)

	_, err := NewLimitMaxDischargeType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genPriorityName)
}

func TestNewLimitMaxDischargeType_PowerMonitoringMustTripInvalid(t *testing.T) {
	t.Parallel()

	fields := testLimitMaxDischargeTypeFields(t)
	fields.PowerMonitoringMustTrip = &DERCurveType{}

	_, err := NewLimitMaxDischargeType(fields)
	requireFieldPrefix(t, err, "powerMonitoringMustTrip.")
}

// testLimitMaxDischargeGetType returns a valid LimitMaxDischargeGetType with
// every field set.
func testLimitMaxDischargeGetType(t *testing.T) LimitMaxDischargeGetType {
	t.Helper()

	return must[LimitMaxDischargeGetType](t)(
		NewLimitMaxDischargeGetType(testLimitMaxDischargeGetTypeFields(t)),
	)
}

// testLimitMaxDischargeGetTypeFields returns the fields of a valid
// LimitMaxDischargeGetType with every field set.
func testLimitMaxDischargeGetTypeFields(
	t *testing.T,
) LimitMaxDischargeGetTypeFields {
	t.Helper()

	return LimitMaxDischargeGetTypeFields{
		Id:                genIdentifier36(t),
		IsDefault:         true,
		IsSuperseded:      true,
		LimitMaxDischarge: testLimitMaxDischargeType(t),
		CustomData:        nil,
	}
}

func TestNewLimitMaxDischargeGetType(t *testing.T) {
	t.Parallel()

	fields := testLimitMaxDischargeGetTypeFields(t)
	value := testLimitMaxDischargeGetType(t)

	if value.Id() != fields.Id ||
		value.IsDefault() != fields.IsDefault ||
		value.IsSuperseded() != fields.IsSuperseded ||
		value.LimitMaxDischarge().String() !=
			fields.LimitMaxDischarge.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("LimitMaxDischargeGetType",
		fieldText(genIdName, genText),
		fieldText(genIsDefaultName, genBoolText),
		fieldText(genIsSupersededName, genBoolText),
		fieldText("limitMaxDischarge", fields.LimitMaxDischarge.String()),
	))
}

// testOverPercent, testUnderSignedPercent and testOverPowerFactor are just
// out of the decimal ranges of the DER control settings.
const (
	testOverPercent        = "100.1"
	testUnderSignedPercent = "-100.1"
	testOverPowerFactor    = "1.01"
)

func TestDERGetTypes_NestedInvalid(t *testing.T) {
	t.Parallel()

	negative := mustInteger(t, testNegative)

	enterService := testEnterServiceGetTypeFields(t)
	enterService.EnterService.priority = negative
	_, err := NewEnterServiceGetType(enterService)
	requireFieldErrors(t, err, ErrInvalidValue, "enterService.priority")

	fixedPF := testFixedPFGetTypeFields(t)
	fixedPF.FixedPF.priority = negative
	_, err = NewFixedPFGetType(fixedPF)
	requireFieldErrors(t, err, ErrInvalidValue, "fixedPF.priority")

	freqDroop := testFreqDroopGetTypeFields(t)
	freqDroop.FreqDroop.priority = negative
	_, err = NewFreqDroopGetType(freqDroop)
	requireFieldErrors(t, err, ErrInvalidValue, "freqDroop.priority")

	gradient := testGradientGetTypeFields(t)
	gradient.Gradient.priority = negative
	_, err = NewGradientGetType(gradient)
	requireFieldErrors(t, err, ErrInvalidValue, "gradient.priority")

	limit := testLimitMaxDischargeGetTypeFields(t)
	limit.LimitMaxDischarge.priority = negative
	_, err = NewLimitMaxDischargeGetType(limit)
	requireFieldErrors(t, err, ErrInvalidValue, "limitMaxDischarge.priority")
}

func TestDERSettings_DecimalRanges(t *testing.T) {
	t.Parallel()

	fixedPF := testFixedPFTypeFields(t)
	fixedPF.Displacement = must[Decimal](t)(NewDecimal(testOverPowerFactor))
	_, err := NewFixedPFType(fixedPF)
	requireFieldErrors(t, err, ErrInvalidValue, "displacement")

	fixedVar := testFixedVarTypeFields(t)
	fixedVar.Setpoint = must[Decimal](t)(NewDecimal(testUnderSignedPercent))
	_, err = NewFixedVarType(fixedVar)
	requireFieldErrors(t, err, ErrInvalidValue, "setpoint")

	gradient := testGradientTypeFields(t)
	gradient.Gradient = must[Decimal](t)(NewDecimal(testOverPercent))
	gradient.SoftGradient = must[Decimal](t)(NewDecimal(testNegativeDecimal))
	_, err = NewGradientType(gradient)
	requireFieldErrors(t, err, ErrInvalidValue, gradientField, "softGradient")

	limit := testLimitMaxDischargeTypeFields(t)
	limit.PctMaxDischargePower = new(
		must[Decimal](t)(NewDecimal(testOverPercent)),
	)
	_, err = NewLimitMaxDischargeType(limit)
	requireFieldErrors(t, err, ErrInvalidValue, "pctMaxDischargePower")
}

func TestDERSettings_DecimalBounds(t *testing.T) {
	t.Parallel()

	fixedPF := testFixedPFTypeFields(t)
	fixedPF.Displacement = must[Decimal](t)(NewDecimal(maxPowerFactorText))
	_, err := NewFixedPFType(fixedPF)
	requireNoError(t, err)

	fixedVar := testFixedVarTypeFields(t)
	fixedVar.Setpoint = must[Decimal](t)(NewDecimal(minSignedPercentText))
	_, err = NewFixedVarType(fixedVar)
	requireNoError(t, err)

	gradient := testGradientTypeFields(t)
	gradient.Gradient = must[Decimal](t)(NewDecimal(maxPercentText))
	gradient.SoftGradient = must[Decimal](t)(NewDecimal(decimalZero))
	_, err = NewGradientType(gradient)
	requireNoError(t, err)
}

func TestNewDERCurveGetType_NotDefaultNeedsActivation(t *testing.T) {
	t.Parallel()

	fields := testDERCurveGetTypeFields(t)
	fields.IsDefault = false

	_, err := NewDERCurveGetType(fields)
	requireNoError(t, err)

	fields.Curve.startTime = nil
	fields.Curve.duration = nil

	_, err = NewDERCurveGetType(fields)
	requireFieldErrors(
		t, err, ErrEmptyValue, "curve.startTime", "curve.duration",
	)

	fields.IsDefault = true

	_, err = NewDERCurveGetType(fields)
	requireNoError(t, err)
}

func TestNewVoltageParamsType_TenMinuteMeanPair(t *testing.T) {
	t.Parallel()

	fields := testVoltageParamsTypeFields(t)
	fields.Hv10MinMeanValue = nil

	_, err := NewVoltageParamsType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, "hv10MinMeanValue")

	fields = testVoltageParamsTypeFields(t)
	fields.Hv10MinMeanTripDelay = nil

	_, err = NewVoltageParamsType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, "hv10MinMeanTripDelay")

	fields.Hv10MinMeanValue = nil

	_, err = NewVoltageParamsType(fields)
	requireNoError(t, err)
}

// gradientField is the spec name of the gradient fields of section 2.58.
const gradientField = "gradient"
