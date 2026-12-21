//go:build !functional && !integration

package ocpp21types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewTariffType builds a tariff of 0.25 EUR per kWh, excluding 21%
// VAT (sections 2.98, 2.99, 2.104 and 2.105).
//
//nolint:revive // An example shows all of its code on pkg.go.dev.
func ExampleNewTariffType() {
	vat, err := types.NewString20("VAT")
	if err != nil {
		fmt.Println(err)

		return
	}

	percent, err := types.NewDecimal("21")
	if err != nil {
		fmt.Println(err)

		return
	}

	taxRate, err := types.NewTaxRateType(types.TaxRateTypeFields{
		Type:       vat,
		Tax:        percent,
		Stack:      nil,
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	perKwh, err := types.NewDecimal("0.25")
	if err != nil {
		fmt.Println(err)

		return
	}

	price, err := types.NewTariffEnergyPriceType(
		types.TariffEnergyPriceTypeFields{
			PriceKwh:   perKwh,
			Conditions: nil,
			CustomData: nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	energy, err := types.NewTariffEnergyType(types.TariffEnergyTypeFields{
		TaxRates:   []types.TaxRateType{taxRate},
		Prices:     []types.TariffEnergyPriceType{price},
		CustomData: nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	tariffID, err := types.NewString60("T-2026")
	if err != nil {
		fmt.Println(err)

		return
	}

	currency, err := types.NewString3("EUR")
	if err != nil {
		fmt.Println(err)

		return
	}

	tariff, err := types.NewTariffType(types.TariffTypeFields{
		TariffId:         tariffID,
		Currency:         currency,
		ValidFrom:        nil,
		Description:      nil,
		Energy:           &energy,
		ChargingTime:     nil,
		IdleTime:         nil,
		FixedFee:         nil,
		MinCost:          nil,
		MaxCost:          nil,
		ReservationTime:  nil,
		ReservationFixed: nil,
		CustomData:       nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(tariff)
	// Output:
	// TariffType{tariffId: T-2026, currency: EUR, energy: TariffEnergyType{taxRates: [1 item], prices: [1 item]}}
}
