//go:build !functional && !integration

package ocpp21types

import "testing"

const (
	// testInterval is an interval of the tests, in seconds.
	testInterval = 60
	// testMonitorId is a variableMonitoringId of the tests.
	testMonitorId = 7
)

func TestNewPeriodicEventStreamParamsType(t *testing.T) {
	t.Parallel()

	interval := mustInteger(t, testInterval)
	values := mustInteger(t, minNonNegative)

	params := must[PeriodicEventStreamParamsType](t)(
		NewPeriodicEventStreamParamsType(PeriodicEventStreamParamsTypeFields{
			Interval:   &interval,
			Values:     &values,
			CustomData: nil,
		}),
	)
	if *params.Interval() != interval || *params.Values() != values ||
		params.CustomData() != nil {
		t.Errorf(errAccessorsFmt, params)
	}

	wantString(t, params.String(),
		"PeriodicEventStreamParamsType{interval: 60, values: 0}")
	wantString(t, PeriodicEventStreamParamsType{}.String(),
		"PeriodicEventStreamParamsType{}")

	negative := mustInteger(t, testNegative)
	_, err := NewPeriodicEventStreamParamsType(
		PeriodicEventStreamParamsTypeFields{
			Interval:   &negative,
			Values:     &negative,
			CustomData: nil,
		},
	)
	requireFieldErrors(t, err, ErrInvalidValue, "interval", "values")
}

func TestNewConstantStreamDataType(t *testing.T) {
	t.Parallel()

	interval := mustInteger(t, testInterval)
	params := must[PeriodicEventStreamParamsType](t)(
		NewPeriodicEventStreamParamsType(PeriodicEventStreamParamsTypeFields{
			Interval:   &interval,
			Values:     nil,
			CustomData: nil,
		}),
	)

	stream := must[ConstantStreamDataType](t)(NewConstantStreamDataType(
		ConstantStreamDataTypeFields{
			Id:                   mustInteger(t, oneItem),
			VariableMonitoringId: mustInteger(t, testMonitorId),
			Params:               params,
			CustomData:           nil,
		},
	))
	if stream.Id() != mustInteger(t, oneItem) ||
		stream.VariableMonitoringId() != mustInteger(t, testMonitorId) ||
		stream.Params().String() != params.String() ||
		stream.CustomData() != nil {
		t.Errorf(errAccessorsFmt, stream)
	}

	wantString(t, stream.String(),
		"ConstantStreamDataType{id: 1, variableMonitoringId: 7, "+
			"params: PeriodicEventStreamParamsType{interval: 60}}")
}

func TestNewConstantStreamDataType_Invalid(t *testing.T) {
	t.Parallel()

	negative := mustInteger(t, testNegative)

	_, err := NewConstantStreamDataType(ConstantStreamDataTypeFields{
		Id:                   negative,
		VariableMonitoringId: negative,
		Params: PeriodicEventStreamParamsType{
			interval:   &negative,
			values:     nil,
			customData: nil,
		},
		CustomData: nil,
	})
	requireFieldErrors(t, err, ErrInvalidValue,
		"id", "variableMonitoringId", "params.interval")
}

func TestNewStreamDataElementType(t *testing.T) {
	t.Parallel()

	offset := must[Decimal](t)(NewDecimal("1.5"))
	value := must[String2500](t)(NewString2500(testVoltage))

	element := NewStreamDataElementType(StreamDataElementTypeFields{
		T:          offset,
		V:          value,
		CustomData: nil,
	})
	if element.T() != offset || element.V() != value ||
		element.CustomData() != nil {
		t.Errorf(errAccessorsFmt, element)
	}

	wantString(t, element.String(), "StreamDataElementType{t: 1.5, v: 230.1}")
}
