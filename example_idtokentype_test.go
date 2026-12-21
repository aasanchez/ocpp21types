//go:build !functional && !integration

package ocpp21types_test

import (
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewIdTokenType builds the IdTokenType of an RFID card. The type
// field is a string[0..20]; the IdTokenEnumStringType constants hold the
// values of Part 2 - Appendices, section 7.1.
func ExampleNewIdTokenType() {
	idToken, err := types.NewIdentifierString255("04A1B2C3")
	if err != nil {
		fmt.Println(err)

		return
	}

	tokenType, err := types.NewString20(types.IdTokenEnumStringTypeISO14443)
	if err != nil {
		fmt.Println(err)

		return
	}

	token, err := types.NewIdTokenType(types.IdTokenTypeFields{
		IdToken:        idToken,
		Type:           tokenType,
		AdditionalInfo: nil,
		CustomData:     nil,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(token)
	// Output:
	// IdTokenType{idToken: 04A1B2C3, type: ISO14443}
}

// ExampleNewIdTokenType_noAuthorization shows the rule of NoAuthorization
// (Part 2 - Appendices, section 7.1): "IdToken field SHALL be left empty."
func ExampleNewIdTokenType_noAuthorization() {
	idToken, err := types.NewIdentifierString255("04A1B2C3")
	if err != nil {
		fmt.Println(err)

		return
	}

	tokenType, err := types.NewString20(
		types.IdTokenEnumStringTypeNoAuthorization,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	_, err = types.NewIdTokenType(types.IdTokenTypeFields{
		IdToken:        idToken,
		Type:           tokenType,
		AdditionalInfo: nil,
		CustomData:     nil,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field, validationErr.Section)
	}
	// Output:
	// idToken Appendices 7.1
}
