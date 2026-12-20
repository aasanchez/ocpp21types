//go:build !functional && !integration

package ocpp21types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewChargingProfileType builds a default profile for transactions
// that limits charging to 16 A from the start of each transaction
// (sections 2.17, 2.18 and 2.19).
//
//nolint:revive // An example shows all of its code on pkg.go.dev.
func ExampleNewChargingProfileType() {
	const profileID, scheduleID, startOfTransaction = 10, 1, 0

	start, err := types.NewInteger(startOfTransaction) // and stack level 0
	if err != nil {
		fmt.Println(err)

		return
	}

	limit, err := types.NewDecimal("16") // A
	if err != nil {
		fmt.Println(err)

		return
	}

	period, err := types.NewChargingSchedulePeriodType(
		types.ChargingSchedulePeriodTypeFields{
			StartPeriod:            start,
			Limit:                  &limit,
			LimitL2:                nil,
			LimitL3:                nil,
			NumberPhases:           nil,
			PhaseToUse:             nil,
			DischargeLimit:         nil,
			DischargeLimitL2:       nil,
			DischargeLimitL3:       nil,
			Setpoint:               nil,
			SetpointL2:             nil,
			SetpointL3:             nil,
			SetpointReactive:       nil,
			SetpointReactiveL2:     nil,
			SetpointReactiveL3:     nil,
			PreconditioningRequest: nil,
			EvseSleep:              nil,
			V2xBaseline:            nil,
			OperationMode:          nil,
			V2xFreqWattCurve:       nil,
			V2xSignalWattCurve:     nil,
			CustomData:             nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	scheduleNumber, err := types.NewInteger(scheduleID)
	if err != nil {
		fmt.Println(err)

		return
	}

	schedule, err := types.NewChargingScheduleType(
		types.ChargingScheduleTypeFields{
			Id:                     scheduleNumber,
			StartSchedule:          nil,
			Duration:               nil,
			ChargingRateUnit:       types.ChargingRateUnitEnumTypeA,
			MinChargingRate:        nil,
			PowerTolerance:         nil,
			SignatureId:            nil,
			DigestValue:            nil,
			UseLocalTime:           nil,
			RandomizedDelay:        nil,
			SalesTariff:            nil,
			ChargingSchedulePeriod: []types.ChargingSchedulePeriodType{period},
			AbsolutePriceSchedule:  nil,
			PriceLevelSchedule:     nil,
			LimitAtSoC:             nil,
			CustomData:             nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	profileNumber, err := types.NewInteger(profileID)
	if err != nil {
		fmt.Println(err)

		return
	}

	purpose := types.ChargingProfilePurposeEnumTypeTxDefaultProfile
	kind := types.ChargingProfileKindEnumTypeRelative

	profile, err := types.NewChargingProfileType(
		types.ChargingProfileTypeFields{
			Id:                          profileNumber,
			StackLevel:                  start,
			ChargingProfilePurpose:      purpose,
			ChargingProfileKind:         kind,
			RecurrencyKind:              nil,
			ValidFrom:                   nil,
			ValidTo:                     nil,
			TransactionId:               nil,
			MaxOfflineDuration:          nil,
			InvalidAfterOfflineDuration: nil,
			DynUpdateInterval:           nil,
			DynUpdateTime:               nil,
			PriceScheduleSignature:      nil,
			ChargingSchedule:            []types.ChargingScheduleType{schedule},
			CustomData:                  nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(profile)
	// Output:
	// ChargingProfileType{id: 10, stackLevel: 0, chargingProfilePurpose: TxDefaultProfile, chargingProfileKind: Relative, chargingSchedule: [1 item]}
}
