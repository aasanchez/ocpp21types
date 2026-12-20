//go:build !functional && !integration

package ocpp21types_test

import (
	"errors"
	"fmt"

	types "github.com/evcorehq/ocpp21types"
)

// ExampleNewNetworkConnectionProfileType shows the rule of section 3.72:
// "SOAP is currently not a valid value for OCPP 2.0."
func ExampleNewNetworkConnectionProfileType() {
	const seconds, securityProfile = 30, 2

	url, err := types.NewString2000("wss://csms.example/ocpp")
	if err != nil {
		fmt.Println(err)

		return
	}

	timeout, err := types.NewInteger(seconds)
	if err != nil {
		fmt.Println(err)

		return
	}

	profile, err := types.NewInteger(securityProfile)
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, transport := range []types.OCPPTransportEnumType{
		types.OCPPTransportEnumTypeJSON,
		types.OCPPTransportEnumTypeSOAP,
	} {
		_, err = types.NewNetworkConnectionProfileType(
			types.NetworkConnectionProfileTypeFields{
				OcppVersion:       nil,
				OcppInterface:     types.OCPPInterfaceEnumTypeWired0,
				OcppTransport:     transport,
				MessageTimeout:    timeout,
				OcppCsmsUrl:       url,
				SecurityProfile:   profile,
				Identity:          nil,
				BasicAuthPassword: nil,
				Vpn:               nil,
				Apn:               nil,
				CustomData:        nil,
			},
		)
		fmt.Println(transport, errors.Is(err, types.ErrInvalidValue))
	}
	// Output:
	// JSON false
	// SOAP true
}
