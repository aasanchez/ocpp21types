//go:build !functional && !integration

package ocpp21types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewFixedPFType sets a fixed power factor of 0.95 while the EV
// absorbs reactive power, then shows that a power factor above 1 is
// rejected (section 2.50).
func ExampleNewFixedPFType() {
	const highest = 0

	priority, err := types.NewInteger(highest)
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, text := range []string{"0.95", "1.2"} {
		displacement, err := types.NewDecimal(text)
		if err != nil {
			fmt.Println(err)

			return
		}

		setting, err := types.NewFixedPFType(types.FixedPFTypeFields{
			Priority:     priority,
			Displacement: displacement,
			Excitation:   true,
			StartTime:    nil,
			Duration:     nil,
			CustomData:   nil,
		})
		if err != nil {
			fmt.Println(errors.Is(err, types.ErrInvalidValue))

			continue
		}

		fmt.Println(setting)
	}
	// Output:
	// FixedPFType{priority: 0, displacement: 0.95, excitation: true}
	// true
}
