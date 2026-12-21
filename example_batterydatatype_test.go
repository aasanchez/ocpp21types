//go:build !functional && !integration

package ocpp21types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewBatteryDataType reports a battery in slot 1 of a battery swap
// station, then shows that a state of charge above 100 is rejected
// (section 2.8).
func ExampleNewBatteryDataType() {
	const slot = 1

	evseID, err := types.NewInteger(slot)
	if err != nil {
		fmt.Println(err)

		return
	}

	serial, err := types.NewString50("BAT-0042")
	if err != nil {
		fmt.Println(err)

		return
	}

	health, err := types.NewDecimal("97")
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, text := range []string{"85.5", "101"} {
		charge, err := types.NewDecimal(text)
		if err != nil {
			fmt.Println(err)

			return
		}

		battery, err := types.NewBatteryDataType(types.BatteryDataTypeFields{
			EvseId:         evseID,
			SerialNumber:   serial,
			SoC:            charge,
			SoH:            health,
			ProductionDate: nil,
			VendorInfo:     nil,
			CustomData:     nil,
		})
		if err != nil {
			fmt.Println(errors.Is(err, types.ErrInvalidValue))

			continue
		}

		fmt.Println(battery)
	}
	// Output:
	// BatteryDataType{evseId: 1, serialNumber: BAT-0042, soC: 85.5, soH: 97}
	// true
}
