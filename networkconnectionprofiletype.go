package ocpp21types

import (
	"errors"
	"fmt"
	"math"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*NetworkConnectionProfileType)(nil)

const (
	// networkProfileSection is the section of Part 2 that defines
	// NetworkConnectionProfileType.
	networkProfileSection = "Datatypes 2.71"
	// ocppVersionSection is the section of OCPPVersionEnumType.
	ocppVersionSection = "Enumerations 3.73"
	// ocppVersionType is the spec name of OCPPVersionEnumType.
	ocppVersionType = "OCPPVersionEnumType"
	// ocppTransportSection is the section of OCPPTransportEnumType.
	ocppTransportSection = "Enumerations 3.72"
	// ocppTransportField is the spec name of the field ocppTransport.
	ocppTransportField = "ocppTransport"
	// ocppTransportType is the spec name of OCPPTransportEnumType.
	ocppTransportType = "OCPPTransportEnumType"
	// ocppTransportRule is the description of ocppTransport in section
	// 2.71.
	ocppTransportRule = "Required. Defines the transport protocol (e.g. " +
		"SOAP or JSON). Note: SOAP is not supported in OCPP 2.x, but is " +
		"supported by earlier versions of OCPP."
	// soapRule is the sentence of section 3.72 that excludes SOAP.
	soapRule = "SOAP is currently not a valid value for OCPP 2.0."
	// ocppInterfaceSection is the section of OCPPInterfaceEnumType.
	ocppInterfaceSection = "Enumerations 3.71"
	// ocppInterfaceType is the spec name of OCPPInterfaceEnumType.
	ocppInterfaceType = "OCPPInterfaceEnumType"
	// ocppInterfaceRule is the description of ocppInterface in section
	// 2.71.
	ocppInterfaceRule = "Required. Applicable Network Interface."
	// securityProfileField is the spec name of the field securityProfile.
	securityProfileField = "securityProfile"
)

// NetworkConnectionProfileTypeFields holds the validated fields of a
// [NetworkConnectionProfileType] (section 2.71). Build each field with its
// own constructor; [NewNetworkConnectionProfileType] checks them.
type NetworkConnectionProfileTypeFields struct {
	// OcppVersion is ocppVersion, [OCPPVersionEnumType], 0..1 (section
	// 3.73). Spec: "Optional. (2.1) This field is ignored, since the OCPP
	// version to use is determined during the websocket handshake. The field
	// is only kept for backwards compatibility with the OCPP 2.0.1 JSON
	// schema." Set it to nil to leave the field absent.
	OcppVersion *OCPPVersionEnumType
	// OcppInterface is ocppInterface, [OCPPInterfaceEnumType], 1..1
	// (section 3.71). Spec: "Required. Applicable Network Interface.
	// Charging Station is allowed to use a different network interface to
	// connect if the given one does not work."
	OcppInterface OCPPInterfaceEnumType
	// OcppTransport is ocppTransport, [OCPPTransportEnumType], 1..1
	// (section 3.72). Spec: "Required. Defines the transport protocol (e.g.
	// SOAP or JSON). Note: SOAP is not supported in OCPP 2.x, but is
	// supported by earlier versions of OCPP."
	OcppTransport OCPPTransportEnumType
	// MessageTimeout is messageTimeout, integer, 1..1. Spec: "Required.
	// Duration in seconds before a message send by the Charging Station via
	// this network connection times- out. The best setting depends on the
	// underlying network and response times of the CSMS. If you are looking
	// for a some guideline: use 30 seconds as a starting point."
	MessageTimeout Integer
	// OcppCsmsUrl is ocppCsmsUrl, string[0..2000], 1..1. Spec: "Required.
	// URL of the CSMS(s) that this Charging Station communicates with,
	// without the Charging Station identity part. The SecurityCtrlr.Identity
	// field is appended to ocppCsmsUrl to provide the full websocket URL."
	OcppCsmsUrl String2000
	// SecurityProfile is securityProfile, integer, 0 <= val, 1..1. Spec:
	// "Required. This field specifies the security profile used when
	// connecting to the CSMS with this NetworkConnectionProfile."
	SecurityProfile Integer
	// Identity is identity, string[0..48], 0..1. Spec: "Optional. (2.1)
	// Charging Station identity to be used as the basic authentication
	// username." Set it to nil to leave the field absent.
	Identity *String48
	// BasicAuthPassword is basicAuthPassword, string[0..64], 0..1. Spec:
	// "Optional. (2.1) BasicAuthPassword to use for security profile 1 or
	// 2." Set it to nil to leave the field absent.
	BasicAuthPassword *String64
	// Vpn is vpn, [VPNType], 0..1 (section 2.121). Spec: "Optional. Settings
	// to be used to set up the VPN connection" Set it to nil to leave the
	// field absent.
	Vpn *VPNType
	// Apn is apn, [APNType], 0..1 (section 2.6). Spec: "Optional. Collection
	// of configuration data needed to make a data-connection over a cellular
	// network." Set it to nil to leave the field absent.
	Apn *APNType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// NetworkConnectionProfileType is the OCPP 2.1 class
// NetworkConnectionProfileType: "The NetworkConnectionProfile defines the
// functional and technical parameters of a communication link."
//
// Fields: ocppVersion ([OCPPVersionEnumType], 0..1), ocppInterface
// ([OCPPInterfaceEnumType], 1..1), ocppTransport ([OCPPTransportEnumType],
// 1..1), messageTimeout (integer, 1..1), ocppCsmsUrl (string[0..2000],
// 1..1), securityProfile (integer, 0 <= val, 1..1), identity
// (string[0..48], 0..1), basicAuthPassword (string[0..64], 0..1), vpn
// ([VPNType], 0..1), apn ([APNType], 0..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value NetworkConnectionProfileType{} is not valid: it has no
// ocppInterface or ocppTransport.
//
// Do not compare two NetworkConnectionProfileType values with ==: each
// optional field is a pointer to a private copy. Compare the accessors one
// by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.71
// NetworkConnectionProfileType.
type NetworkConnectionProfileType struct {
	ocppVersion       *OCPPVersionEnumType
	ocppInterface     OCPPInterfaceEnumType
	ocppTransport     OCPPTransportEnumType
	messageTimeout    Integer
	ocppCsmsUrl       String2000
	securityProfile   Integer
	identity          *String48
	basicAuthPassword *String64
	vpn               *VPNType
	apn               *APNType
	customData        *CustomDataType
}

// NewNetworkConnectionProfileType creates a new
// [NetworkConnectionProfileType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - OcppInterface and OcppTransport are "Required" and are values of
//     their enumerations (sections 2.71, 3.71 and 3.72). An empty value
//     wraps [ErrEmptyValue]; any other value wraps [ErrInvalidValue].
//   - OcppVersion, when set, is an [OCPPVersionEnumType] value (section
//     3.73).
//   - OcppTransport is not SOAP. Section 3.72: "SOAP is currently not a
//     valid value for OCPP 2.0." The error wraps ErrInvalidValue.
//   - SecurityProfile is 0 or more (integer, 0 <= val).
//   - Vpn, when set, has a type, as in the zero value VPNType{} (sections
//     2.121 and 3.110). The Field of the error is "vpn.type". Build Vpn with
//     [NewVPNType].
//   - Apn, when set, has an apnAuthentication, as in the zero value
//     APNType{} (sections 2.6 and 3.1). The Field of the error is
//     "apn.apnAuthentication". Build Apn with [NewAPNType].
//
// The spec states no rule on messageTimeout, so it is not checked.
// BasicAuthPassword is "to use for security profile 1 or 2": the spec does
// not forbid it with another profile, so that is not checked.
func NewNetworkConnectionProfileType(
	fields NetworkConnectionProfileTypeFields,
) (NetworkConnectionProfileType, error) {
	profile := NetworkConnectionProfileType{
		ocppVersion:       copyPointer(fields.OcppVersion),
		ocppInterface:     fields.OcppInterface,
		ocppTransport:     fields.OcppTransport,
		messageTimeout:    fields.MessageTimeout,
		ocppCsmsUrl:       fields.OcppCsmsUrl,
		securityProfile:   fields.SecurityProfile,
		identity:          copyPointer(fields.Identity),
		basicAuthPassword: copyPointer(fields.BasicAuthPassword),
		vpn:               copyPointer(fields.Vpn),
		apn:               copyPointer(fields.Apn),
		customData:        copyPointer(fields.CustomData),
	}

	err := profile.validate()
	if err != nil {
		return NetworkConnectionProfileType{}, err
	}

	return profile, nil
}

// OcppVersion returns a copy of ocppVersion (section 2.71), or nil if the
// field is absent.
func (n NetworkConnectionProfileType) OcppVersion() *OCPPVersionEnumType {
	return copyPointer(n.ocppVersion)
}

// OcppInterface returns ocppInterface (section 2.71).
func (n NetworkConnectionProfileType) OcppInterface() OCPPInterfaceEnumType {
	return n.ocppInterface
}

// OcppTransport returns ocppTransport (section 2.71).
func (n NetworkConnectionProfileType) OcppTransport() OCPPTransportEnumType {
	return n.ocppTransport
}

// MessageTimeout returns messageTimeout (section 2.71).
func (n NetworkConnectionProfileType) MessageTimeout() Integer {
	return n.messageTimeout
}

// OcppCsmsUrl returns ocppCsmsUrl (section 2.71).
func (n NetworkConnectionProfileType) OcppCsmsUrl() String2000 {
	return n.ocppCsmsUrl
}

// SecurityProfile returns securityProfile (section 2.71), 0 or more.
func (n NetworkConnectionProfileType) SecurityProfile() Integer {
	return n.securityProfile
}

// Identity returns a copy of identity (section 2.71), or nil if the field
// is absent.
func (n NetworkConnectionProfileType) Identity() *String48 {
	return copyPointer(n.identity)
}

// BasicAuthPassword returns a copy of basicAuthPassword (section 2.71), or
// nil if the field is absent.
func (n NetworkConnectionProfileType) BasicAuthPassword() *String64 {
	return copyPointer(n.basicAuthPassword)
}

// Vpn returns a copy of vpn (section 2.71), or nil if the field is absent.
func (n NetworkConnectionProfileType) Vpn() *VPNType {
	return copyPointer(n.vpn)
}

// Apn returns a copy of apn (section 2.71), or nil if the field is absent.
func (n NetworkConnectionProfileType) Apn() *APNType {
	return copyPointer(n.apn)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (n NetworkConnectionProfileType) CustomData() *CustomDataType {
	return copyPointer(n.customData)
}

// String returns a text form of the [NetworkConnectionProfileType] for
// debugging. It lists each field that is set, in spec order, under its
// spec field name. It hides the value of basicAuthPassword. For example:
//
//	NetworkConnectionProfileType{ocppInterface: Wired0, ocppTransport: JSON,
//		messageTimeout: 30, ocppCsmsUrl: wss://csms.example/ocpp,
//		securityProfile: 2, basicAuthPassword: [hidden]}
//
// The format may change between releases; do not parse it.
func (n NetworkConnectionProfileType) String() string {
	text := newClassText("NetworkConnectionProfileType")
	addOptional(text, "ocppVersion", n.ocppVersion)
	text.add("ocppInterface", n.ocppInterface.String())
	text.add(ocppTransportField, n.ocppTransport.String())
	text.add("messageTimeout", n.messageTimeout.String())
	text.add("ocppCsmsUrl", n.ocppCsmsUrl.String())
	text.add(securityProfileField, n.securityProfile.String())
	addOptional(text, "identity", n.identity)
	addOptionalSecret(text, "basicAuthPassword", n.basicAuthPassword)
	addOptional(text, "vpn", n.vpn)
	addOptional(text, "apn", n.apn)
	addOptional(text, "customData", n.customData)

	return text.String()
}

// validate reports whether the [NetworkConnectionProfileType] meets the
// rules of section 2.71 and of the sections of its fields. It returns nil
// for every value from [NewNetworkConnectionProfileType]. validate never
// panics.
func (n NetworkConnectionProfileType) validate() error {
	errs := []error{
		optionalEnum(
			"ocppVersion",
			ocppVersionType,
			n.ocppVersion,
			ocppVersionSection,
		),
		requiredEnum(
			"ocppInterface",
			ocppInterfaceType,
			n.ocppInterface,
			ocppInterfaceRule,
			networkProfileSection,
			ocppInterfaceSection,
		),
		requiredEnum(
			ocppTransportField,
			ocppTransportType,
			n.ocppTransport,
			ocppTransportRule,
			networkProfileSection,
			ocppTransportSection,
		),
	}

	if n.ocppTransport == OCPPTransportEnumTypeSOAP {
		errs = append(errs, invalidValue(
			ocppTransportField,
			ocppTransportType,
			string(n.ocppTransport),
			soapRule,
			ocppTransportSection,
		))
	}

	errs = append(errs,
		integerRange(
			securityProfileField,
			nonNegativeType,
			nonNegativeRule,
			networkProfileSection,
			&n.securityProfile,
			minNonNegative,
			math.MaxInt32,
		),
		optionalClass("vpn", n.vpn),
		optionalClass("apn", n.apn),
	)

	return errors.Join(errs...)
}
