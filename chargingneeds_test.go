//go:build !functional && !integration

package ocpp21types

import "testing"

// Field names that the tests below use more than twice.
const (
	genBulkSoCName                 = "bulkSoC"
	genChargingProfilePurposeName  = "chargingProfilePurpose"
	genFullSoCName                 = "fullSoC"
	genRequestedEnergyTransferName = "requestedEnergyTransfer"
	genStackLevelName              = "stackLevel"
	genStateOfChargeName           = "stateOfCharge"
	genTargetSoCName               = "targetSoC"
)

// testACChargingParametersType returns a valid ACChargingParametersType with
// every field set.
func testACChargingParametersType(t *testing.T) ACChargingParametersType {
	t.Helper()

	return NewACChargingParametersType(testACChargingParametersTypeFields(t))
}

// testACChargingParametersTypeFields returns the fields of a valid
// ACChargingParametersType with every field set.
func testACChargingParametersTypeFields(
	t *testing.T,
) ACChargingParametersTypeFields {
	t.Helper()

	return ACChargingParametersTypeFields{
		EnergyAmount: genDec(t),
		EvMinCurrent: genDec(t),
		EvMaxCurrent: genDec(t),
		EvMaxVoltage: genDec(t),
		CustomData:   nil,
	}
}

func TestNewACChargingParametersType(t *testing.T) {
	t.Parallel()

	fields := testACChargingParametersTypeFields(t)
	value := testACChargingParametersType(t)

	if value.EnergyAmount() != fields.EnergyAmount ||
		value.EvMinCurrent() != fields.EvMinCurrent ||
		value.EvMaxCurrent() != fields.EvMaxCurrent ||
		value.EvMaxVoltage() != fields.EvMaxVoltage ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("ACChargingParametersType",
		fieldText("energyAmount", genDecimal),
		fieldText("evMinCurrent", genDecimal),
		fieldText("evMaxCurrent", genDecimal),
		fieldText("evMaxVoltage", genDecimal),
	))
}

// testDCChargingParametersType returns a valid DCChargingParametersType with
// every field set.
func testDCChargingParametersType(t *testing.T) DCChargingParametersType {
	t.Helper()

	return must[DCChargingParametersType](t)(
		NewDCChargingParametersType(testDCChargingParametersTypeFields(t)),
	)
}

// testDCChargingParametersTypeFields returns the fields of a valid
// DCChargingParametersType with every field set.
func testDCChargingParametersTypeFields(
	t *testing.T,
) DCChargingParametersTypeFields {
	t.Helper()

	return DCChargingParametersTypeFields{
		EvMaxCurrent:     genDec(t),
		EvMaxVoltage:     genDec(t),
		EvMaxPower:       new(genDec(t)),
		EvEnergyCapacity: new(genDec(t)),
		EnergyAmount:     new(genDec(t)),
		StateOfCharge:    new(mustInteger(t, genInteger)),
		FullSoC:          new(mustInteger(t, genInteger)),
		BulkSoC:          new(mustInteger(t, genInteger)),
		CustomData:       nil,
	}
}

func TestNewDCChargingParametersType(t *testing.T) {
	t.Parallel()

	fields := testDCChargingParametersTypeFields(t)
	value := testDCChargingParametersType(t)

	for _, differs := range []bool{
		value.EvMaxCurrent() != fields.EvMaxCurrent,
		value.EvMaxVoltage() != fields.EvMaxVoltage,
		*value.EvMaxPower() != *fields.EvMaxPower,
		*value.EvEnergyCapacity() != *fields.EvEnergyCapacity,
		*value.EnergyAmount() != *fields.EnergyAmount,
		*value.StateOfCharge() != *fields.StateOfCharge,
		*value.FullSoC() != *fields.FullSoC,
		*value.BulkSoC() != *fields.BulkSoC,
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}

	wantString(t, value.String(), classString("DCChargingParametersType",
		fieldText("evMaxCurrent", genDecimal),
		fieldText("evMaxVoltage", genDecimal),
		fieldText("evMaxPower", genDecimal),
		fieldText("evEnergyCapacity", genDecimal),
		fieldText("energyAmount", genDecimal),
		fieldText(genStateOfChargeName, genIntegerText),
		fieldText(genFullSoCName, genIntegerText),
		fieldText(genBulkSoCName, genIntegerText),
	))
}

func TestNewDCChargingParametersType_StateOfChargeLow(t *testing.T) {
	t.Parallel()

	fields := testDCChargingParametersTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.StateOfCharge = &bad

	_, err := NewDCChargingParametersType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genStateOfChargeName)
}

func TestNewDCChargingParametersType_StateOfChargeHigh(t *testing.T) {
	t.Parallel()

	fields := testDCChargingParametersTypeFields(t)
	bad := mustInteger(t, overPercent)
	fields.StateOfCharge = &bad

	_, err := NewDCChargingParametersType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genStateOfChargeName)
}

func TestNewDCChargingParametersType_FullSoCLow(t *testing.T) {
	t.Parallel()

	fields := testDCChargingParametersTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.FullSoC = &bad

	_, err := NewDCChargingParametersType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genFullSoCName)
}

func TestNewDCChargingParametersType_FullSoCHigh(t *testing.T) {
	t.Parallel()

	fields := testDCChargingParametersTypeFields(t)
	bad := mustInteger(t, overPercent)
	fields.FullSoC = &bad

	_, err := NewDCChargingParametersType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genFullSoCName)
}

func TestNewDCChargingParametersType_BulkSoCLow(t *testing.T) {
	t.Parallel()

	fields := testDCChargingParametersTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.BulkSoC = &bad

	_, err := NewDCChargingParametersType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genBulkSoCName)
}

func TestNewDCChargingParametersType_BulkSoCHigh(t *testing.T) {
	t.Parallel()

	fields := testDCChargingParametersTypeFields(t)
	bad := mustInteger(t, overPercent)
	fields.BulkSoC = &bad

	_, err := NewDCChargingParametersType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genBulkSoCName)
}

// testDERChargingParametersType returns a valid DERChargingParametersType with
// every field set.
func testDERChargingParametersType(t *testing.T) DERChargingParametersType {
	t.Helper()

	return must[DERChargingParametersType](t)(
		NewDERChargingParametersType(testDERChargingParametersTypeFields(t)),
	)
}

// testDERChargingParametersTypeFields returns the fields of a valid
// DERChargingParametersType with every field set.
//
//nolint:funlen // One line for each field of the class.
func testDERChargingParametersTypeFields(
	t *testing.T,
) DERChargingParametersTypeFields {
	t.Helper()

	evSupportedDERControlValue := DERControlEnumTypeWattPF
	evIslandingDetectionMethodValue := IslandingDetectionEnumTypeRoCoF

	return DERChargingParametersTypeFields{
		EvSupportedDERControl: []DERControlEnumType{
			evSupportedDERControlValue,
		},
		EvOverExcitedMaxDischargePower:  new(genDec(t)),
		EvOverExcitedPowerFactor:        new(genDec(t)),
		EvUnderExcitedMaxDischargePower: new(genDec(t)),
		EvUnderExcitedPowerFactor:       new(genDec(t)),
		MaxApparentPower:                new(genDec(t)),
		MaxChargeApparentPower:          new(genDec(t)),
		MaxChargeApparentPowerL2:        new(genDec(t)),
		MaxChargeApparentPowerL3:        new(genDec(t)),
		MaxDischargeApparentPower:       new(genDec(t)),
		MaxDischargeApparentPowerL2:     new(genDec(t)),
		MaxDischargeApparentPowerL3:     new(genDec(t)),
		MaxChargeReactivePower:          new(genDec(t)),
		MaxChargeReactivePowerL2:        new(genDec(t)),
		MaxChargeReactivePowerL3:        new(genDec(t)),
		MinChargeReactivePower:          new(genDec(t)),
		MinChargeReactivePowerL2:        new(genDec(t)),
		MinChargeReactivePowerL3:        new(genDec(t)),
		MaxDischargeReactivePower:       new(genDec(t)),
		MaxDischargeReactivePowerL2:     new(genDec(t)),
		MaxDischargeReactivePowerL3:     new(genDec(t)),
		MinDischargeReactivePower:       new(genDec(t)),
		MinDischargeReactivePowerL2:     new(genDec(t)),
		MinDischargeReactivePowerL3:     new(genDec(t)),
		NominalVoltage:                  new(genDec(t)),
		NominalVoltageOffset:            new(genDec(t)),
		MaxNominalVoltage:               new(genDec(t)),
		MinNominalVoltage:               new(genDec(t)),
		EvInverterManufacturer: new(
			must[String50](t)(NewString50(genText)),
		),
		EvInverterModel: new(
			must[String50](t)(NewString50(genText)),
		),
		EvInverterSerialNumber: new(
			must[String50](t)(NewString50(genText)),
		),
		EvInverterSwVersion: new(
			must[String50](t)(NewString50(genText)),
		),
		EvInverterHwVersion: new(
			must[String50](t)(NewString50(genText)),
		),
		EvIslandingDetectionMethod: []IslandingDetectionEnumType{
			evIslandingDetectionMethodValue,
		},
		EvIslandingTripTime:                    new(genDec(t)),
		EvMaximumLevel1DCInjection:             new(genDec(t)),
		EvDurationLevel1DCInjection:            new(genDec(t)),
		EvMaximumLevel2DCInjection:             new(genDec(t)),
		EvDurationLevel2DCInjection:            new(genDec(t)),
		EvReactiveSusceptance:                  new(genDec(t)),
		EvSessionTotalDischargeEnergyAvailable: new(genDec(t)),
		CustomData:                             nil,
	}
}

//nolint:funlen // One line for each field of the class.
func TestNewDERChargingParametersType(t *testing.T) {
	t.Parallel()

	fields := testDERChargingParametersTypeFields(t)
	value := testDERChargingParametersType(t)

	for _, differs := range []bool{
		len(value.EvSupportedDERControl()) !=
			len(fields.EvSupportedDERControl),
		*value.EvOverExcitedMaxDischargePower() !=
			*fields.EvOverExcitedMaxDischargePower,
		*value.EvOverExcitedPowerFactor() != *fields.EvOverExcitedPowerFactor,
		*value.EvUnderExcitedMaxDischargePower() !=
			*fields.EvUnderExcitedMaxDischargePower,
		*value.EvUnderExcitedPowerFactor() !=
			*fields.EvUnderExcitedPowerFactor,
		*value.MaxApparentPower() != *fields.MaxApparentPower,
		*value.MaxChargeApparentPower() != *fields.MaxChargeApparentPower,
		*value.MaxChargeApparentPowerL2() != *fields.MaxChargeApparentPowerL2,
		*value.MaxChargeApparentPowerL3() != *fields.MaxChargeApparentPowerL3,
		*value.MaxDischargeApparentPower() !=
			*fields.MaxDischargeApparentPower,
		*value.MaxDischargeApparentPowerL2() !=
			*fields.MaxDischargeApparentPowerL2,
		*value.MaxDischargeApparentPowerL3() !=
			*fields.MaxDischargeApparentPowerL3,
		*value.MaxChargeReactivePower() != *fields.MaxChargeReactivePower,
		*value.MaxChargeReactivePowerL2() != *fields.MaxChargeReactivePowerL2,
		*value.MaxChargeReactivePowerL3() != *fields.MaxChargeReactivePowerL3,
		*value.MinChargeReactivePower() != *fields.MinChargeReactivePower,
		*value.MinChargeReactivePowerL2() != *fields.MinChargeReactivePowerL2,
		*value.MinChargeReactivePowerL3() != *fields.MinChargeReactivePowerL3,
		*value.MaxDischargeReactivePower() !=
			*fields.MaxDischargeReactivePower,
		*value.MaxDischargeReactivePowerL2() !=
			*fields.MaxDischargeReactivePowerL2,
		*value.MaxDischargeReactivePowerL3() !=
			*fields.MaxDischargeReactivePowerL3,
		*value.MinDischargeReactivePower() !=
			*fields.MinDischargeReactivePower,
		*value.MinDischargeReactivePowerL2() !=
			*fields.MinDischargeReactivePowerL2,
		*value.MinDischargeReactivePowerL3() !=
			*fields.MinDischargeReactivePowerL3,
		*value.NominalVoltage() != *fields.NominalVoltage,
		*value.NominalVoltageOffset() != *fields.NominalVoltageOffset,
		*value.MaxNominalVoltage() != *fields.MaxNominalVoltage,
		*value.MinNominalVoltage() != *fields.MinNominalVoltage,
		*value.EvInverterManufacturer() != *fields.EvInverterManufacturer,
		*value.EvInverterModel() != *fields.EvInverterModel,
		*value.EvInverterSerialNumber() != *fields.EvInverterSerialNumber,
		*value.EvInverterSwVersion() != *fields.EvInverterSwVersion,
		*value.EvInverterHwVersion() != *fields.EvInverterHwVersion,
		len(value.EvIslandingDetectionMethod()) !=
			len(fields.EvIslandingDetectionMethod),
		*value.EvIslandingTripTime() != *fields.EvIslandingTripTime,
		*value.EvMaximumLevel1DCInjection() !=
			*fields.EvMaximumLevel1DCInjection,
		*value.EvDurationLevel1DCInjection() !=
			*fields.EvDurationLevel1DCInjection,
		*value.EvMaximumLevel2DCInjection() !=
			*fields.EvMaximumLevel2DCInjection,
		*value.EvDurationLevel2DCInjection() !=
			*fields.EvDurationLevel2DCInjection,
		*value.EvReactiveSusceptance() != *fields.EvReactiveSusceptance,
		*value.EvSessionTotalDischargeEnergyAvailable() !=
			*fields.EvSessionTotalDischargeEnergyAvailable,
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}
}

func TestNewDERChargingParametersType_String(t *testing.T) {
	t.Parallel()

	value := testDERChargingParametersType(t)

	wantString(t, value.String(), classString("DERChargingParametersType",
		fieldText("evSupportedDERControl", genOneItem),
		fieldText("evOverExcitedMaxDischargePower", genDecimal),
		fieldText("evOverExcitedPowerFactor", genDecimal),
		fieldText("evUnderExcitedMaxDischargePower", genDecimal),
		fieldText("evUnderExcitedPowerFactor", genDecimal),
		fieldText("maxApparentPower", genDecimal),
		fieldText("maxChargeApparentPower", genDecimal),
		fieldText("maxChargeApparentPower_L2", genDecimal),
		fieldText("maxChargeApparentPower_L3", genDecimal),
		fieldText("maxDischargeApparentPower", genDecimal),
		fieldText("maxDischargeApparentPower_L2", genDecimal),
		fieldText("maxDischargeApparentPower_L3", genDecimal),
		fieldText("maxChargeReactivePower", genDecimal),
		fieldText("maxChargeReactivePower_L2", genDecimal),
		fieldText("maxChargeReactivePower_L3", genDecimal),
		fieldText("minChargeReactivePower", genDecimal),
		fieldText("minChargeReactivePower_L2", genDecimal),
		fieldText("minChargeReactivePower_L3", genDecimal),
		fieldText("maxDischargeReactivePower", genDecimal),
		fieldText("maxDischargeReactivePower_L2", genDecimal),
		fieldText("maxDischargeReactivePower_L3", genDecimal),
		fieldText("minDischargeReactivePower", genDecimal),
		fieldText("minDischargeReactivePower_L2", genDecimal),
		fieldText("minDischargeReactivePower_L3", genDecimal),
		fieldText("nominalVoltage", genDecimal),
		fieldText("nominalVoltageOffset", genDecimal),
		fieldText("maxNominalVoltage", genDecimal),
		fieldText("minNominalVoltage", genDecimal),
		fieldText("evInverterManufacturer", genText),
		fieldText("evInverterModel", genText),
		fieldText("evInverterSerialNumber", genText),
		fieldText("evInverterSwVersion", genText),
		fieldText("evInverterHwVersion", genText),
		fieldText("evIslandingDetectionMethod", genOneItem),
		fieldText("evIslandingTripTime", genDecimal),
		fieldText("evMaximumLevel1DCInjection", genDecimal),
		fieldText("evDurationLevel1DCInjection", genDecimal),
		fieldText("evMaximumLevel2DCInjection", genDecimal),
		fieldText("evDurationLevel2DCInjection", genDecimal),
		fieldText("evReactiveSusceptance", genDecimal),
		fieldText("evSessionTotalDischargeEnergyAvailable", genDecimal),
	))
}

func TestNewDERChargingParametersType_EvSupportedDERControlItem(t *testing.T) {
	t.Parallel()

	fields := testDERChargingParametersTypeFields(t)
	fields.EvSupportedDERControl = append(
		fields.EvSupportedDERControl, testUnknownValue,
	)

	_, err := NewDERChargingParametersType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "evSupportedDERControl[1]")
}

func TestNewDERChargingParametersType_EvIslandingDetectionMethodItem(
	t *testing.T,
) {
	t.Parallel()

	fields := testDERChargingParametersTypeFields(t)
	fields.EvIslandingDetectionMethod = append(
		fields.EvIslandingDetectionMethod, testUnknownValue,
	)

	_, err := NewDERChargingParametersType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "evIslandingDetectionMethod[1]")
}

func TestNewDERChargingParametersType_NegativeDecimal(t *testing.T) {
	t.Parallel()

	fields := testDERChargingParametersTypeFields(t)
	fields.EvOverExcitedMaxDischargePower = new(
		must[Decimal](t)(NewDecimal(testNegativeDecimal)),
	)

	_, err := NewDERChargingParametersType(fields)
	requireFieldErrors(
		t, err, ErrInvalidValue, "evOverExcitedMaxDischargePower",
	)
}

// testV2XChargingParametersType returns a valid V2XChargingParametersType with
// every field set.
func testV2XChargingParametersType(t *testing.T) V2XChargingParametersType {
	t.Helper()

	return must[V2XChargingParametersType](t)(
		NewV2XChargingParametersType(testV2XChargingParametersTypeFields(t)),
	)
}

// testV2XChargingParametersTypeFields returns the fields of a valid
// V2XChargingParametersType with every field set.
func testV2XChargingParametersTypeFields(
	t *testing.T,
) V2XChargingParametersTypeFields {
	t.Helper()

	return V2XChargingParametersTypeFields{
		MinChargePower:        new(genDec(t)),
		MinChargePowerL2:      new(genDec(t)),
		MinChargePowerL3:      new(genDec(t)),
		MaxChargePower:        new(genDec(t)),
		MaxChargePowerL2:      new(genDec(t)),
		MaxChargePowerL3:      new(genDec(t)),
		MinDischargePower:     new(genDec(t)),
		MinDischargePowerL2:   new(genDec(t)),
		MinDischargePowerL3:   new(genDec(t)),
		MaxDischargePower:     new(genDec(t)),
		MaxDischargePowerL2:   new(genDec(t)),
		MaxDischargePowerL3:   new(genDec(t)),
		MinChargeCurrent:      new(genDec(t)),
		MaxChargeCurrent:      new(genDec(t)),
		MinDischargeCurrent:   new(genDec(t)),
		MaxDischargeCurrent:   new(genDec(t)),
		MinVoltage:            new(genDec(t)),
		MaxVoltage:            new(genDec(t)),
		EvTargetEnergyRequest: new(genDec(t)),
		EvMinEnergyRequest:    new(genDec(t)),
		EvMaxEnergyRequest:    new(genDec(t)),
		EvMinV2XEnergyRequest: new(genDec(t)),
		EvMaxV2XEnergyRequest: new(genDec(t)),
		TargetSoC:             new(mustInteger(t, genInteger)),
		CustomData:            nil,
	}
}

func TestNewV2XChargingParametersType(t *testing.T) {
	t.Parallel()

	fields := testV2XChargingParametersTypeFields(t)
	value := testV2XChargingParametersType(t)

	for _, differs := range []bool{
		*value.MinChargePower() != *fields.MinChargePower,
		*value.MinChargePowerL2() != *fields.MinChargePowerL2,
		*value.MinChargePowerL3() != *fields.MinChargePowerL3,
		*value.MaxChargePower() != *fields.MaxChargePower,
		*value.MaxChargePowerL2() != *fields.MaxChargePowerL2,
		*value.MaxChargePowerL3() != *fields.MaxChargePowerL3,
		*value.MinDischargePower() != *fields.MinDischargePower,
		*value.MinDischargePowerL2() != *fields.MinDischargePowerL2,
		*value.MinDischargePowerL3() != *fields.MinDischargePowerL3,
		*value.MaxDischargePower() != *fields.MaxDischargePower,
		*value.MaxDischargePowerL2() != *fields.MaxDischargePowerL2,
		*value.MaxDischargePowerL3() != *fields.MaxDischargePowerL3,
		*value.MinChargeCurrent() != *fields.MinChargeCurrent,
		*value.MaxChargeCurrent() != *fields.MaxChargeCurrent,
		*value.MinDischargeCurrent() != *fields.MinDischargeCurrent,
		*value.MaxDischargeCurrent() != *fields.MaxDischargeCurrent,
		*value.MinVoltage() != *fields.MinVoltage,
		*value.MaxVoltage() != *fields.MaxVoltage,
		*value.EvTargetEnergyRequest() != *fields.EvTargetEnergyRequest,
		*value.EvMinEnergyRequest() != *fields.EvMinEnergyRequest,
		*value.EvMaxEnergyRequest() != *fields.EvMaxEnergyRequest,
		*value.EvMinV2XEnergyRequest() != *fields.EvMinV2XEnergyRequest,
		*value.EvMaxV2XEnergyRequest() != *fields.EvMaxV2XEnergyRequest,
		*value.TargetSoC() != *fields.TargetSoC,
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}
}

func TestNewV2XChargingParametersType_String(t *testing.T) {
	t.Parallel()

	value := testV2XChargingParametersType(t)

	wantString(t, value.String(), classString("V2XChargingParametersType",
		fieldText("minChargePower", genDecimal),
		fieldText("minChargePower_L2", genDecimal),
		fieldText("minChargePower_L3", genDecimal),
		fieldText("maxChargePower", genDecimal),
		fieldText("maxChargePower_L2", genDecimal),
		fieldText("maxChargePower_L3", genDecimal),
		fieldText("minDischargePower", genDecimal),
		fieldText("minDischargePower_L2", genDecimal),
		fieldText("minDischargePower_L3", genDecimal),
		fieldText("maxDischargePower", genDecimal),
		fieldText("maxDischargePower_L2", genDecimal),
		fieldText("maxDischargePower_L3", genDecimal),
		fieldText("minChargeCurrent", genDecimal),
		fieldText("maxChargeCurrent", genDecimal),
		fieldText("minDischargeCurrent", genDecimal),
		fieldText("maxDischargeCurrent", genDecimal),
		fieldText("minVoltage", genDecimal),
		fieldText("maxVoltage", genDecimal),
		fieldText("evTargetEnergyRequest", genDecimal),
		fieldText("evMinEnergyRequest", genDecimal),
		fieldText("evMaxEnergyRequest", genDecimal),
		fieldText("evMinV2XEnergyRequest", genDecimal),
		fieldText("evMaxV2XEnergyRequest", genDecimal),
		fieldText(genTargetSoCName, genIntegerText),
	))
}

func TestNewV2XChargingParametersType_TargetSoCLow(t *testing.T) {
	t.Parallel()

	fields := testV2XChargingParametersTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.TargetSoC = &bad

	_, err := NewV2XChargingParametersType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genTargetSoCName)
}

func TestNewV2XChargingParametersType_TargetSoCHigh(t *testing.T) {
	t.Parallel()

	fields := testV2XChargingParametersTypeFields(t)
	bad := mustInteger(t, overPercent)
	fields.TargetSoC = &bad

	_, err := NewV2XChargingParametersType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genTargetSoCName)
}

func TestNewV2XChargingParametersType_NegativeDecimal(t *testing.T) {
	t.Parallel()

	fields := testV2XChargingParametersTypeFields(t)
	fields.MinChargePower = new(
		must[Decimal](t)(NewDecimal(testNegativeDecimal)),
	)

	_, err := NewV2XChargingParametersType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "minChargePower")
}

func TestNewV2XChargingParametersType_NegativeEnergyRequest(t *testing.T) {
	t.Parallel()

	fields := testV2XChargingParametersTypeFields(t)
	fields.EvMinEnergyRequest = new(
		must[Decimal](t)(NewDecimal(testNegativeDecimal)),
	)

	_, err := NewV2XChargingParametersType(fields)
	if err != nil {
		t.Errorf(errUnexpectedFmt, err)
	}
}

// testChargingNeedsType returns a valid ChargingNeedsType with every field
// set.
func testChargingNeedsType(t *testing.T) ChargingNeedsType {
	t.Helper()

	return must[ChargingNeedsType](t)(
		NewChargingNeedsType(testChargingNeedsTypeFields(t)),
	)
}

// testChargingNeedsTypeFields returns the fields of a valid ChargingNeedsType
// with every field set.
func testChargingNeedsTypeFields(t *testing.T) ChargingNeedsTypeFields {
	t.Helper()

	availableEnergyTransferValue := EnergyTransferModeEnumTypeDC

	return ChargingNeedsTypeFields{
		RequestedEnergyTransfer: EnergyTransferModeEnumTypeDC,
		AvailableEnergyTransfer: []EnergyTransferModeEnumType{
			availableEnergyTransferValue,
		},
		ControlMode:           new(ControlModeEnumTypeDynamicControl),
		MobilityNeedsMode:     new(MobilityNeedsModeEnumTypeEVCC),
		DepartureTime:         new(genTime(t)),
		V2xChargingParameters: new(testV2XChargingParametersType(t)),
		DcChargingParameters:  new(testDCChargingParametersType(t)),
		AcChargingParameters:  new(testACChargingParametersType(t)),
		EvEnergyOffer:         new(testEVEnergyOfferType(t)),
		DerChargingParameters: new(testDERChargingParametersType(t)),
		CustomData:            nil,
	}
}

func TestNewChargingNeedsType(t *testing.T) {
	t.Parallel()

	fields := testChargingNeedsTypeFields(t)
	value := testChargingNeedsType(t)

	for _, differs := range []bool{
		value.RequestedEnergyTransfer() != fields.RequestedEnergyTransfer,
		len(value.AvailableEnergyTransfer()) !=
			len(fields.AvailableEnergyTransfer),
		*value.ControlMode() != *fields.ControlMode,
		*value.MobilityNeedsMode() != *fields.MobilityNeedsMode,
		*value.DepartureTime() != *fields.DepartureTime,
		value.V2xChargingParameters().String() !=
			fields.V2xChargingParameters.String(),
		value.DcChargingParameters().String() !=
			fields.DcChargingParameters.String(),
		value.AcChargingParameters().String() !=
			fields.AcChargingParameters.String(),
		value.EvEnergyOffer().String() != fields.EvEnergyOffer.String(),
		value.DerChargingParameters().String() !=
			fields.DerChargingParameters.String(),
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}

	wantString(t, value.String(), classString("ChargingNeedsType",
		fieldText(genRequestedEnergyTransferName,
			EnergyTransferModeEnumTypeDC.String(),
		),
		fieldText("availableEnergyTransfer", genOneItem),
		fieldText("controlMode", ControlModeEnumTypeDynamicControl.String()),
		fieldText("mobilityNeedsMode", MobilityNeedsModeEnumTypeEVCC.String()),
		fieldText("departureTime", genDateTime),
		fieldText("v2xChargingParameters",
			fields.V2xChargingParameters.String(),
		),
		fieldText("dcChargingParameters", fields.DcChargingParameters.String()),
		fieldText("acChargingParameters", fields.AcChargingParameters.String()),
		fieldText("evEnergyOffer", fields.EvEnergyOffer.String()),
		fieldText("derChargingParameters",
			fields.DerChargingParameters.String(),
		),
	))
}

func TestNewChargingNeedsType_RequestedEnergyTransferEmpty(t *testing.T) {
	t.Parallel()

	fields := testChargingNeedsTypeFields(t)
	fields.RequestedEnergyTransfer = ""

	_, err := NewChargingNeedsType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genRequestedEnergyTransferName)
}

func TestNewChargingNeedsType_RequestedEnergyTransferInvalid(t *testing.T) {
	t.Parallel()

	fields := testChargingNeedsTypeFields(t)
	fields.RequestedEnergyTransfer = testUnknownValue

	_, err := NewChargingNeedsType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genRequestedEnergyTransferName)
}

func TestNewChargingNeedsType_AvailableEnergyTransferItem(t *testing.T) {
	t.Parallel()

	fields := testChargingNeedsTypeFields(t)
	fields.AvailableEnergyTransfer = append(
		fields.AvailableEnergyTransfer, testUnknownValue,
	)

	_, err := NewChargingNeedsType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "availableEnergyTransfer[1]")
}

func TestNewChargingNeedsType_ControlModeInvalid(t *testing.T) {
	t.Parallel()

	fields := testChargingNeedsTypeFields(t)
	bad := ControlModeEnumType(testUnknownValue)
	fields.ControlMode = &bad

	_, err := NewChargingNeedsType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "controlMode")
}

func TestNewChargingNeedsType_MobilityNeedsModeInvalid(t *testing.T) {
	t.Parallel()

	fields := testChargingNeedsTypeFields(t)
	bad := MobilityNeedsModeEnumType(testUnknownValue)
	fields.MobilityNeedsMode = &bad

	_, err := NewChargingNeedsType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "mobilityNeedsMode")
}

func TestNewChargingNeedsType_EvEnergyOfferInvalid(t *testing.T) {
	t.Parallel()

	fields := testChargingNeedsTypeFields(t)
	fields.EvEnergyOffer = &EVEnergyOfferType{}

	_, err := NewChargingNeedsType(fields)
	requireFieldPrefix(t, err, "evEnergyOffer.")
}

// testChargingLimitType returns a valid ChargingLimitType with every field
// set.
func testChargingLimitType(t *testing.T) ChargingLimitType {
	t.Helper()

	return NewChargingLimitType(testChargingLimitTypeFields(t))
}

// testChargingLimitTypeFields returns the fields of a valid ChargingLimitType
// with every field set.
func testChargingLimitTypeFields(t *testing.T) ChargingLimitTypeFields {
	t.Helper()

	return ChargingLimitTypeFields{
		ChargingLimitSource: must[String20](t)(NewString20(genText)),
		IsLocalGeneration:   new(true),
		IsGridCritical:      new(true),
		CustomData:          nil,
	}
}

func TestNewChargingLimitType(t *testing.T) {
	t.Parallel()

	fields := testChargingLimitTypeFields(t)
	value := testChargingLimitType(t)

	if value.ChargingLimitSource() != fields.ChargingLimitSource ||
		*value.IsLocalGeneration() != *fields.IsLocalGeneration ||
		*value.IsGridCritical() != *fields.IsGridCritical ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("ChargingLimitType",
		fieldText("chargingLimitSource", genText),
		fieldText("isLocalGeneration", genBoolText),
		fieldText("isGridCritical", genBoolText),
	))
}

// testChargingProfileCriterionType returns a valid
// ChargingProfileCriterionType with every field set.
func testChargingProfileCriterionType(
	t *testing.T,
) ChargingProfileCriterionType {
	t.Helper()

	return must[ChargingProfileCriterionType](t)(
		NewChargingProfileCriterionType(
			testChargingProfileCriterionTypeFields(t),
		),
	)
}

// testChargingProfileCriterionTypeFields returns the fields of a valid
// ChargingProfileCriterionType with every field set.
func testChargingProfileCriterionTypeFields(
	t *testing.T,
) ChargingProfileCriterionTypeFields {
	t.Helper()

	chargingProfileIdValue := mustInteger(t, genInteger)
	chargingLimitSourceValue := must[String20](t)(NewString20(genText))

	return ChargingProfileCriterionTypeFields{
		ChargingProfilePurpose: new(ChargingProfilePurposeEnumTypeTxProfile),
		StackLevel:             new(mustInteger(t, genInteger)),
		ChargingProfileId:      []Integer{chargingProfileIdValue},
		ChargingLimitSource:    []String20{chargingLimitSourceValue},
		CustomData:             nil,
	}
}

func TestNewChargingProfileCriterionType(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileCriterionTypeFields(t)
	value := testChargingProfileCriterionType(t)

	if *value.ChargingProfilePurpose() != *fields.ChargingProfilePurpose ||
		*value.StackLevel() != *fields.StackLevel ||
		len(value.ChargingProfileId()) != len(fields.ChargingProfileId) ||
		len(value.ChargingLimitSource()) != len(fields.ChargingLimitSource) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("ChargingProfileCriterionType",
		fieldText(genChargingProfilePurposeName,
			ChargingProfilePurposeEnumTypeTxProfile.String(),
		),
		fieldText(genStackLevelName, genIntegerText),
		fieldText("chargingProfileId", genOneItem),
		fieldText("chargingLimitSource", genOneItem),
	))
}

func TestNewChargingProfileCriterionType_ChargingProfilePurposeInvalid(
	t *testing.T,
) {
	t.Parallel()

	fields := testChargingProfileCriterionTypeFields(t)
	bad := ChargingProfilePurposeEnumType(testUnknownValue)
	fields.ChargingProfilePurpose = &bad

	_, err := NewChargingProfileCriterionType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genChargingProfilePurposeName)
}

func TestNewChargingProfileCriterionType_StackLevelLow(t *testing.T) {
	t.Parallel()

	fields := testChargingProfileCriterionTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.StackLevel = &bad

	_, err := NewChargingProfileCriterionType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genStackLevelName)
}

func TestNewChargingProfileCriterionType_ChargingLimitSourceTooMany(
	t *testing.T,
) {
	t.Parallel()

	fields := testChargingProfileCriterionTypeFields(t)
	fields.ChargingLimitSource = tooMany(
		fields.ChargingLimitSource, chargingLimitSourceMax,
	)

	_, err := NewChargingProfileCriterionType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, chargingLimitSourceField)
}

// testClearChargingProfileType returns a valid ClearChargingProfileType with
// every field set.
func testClearChargingProfileType(t *testing.T) ClearChargingProfileType {
	t.Helper()

	return must[ClearChargingProfileType](t)(
		NewClearChargingProfileType(testClearChargingProfileTypeFields(t)),
	)
}

// testClearChargingProfileTypeFields returns the fields of a valid
// ClearChargingProfileType with every field set.
func testClearChargingProfileTypeFields(
	t *testing.T,
) ClearChargingProfileTypeFields {
	t.Helper()

	return ClearChargingProfileTypeFields{
		EvseId:                 new(mustInteger(t, genInteger)),
		ChargingProfilePurpose: new(ChargingProfilePurposeEnumTypeTxProfile),
		StackLevel:             new(mustInteger(t, genInteger)),
		CustomData:             nil,
	}
}

func TestNewClearChargingProfileType(t *testing.T) {
	t.Parallel()

	fields := testClearChargingProfileTypeFields(t)
	value := testClearChargingProfileType(t)

	if *value.EvseId() != *fields.EvseId ||
		*value.ChargingProfilePurpose() != *fields.ChargingProfilePurpose ||
		*value.StackLevel() != *fields.StackLevel ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("ClearChargingProfileType",
		fieldText("evseId", genIntegerText),
		fieldText(genChargingProfilePurposeName,
			ChargingProfilePurposeEnumTypeTxProfile.String(),
		),
		fieldText(genStackLevelName, genIntegerText),
	))
}

func TestNewClearChargingProfileType_EvseIdLow(t *testing.T) {
	t.Parallel()

	fields := testClearChargingProfileTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.EvseId = &bad

	_, err := NewClearChargingProfileType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "evseId")
}

func TestNewClearChargingProfileType_ChargingProfilePurposeInvalid(
	t *testing.T,
) {
	t.Parallel()

	fields := testClearChargingProfileTypeFields(t)
	bad := ChargingProfilePurposeEnumType(testUnknownValue)
	fields.ChargingProfilePurpose = &bad

	_, err := NewClearChargingProfileType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genChargingProfilePurposeName)
}

func TestNewClearChargingProfileType_StackLevelLow(t *testing.T) {
	t.Parallel()

	fields := testClearChargingProfileTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.StackLevel = &bad

	_, err := NewClearChargingProfileType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genStackLevelName)
}
