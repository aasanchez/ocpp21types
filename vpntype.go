package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*VPNType)(nil)

const (
	// vpnSection is the section of Part 2 that defines VPNType.
	vpnSection = "Datatypes 2.121"
	// vpnEnumSection is the section of VPNEnumType.
	vpnEnumSection = "Enumerations 3.110"
	// vpnEnumType is the spec name of VPNEnumType.
	vpnEnumType = "VPNEnumType"
	// vpnTypeRule is the description of type in section 2.121.
	vpnTypeRule = "Required. Type of VPN"
)

// VPNTypeFields holds the validated fields of a [VPNType] (section 2.121).
// Build each field with its own constructor; [NewVPNType] checks them.
type VPNTypeFields struct {
	// Server is server, string[0..2000], 1..1. Spec: "Required. VPN Server
	// Address"
	Server String2000
	// User is user, string[0..50], 1..1. Spec: "Required. VPN User"
	User String50
	// Group is group, string[0..50], 0..1. Spec: "Optional. VPN group." Set
	// it to nil to leave the field absent.
	Group *String50
	// Password is password, string[0..64], 1..1. Spec: "Required. (2.1)
	// VPN Password."
	Password String64
	// Key is key, string[0..255], 1..1. Spec: "Required. VPN shared
	// secret."
	Key String255
	// Type is type, [VPNEnumType], 1..1 (section 3.110). Spec: "Required.
	// Type of VPN"
	Type VPNEnumType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// VPNType is the OCPP 2.1 class VPNType: "VPN Configuration settings"
//
// Fields: server (string[0..2000], 1..1), user (string[0..50], 1..1), group
// (string[0..50], 0..1), password (string[0..64], 1..1), key
// (string[0..255], 1..1), type ([VPNEnumType], 1..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value VPNType{} is not valid: it has no type.
//
// Do not compare two VPNType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.121 VPNType.
type VPNType struct {
	server     String2000
	user       String50
	group      *String50
	password   String64
	key        String255
	typ        VPNEnumType
	customData *CustomDataType
}

// NewVPNType creates a new [VPNType] from validated fields.
//
// It returns a [*ValidationError] for the field "type" if:
//   - Type is not a [VPNEnumType] value (sections 2.121 and 3.110):
//     "Required". An empty type wraps [ErrEmptyValue]; any other value
//     wraps [ErrInvalidValue].
func NewVPNType(fields VPNTypeFields) (VPNType, error) {
	vpn := VPNType{
		server:     fields.Server,
		user:       fields.User,
		group:      copyPointer(fields.Group),
		password:   fields.Password,
		key:        fields.Key,
		typ:        fields.Type,
		customData: copyPointer(fields.CustomData),
	}

	err := vpn.validate()
	if err != nil {
		return VPNType{}, err
	}

	return vpn, nil
}

// Server returns server (section 2.121).
func (v VPNType) Server() String2000 {
	return v.server
}

// User returns user (section 2.121).
func (v VPNType) User() String50 {
	return v.user
}

// Group returns a copy of group (section 2.121), or nil if the field is
// absent.
func (v VPNType) Group() *String50 {
	return copyPointer(v.group)
}

// Password returns password (section 2.121).
func (v VPNType) Password() String64 {
	return v.password
}

// Key returns key (section 2.121).
func (v VPNType) Key() String255 {
	return v.key
}

// Type returns type (section 2.121).
func (v VPNType) Type() VPNEnumType {
	return v.typ
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (v VPNType) CustomData() *CustomDataType {
	return copyPointer(v.customData)
}

// String returns a text form of the [VPNType] for debugging. It lists each
// field that is set, in spec order, under its spec field name. It hides
// the values of password and key. For example:
//
//	VPNType{server: vpn.example, user: cs01, password: [hidden],
//		key: [hidden], type: IPSec}
//
// The format may change between releases; do not parse it.
func (v VPNType) String() string {
	text := newClassText("VPNType")
	text.add("server", v.server.String())
	text.add("user", v.user.String())
	addOptional(text, "group", v.group)
	text.secret("password")
	text.secret("key")
	text.add("type", v.typ.String())
	addOptional(text, "customData", v.customData)

	return text.String()
}

// validate reports whether the [VPNType] meets the rules of sections 2.121
// and 3.110. It returns nil for every value from [NewVPNType]. For the zero
// value VPNType{}, it returns the *ValidationError of type, which wraps
// [ErrEmptyValue]. validate never panics.
func (v VPNType) validate() error {
	return requiredEnum(
		"type",
		vpnEnumType,
		v.typ,
		vpnTypeRule,
		vpnSection,
		vpnEnumSection,
	)
}
