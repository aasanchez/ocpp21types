//go:build !functional && !integration

package ocpp21types_test

import (
	"encoding/json"
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewCustomDataType holds vendor-specific data. The package keeps
// each custom property as JSON text and does not read it.
func ExampleNewCustomDataType() {
	vendorId, err := types.NewString255("com.example")
	if err != nil {
		fmt.Println(err)

		return
	}

	custom := types.NewCustomDataType(types.CustomDataTypeFields{
		VendorId: vendorId,
		Properties: map[string]json.RawMessage{
			"mode": json.RawMessage(`"eco"`),
		},
	})

	fmt.Println(custom)
	fmt.Println(string(custom.Properties()["mode"]))
	// Output:
	// CustomDataType{vendorId: com.example, properties: [1 item]}
	// "eco"
}
