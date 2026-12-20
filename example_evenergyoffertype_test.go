//go:build !functional && !integration

package ocpp21types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewRationalNumberType builds the number 25.00. A RationalNumberType
// holds value multiplied by 10 to the power of exponent (section 2.81).
func ExampleNewRationalNumberType() {
	const power, digits = -2, 2500 // 2500 × 10^-2 = 25.00

	exponent, err := types.NewInteger(power)
	if err != nil {
		fmt.Println(err)

		return
	}

	value, err := types.NewInteger(digits)
	if err != nil {
		fmt.Println(err)

		return
	}

	number := types.NewRationalNumberType(types.RationalNumberTypeFields{
		Exponent:   exponent,
		Value:      value,
		CustomData: nil,
	})

	fmt.Println(number)
	// Output:
	// RationalNumberType{exponent: -2, value: 2500}
}

// ExampleNewEVEnergyOfferType builds an offer of an EV that can discharge
// 7.4 kW for one hour. Negative power values are used for discharging
// (section 2.44).
func ExampleNewEVEnergyOfferType() {
	const seconds = 3600 // one hour

	timeAnchor, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	duration, err := types.NewInteger(seconds)
	if err != nil {
		fmt.Println(err)

		return
	}

	power, err := types.NewDecimal("-7400")
	if err != nil {
		fmt.Println(err)

		return
	}

	entry := types.NewEVPowerScheduleEntryType(
		types.EVPowerScheduleEntryTypeFields{
			Duration:   duration,
			Power:      power,
			CustomData: nil,
		},
	)

	schedule, err := types.NewEVPowerScheduleType(
		types.EVPowerScheduleTypeFields{
			TimeAnchor:             timeAnchor,
			EvPowerScheduleEntries: []types.EVPowerScheduleEntryType{entry},
			CustomData:             nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	offer, err := types.NewEVEnergyOfferType(types.EVEnergyOfferTypeFields{
		EvPowerSchedule:         schedule,
		EvAbsolutePriceSchedule: nil,
		CustomData:              nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, item := range offer.EvPowerSchedule().EvPowerScheduleEntries() {
		fmt.Println(item)
	}
	// Output:
	// EVPowerScheduleEntryType{duration: 3600, power: -7400}
}
