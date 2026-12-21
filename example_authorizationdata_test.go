//go:build !functional && !integration

package ocpp21types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewAuthorizationData shows that the error of a nested class names
// the path of the field: the zero value IdTokenInfoType{} has no status.
func ExampleNewAuthorizationData() {
	_, err := types.NewAuthorizationData(types.AuthorizationDataFields{
		IdTokenInfo: &types.IdTokenInfoType{},
		IdToken:     types.IdTokenType{},
		CustomData:  nil,
	})

	for _, validationErr := range types.ValidationErrors(err) {
		fmt.Println(validationErr.Field,
			errors.Is(validationErr, types.ErrEmptyValue))
	}
	// Output:
	// idTokenInfo.status true
}
