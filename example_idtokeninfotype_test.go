//go:build !functional && !integration

package ocpp21types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewIdTokenInfoType builds the status of an accepted token with a
// charging priority.
func ExampleNewIdTokenInfoType() {
	const priority = 5 // -9 to 9 (section 2.60)

	chargingPriority, err := types.NewInteger(priority)
	if err != nil {
		fmt.Println(err)

		return
	}

	info, err := types.NewIdTokenInfoType(types.IdTokenInfoTypeFields{
		Status:              types.AuthorizationStatusEnumTypeAccepted,
		CacheExpiryDateTime: nil,
		ChargingPriority:    &chargingPriority,
		Language1:           nil,
		EvseId:              nil,
		Language2:           nil,
		GroupIdToken:        nil,
		PersonalMessage:     nil,
		CustomData:          nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(info)
	// Output:
	// IdTokenInfoType{status: Accepted, chargingPriority: 5}
}

// ExampleNewIdTokenInfoType_errors shows that NewIdTokenInfoType reports
// every rule that fails, with the path of the field.
func ExampleNewIdTokenInfoType_errors() {
	const priority = 10 // outside -9 to 9

	chargingPriority, err := types.NewInteger(priority)
	if err != nil {
		fmt.Println(err)

		return
	}

	const evse = -1 // below 0

	evseId, err := types.NewInteger(evse)
	if err != nil {
		fmt.Println(err)

		return
	}

	language, err := types.NewString8("en")
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = types.NewIdTokenInfoType(types.IdTokenInfoTypeFields{
		Status:              types.AuthorizationStatusEnumTypeAccepted,
		CacheExpiryDateTime: nil,
		ChargingPriority:    &chargingPriority,
		Language1:           nil,
		EvseId:              []types.Integer{evseId},
		Language2:           &language, // language1 is omitted
		GroupIdToken:        nil,
		PersonalMessage:     nil,
		CustomData:          nil,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field)
	}
	// Output:
	// chargingPriority
	// evseId[0]
	// language2
}
