//go:build !functional && !integration

package ocpp21types

import "testing"

const (
	// testVoltage is a sampled voltage.
	testVoltage = "230.1"
	// testMultiplier is a multiplier of a unit of measure.
	testMultiplier = 3
	// testTransactionId is the id of a transaction.
	testTransactionId = "TX-0001"
	// overPercent is one more than the largest percentage.
	overPercent = maxPercent + 1
	// testMaxTime is a maxTime of the tests, in seconds.
	testMaxTime = 3600
)

func TestNewUnitOfMeasureType(t *testing.T) {
	t.Parallel()

	unit := must[String20](t)(NewString20("W"))
	multiplier := mustInteger(t, testMultiplier)
	measure := NewUnitOfMeasureType(UnitOfMeasureTypeFields{
		Unit:       &unit,
		Multiplier: &multiplier,
		CustomData: nil,
	})

	if *measure.Unit() != unit || *measure.Multiplier() != multiplier ||
		measure.CustomData() != nil {
		t.Errorf(errAccessorsFmt, measure)
	}

	wantString(t, measure.String(), "UnitOfMeasureType{unit: W, multiplier: 3}")
}

func TestNewSignedMeterValueType(t *testing.T) {
	t.Parallel()

	data := must[String32768](t)(NewString32768("c2lnbmVk"))
	method := must[String50](t)(
		NewString50(SigningMethodEnumStringTypeECDSAsecp256r1SHA256),
	)
	encoding := must[String50](t)(NewString50("OCMF"))
	key := must[String2500](t)(NewString2500("a2V5"))

	signed := NewSignedMeterValueType(SignedMeterValueTypeFields{
		SignedMeterData: data,
		SigningMethod:   &method,
		EncodingMethod:  encoding,
		PublicKey:       &key,
		CustomData:      nil,
	})
	if signed.SignedMeterData() != data ||
		*signed.SigningMethod() != method ||
		signed.EncodingMethod() != encoding ||
		*signed.PublicKey() != key || signed.CustomData() != nil {
		t.Errorf(errAccessorsFmt, signed)
	}

	wantString(t, signed.String(),
		"SignedMeterValueType{signedMeterData: [8 bytes], "+
			"signingMethod: ECDSA-secp256r1-SHA256, encodingMethod: OCMF, "+
			"publicKey: [4 bytes]}")

	wantString(t, NewSignedMeterValueType(SignedMeterValueTypeFields{
		SignedMeterData: data,
		SigningMethod:   nil,
		EncodingMethod:  encoding,
		PublicKey:       nil,
		CustomData:      nil,
	}).String(),
		"SignedMeterValueType{signedMeterData: [8 bytes], "+
			"encodingMethod: OCMF}")
}

// sampleFields returns the fields of a SampledValueType with the value
// testVoltage and no optional field.
func sampleFields(t *testing.T) SampledValueTypeFields {
	t.Helper()

	return SampledValueTypeFields{
		Value:            must[Decimal](t)(NewDecimal(testVoltage)),
		Measurand:        nil,
		Context:          nil,
		Phase:            nil,
		Location:         nil,
		SignedMeterValue: nil,
		UnitOfMeasure:    nil,
		CustomData:       nil,
	}
}

func TestNewSampledValueType(t *testing.T) {
	t.Parallel()

	context := ReadingContextEnumTypeSamplePeriodic
	measurand := MeasurandEnumTypeVoltage
	phase := PhaseEnumTypeL1N
	location := LocationEnumTypeOutlet
	signed := NewSignedMeterValueType(SignedMeterValueTypeFields{
		SignedMeterData: String32768{},
		SigningMethod:   nil,
		EncodingMethod:  String50{},
		PublicKey:       nil,
		CustomData:      nil,
	})
	measure := NewUnitOfMeasureType(UnitOfMeasureTypeFields{
		Unit: nil, Multiplier: nil, CustomData: nil,
	})

	fields := sampleFields(t)
	fields.Measurand = &measurand
	fields.Context = &context
	fields.Phase = &phase
	fields.Location = &location
	fields.SignedMeterValue = &signed
	fields.UnitOfMeasure = &measure

	sample := must[SampledValueType](t)(NewSampledValueType(fields))
	if sample.Value().String() != testVoltage ||
		*sample.Context() != context || *sample.Measurand() != measurand ||
		*sample.Phase() != phase || *sample.Location() != location ||
		sample.SignedMeterValue() == nil || sample.UnitOfMeasure() == nil ||
		sample.CustomData() != nil {
		t.Errorf(errAccessorsFmt, sample)
	}

	wantString(t, sample.String(),
		"SampledValueType{value: 230.1, measurand: Voltage, "+
			"context: Sample.Periodic, phase: L1-N, location: Outlet, "+
			"signedMeterValue: SignedMeterValueType{signedMeterData: "+
			"[0 bytes], encodingMethod: }, unitOfMeasure: UnitOfMeasureType{}}")
}

func TestNewSampledValueType_Enumerations(t *testing.T) {
	t.Parallel()

	context := ReadingContextEnumType(testUnknownValue)
	measurand := MeasurandEnumType(testUnknownValue)
	phase := PhaseEnumType(testUnknownValue)
	location := LocationEnumType(testUnknownValue)
	fields := sampleFields(t)
	fields.Measurand = &measurand
	fields.Context = &context
	fields.Phase = &phase
	fields.Location = &location

	_, err := NewSampledValueType(fields)
	requireFieldErrors(t, err, ErrInvalidValue,
		"measurand", "context", "phase", "location")
}

func TestNewMeterValueType(t *testing.T) {
	t.Parallel()

	sample := must[SampledValueType](t)(
		NewSampledValueType(sampleFields(t)),
	)
	samples := []SampledValueType{sample}
	timestamp := must[DateTime](t)(NewDateTime(testTimestamp))

	meterValue := must[MeterValueType](t)(NewMeterValueType(
		MeterValueTypeFields{
			Timestamp:    timestamp,
			SampledValue: samples,
			CustomData:   nil,
		},
	))

	samples[firstIndex] = SampledValueType{}
	returned := meterValue.SampledValue()
	returned[firstIndex] = SampledValueType{}

	if meterValue.Timestamp().String() != testTimestamp ||
		meterValue.SampledValue()[firstIndex].String() != sample.String() ||
		meterValue.CustomData() != nil {
		t.Errorf(errAccessorsFmt, meterValue)
	}

	wantString(t, meterValue.String(),
		"MeterValueType{timestamp: 2024-01-15T10:30:00Z, "+
			"sampledValue: [1 item]}")
}

func TestNewMeterValueType_SampledValue(t *testing.T) {
	t.Parallel()

	_, err := NewMeterValueType(MeterValueTypeFields{
		Timestamp:    DateTime{},
		SampledValue: nil,
		CustomData:   nil,
	})
	requireValidationError(t, err, ValidationError{
		Field:   sampledValueField,
		Type:    "SampledValueType",
		Value:   "",
		Rule:    sampledValueRule,
		Section: "Datatypes 2.68",
		Err:     ErrEmptyValue,
	})

	phase := PhaseEnumType("")
	fields := sampleFields(t)
	fields.Phase = &phase
	invalid := SampledValueType{
		value:            fields.Value,
		context:          nil,
		measurand:        nil,
		phase:            &phase,
		location:         nil,
		signedMeterValue: nil,
		unitOfMeasure:    nil,
		customData:       nil,
	}

	_, err = NewMeterValueType(MeterValueTypeFields{
		Timestamp:    DateTime{},
		SampledValue: []SampledValueType{invalid},
		CustomData:   nil,
	})
	requireFieldErrors(t, err, ErrEmptyValue, "sampledValue[0].phase")
}

func TestNewTransactionType(t *testing.T) {
	t.Parallel()

	state := ChargingStateEnumTypeCharging
	reason := ReasonEnumTypeLocal
	spent := mustInteger(t, testMultiplier)
	remote := mustInteger(t, oneItem)
	transaction := must[TransactionType](t)(NewTransactionType(
		TransactionTypeFields{
			TransactionId: must[IdentifierString36](t)(
				NewIdentifierString36(testTransactionId),
			),
			ChargingState:     &state,
			TimeSpentCharging: &spent,
			StoppedReason:     &reason,
			RemoteStartId:     &remote,
			OperationMode:     nil,
			TariffId:          nil,
			TransactionLimit:  nil,
			CustomData:        nil,
		},
	))

	if transaction.TransactionId().Value() != testTransactionId ||
		*transaction.ChargingState() != state ||
		*transaction.TimeSpentCharging() != spent ||
		*transaction.StoppedReason() != reason ||
		*transaction.RemoteStartId() != remote ||
		transaction.OperationMode() != nil ||
		transaction.TariffId() != nil ||
		transaction.TransactionLimit() != nil ||
		transaction.CustomData() != nil {
		t.Errorf(errAccessorsFmt, transaction)
	}

	wantString(t, transaction.String(),
		"TransactionType{transactionId: TX-0001, chargingState: Charging, "+
			"timeSpentCharging: 3, stoppedReason: Local, remoteStartId: 1}")
}

// transactionFields returns the fields of a TransactionType with only
// transactionId set.
func transactionFields(t *testing.T) TransactionTypeFields {
	t.Helper()

	return TransactionTypeFields{
		TransactionId: must[IdentifierString36](t)(
			NewIdentifierString36(testTransactionId),
		),
		ChargingState:     nil,
		TimeSpentCharging: nil,
		StoppedReason:     nil,
		RemoteStartId:     nil,
		OperationMode:     nil,
		TariffId:          nil,
		TransactionLimit:  nil,
		CustomData:        nil,
	}
}

func TestNewTransactionType_Version21Fields(t *testing.T) {
	t.Parallel()

	mode := OperationModeEnumTypeChargingOnly
	tariff := must[String60](t)(NewString60("TARIFF-1"))
	soc := mustInteger(t, maxPercent)
	limit := must[TransactionLimitType](t)(NewTransactionLimitType(
		TransactionLimitTypeFields{
			MaxCost:    nil,
			MaxEnergy:  nil,
			MaxTime:    nil,
			MaxSoC:     &soc,
			CustomData: nil,
		},
	))

	fields := transactionFields(t)
	fields.OperationMode = &mode
	fields.TariffId = &tariff
	fields.TransactionLimit = &limit

	transaction := must[TransactionType](t)(NewTransactionType(fields))
	if *transaction.OperationMode() != mode ||
		*transaction.TariffId() != tariff ||
		transaction.TransactionLimit().String() != limit.String() {
		t.Errorf(errAccessorsFmt, transaction)
	}

	wantString(t, transaction.String(),
		"TransactionType{transactionId: TX-0001, "+
			"operationMode: ChargingOnly, tariffId: TARIFF-1, "+
			"transactionLimit: TransactionLimitType{maxSoC: 100}}")
}

func TestNewTransactionType_Invalid(t *testing.T) {
	t.Parallel()

	badState := ChargingStateEnumType(testUnknownValue)
	badReason := ReasonEnumType(testUnknownValue)
	badMode := OperationModeEnumType(testUnknownValue)
	soc := mustInteger(t, overPercent)

	fields := transactionFields(t)
	fields.ChargingState = &badState
	fields.StoppedReason = &badReason
	fields.OperationMode = &badMode
	fields.TransactionLimit = &TransactionLimitType{
		maxCost:    nil,
		maxEnergy:  nil,
		maxTime:    nil,
		maxSoC:     &soc,
		customData: nil,
	}

	_, err := NewTransactionType(fields)
	requireFieldErrors(t, err, ErrInvalidValue,
		"chargingState", "stoppedReason", "operationMode",
		"transactionLimit.maxSoC")
}

func TestNewTransactionLimitType(t *testing.T) {
	t.Parallel()

	cost := must[Decimal](t)(NewDecimal("12.50"))
	energy := must[Decimal](t)(NewDecimal("20000"))
	duration := mustInteger(t, testMaxTime)
	soc := mustInteger(t, minNonNegative)

	limit := must[TransactionLimitType](t)(NewTransactionLimitType(
		TransactionLimitTypeFields{
			MaxCost:    &cost,
			MaxEnergy:  &energy,
			MaxTime:    &duration,
			MaxSoC:     &soc,
			CustomData: nil,
		},
	))
	if *limit.MaxCost() != cost || *limit.MaxEnergy() != energy ||
		*limit.MaxTime() != duration || *limit.MaxSoC() != soc ||
		limit.CustomData() != nil {
		t.Errorf(errAccessorsFmt, limit)
	}

	wantString(t, limit.String(),
		"TransactionLimitType{maxCost: 12.5, maxEnergy: 20000, "+
			"maxTime: 3600, maxSoC: 0}")
	wantString(t, TransactionLimitType{}.String(), "TransactionLimitType{}")

	soc = mustInteger(t, testNegative)
	_, err := NewTransactionLimitType(TransactionLimitTypeFields{
		MaxCost:    nil,
		MaxEnergy:  nil,
		MaxTime:    nil,
		MaxSoC:     &soc,
		CustomData: nil,
	})
	requireValidationError(t, err, ValidationError{
		Field:   "maxSoC",
		Type:    "integer, 0 <= val <= 100",
		Value:   "-1",
		Rule:    "0 <= val <= 100",
		Section: "Datatypes 2.110",
		Err:     ErrInvalidValue,
	})
}
