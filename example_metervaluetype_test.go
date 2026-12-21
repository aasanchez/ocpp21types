//go:build !functional && !integration

package ocpp21types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewMeterValueType builds a meter value with one energy reading.
// A sampled value without optional fields is "a register reading of active
// import energy in Wh" (section 2.87).
func ExampleNewMeterValueType() {
	timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	energy, err := types.NewDecimal("1234.5")
	if err != nil {
		fmt.Println(err)

		return
	}

	sample, err := types.NewSampledValueType(types.SampledValueTypeFields{
		Value:            energy,
		Measurand:        nil,
		Context:          nil,
		Phase:            nil,
		Location:         nil,
		SignedMeterValue: nil,
		UnitOfMeasure:    nil,
		CustomData:       nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	meterValue, err := types.NewMeterValueType(types.MeterValueTypeFields{
		Timestamp:    timestamp,
		SampledValue: []types.SampledValueType{sample},
		CustomData:   nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, value := range meterValue.SampledValue() {
		fmt.Println(value)
	}
	// Output:
	// SampledValueType{value: 1234.5}
}
