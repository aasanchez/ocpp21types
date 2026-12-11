package ocpp21types

// IdTokenEnumStringType values, as defined in OCPP 2.1 Edition 2, Part 2 -
// Appendices, section 7.1 IdTokenEnumStringType: "Standardized values for
// idToken.type. Before OCPP 2.1 this used to be an enumeration. This has been
// changed to a predefined set of strings for more flexibility."
//
// IdTokenEnumStringType is not a Go type. The spec writes the type field of
// [IdTokenType] (section 2.61) as string[0..20], so a value is a [String20],
// and other values are allowed. Pass a constant to [NewString20], for example
// NewString20(IdTokenEnumStringTypeCentral). The package does not check that a
// value is in this list.
//
// [NewIdTokenType] checks the rule of NoAuthorization: the idToken field is
// empty. The formats that some values describe, such as the 4 or 7 bytes in
// hexadecimal of ISO14443, are not checked: the spec describes the value, it
// does not state a rule for the idToken field.
//
// Spec: OCPP 2.1 Edition 2, Part 2 - Appendices, section 7.1
// IdTokenEnumStringType.
const (
	// IdTokenEnumStringTypeCentral is "Central": "A centrally, in the CSMS (or
	// other server) generated id (for example used for a remotely started
	// transaction that is activated by SMS). No format defined, might be a
	// UUID."
	IdTokenEnumStringTypeCentral = "Central"
	// IdTokenEnumStringTypeDirectPayment is "DirectPayment": "IdToken from a
	// payment terminal that authorized a payment card. Usually a reference id
	// from payment service provider."
	IdTokenEnumStringTypeDirectPayment = "DirectPayment"
	// IdTokenEnumStringTypeEMAID is "eMAID": "Electro-mobility account id as
	// defined in ISO 15118"
	IdTokenEnumStringTypeEMAID = "eMAID"
	// IdTokenEnumStringTypeEVCCID is "EVCCID": "EVCCID of EV. For ISO 15118-2
	// this is the MAC address. For ISO 15118-20 this is an identifier up to 255
	// characters."
	IdTokenEnumStringTypeEVCCID = "EVCCID"
	// IdTokenEnumStringTypeISO14443 is "ISO14443": "ISO 14443 UID of RFID card.
	// It is represented as an array of 4 or 7 bytes in hexadecimal
	// representation."
	IdTokenEnumStringTypeISO14443 = "ISO14443"
	// IdTokenEnumStringTypeISO15693 is "ISO15693": "ISO 15693 UID of RFID card.
	// It is represented as an array of 8 bytes in hexadecimal representation."
	IdTokenEnumStringTypeISO15693 = "ISO15693"
	// IdTokenEnumStringTypeKeyCode is "KeyCode": "A private key-code to
	// authorize a charging transaction. For example: Pin-code."
	IdTokenEnumStringTypeKeyCode = "KeyCode"
	// IdTokenEnumStringTypeLocal is "Local": "A locally generated id (e.g.
	// internal id created by the Charging Station). Needs no checking by CSMS.
	// No format defined, might be a UUID"
	IdTokenEnumStringTypeLocal = "Local"
	// IdTokenEnumStringTypeMacAddress is "MacAddress": "MacAddress of the EVCC
	// (Electric Vehicle Communication Controller) that is connected to the
	// EVSE. Used when MAC address is used for authorization (Autocharge)."
	IdTokenEnumStringTypeMacAddress = "MacAddress"
	// IdTokenEnumStringTypeNoAuthorization is "NoAuthorization": "Transaction
	// is started and no authorization possible. Charging Station only has a
	// start button or mechanical key etc. IdToken field SHALL be left empty."
	IdTokenEnumStringTypeNoAuthorization = "NoAuthorization"
	// IdTokenEnumStringTypeVIN is "VIN": "Vehicle Identification Number of EV."
	IdTokenEnumStringTypeVIN = "VIN"
)
