//go:build !functional && !integration

package ocpp21types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewChargingNeedsType builds the needs of an EV that asks for
// three-phase AC charging and gives its AC charging parameters
// (sections 2.14 and 2.2).
func ExampleNewChargingNeedsType() {
	amount, err := types.NewDecimal("20000") // Wh
	if err != nil {
		fmt.Println(err)

		return
	}

	minCurrent, err := types.NewDecimal("6") // A
	if err != nil {
		fmt.Println(err)

		return
	}

	maxCurrent, err := types.NewDecimal("32") // A
	if err != nil {
		fmt.Println(err)

		return
	}

	maxVoltage, err := types.NewDecimal("400") // V
	if err != nil {
		fmt.Println(err)

		return
	}

	acParameters := types.NewACChargingParametersType(
		types.ACChargingParametersTypeFields{
			EnergyAmount: amount,
			EvMinCurrent: minCurrent,
			EvMaxCurrent: maxCurrent,
			EvMaxVoltage: maxVoltage,
			CustomData:   nil,
		},
	)

	needs, err := types.NewChargingNeedsType(types.ChargingNeedsTypeFields{
		RequestedEnergyTransfer: types.EnergyTransferModeEnumTypeACthreephase,
		AvailableEnergyTransfer: nil,
		ControlMode:             nil,
		MobilityNeedsMode:       nil,
		DepartureTime:           nil,
		V2xChargingParameters:   nil,
		DcChargingParameters:    nil,
		AcChargingParameters:    &acParameters,
		EvEnergyOffer:           nil,
		DerChargingParameters:   nil,
		CustomData:              nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(needs.RequestedEnergyTransfer())
	fmt.Println(needs.AcChargingParameters())
	// Output:
	// AC_three_phase
	// ACChargingParametersType{energyAmount: 20000, evMinCurrent: 6, evMaxCurrent: 32, evMaxVoltage: 400}
}
