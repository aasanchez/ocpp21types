package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*AddressType)(nil)

// AddressTypeFields holds the validated fields of an [AddressType]
// (section 2.5). Build each field with its own constructor.
type AddressTypeFields struct {
	// Name is name, string[0..50], 1..1. Spec: "Required. Name of
	// person/company"
	Name String50
	// Address1 is address1, string[0..100], 1..1. Spec: "Required. Address
	// line 1"
	Address1 String100
	// Address2 is address2, string[0..100], 0..1. Spec: "Optional. Address
	// line 2" Set it to nil to leave the field absent.
	Address2 *String100
	// City is city, string[0..100], 1..1. Spec: "Required. City"
	City String100
	// PostalCode is postalCode, string[0..20], 0..1. Spec: "Optional.
	// Postal code" Set it to nil to leave the field absent.
	PostalCode *String20
	// Country is country, string[0..50], 1..1. Spec: "Required. Country
	// name"
	Country String50
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// AddressType is the OCPP 2.1 class AddressType: "(2.1) A generic address
// format."
//
// Fields: name (string[0..50], 1..1), address1 (string[0..100], 1..1),
// address2 (string[0..100], 0..1), city (string[0..100], 1..1),
// postalCode (string[0..20], 0..1), country (string[0..50], 1..1) and
// customData ([CustomDataType], 0..1).
//
// Section 2.5 states no rule beyond the field types, so every
// AddressType, including the zero value AddressType{}, is valid. A
// required string field may be empty: its type is string[0..N].
//
// Do not compare two AddressType values with ==: each optional field is a
// pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.5 AddressType.
type AddressType struct {
	name       String50
	address1   String100
	address2   *String100
	city       String100
	postalCode *String20
	country    String50
	customData *CustomDataType
}

// NewAddressType creates a new [AddressType] from validated fields
// (section 2.5). It cannot fail: section 2.5 states no rule beyond the
// field types, which the field constructors check.
func NewAddressType(fields AddressTypeFields) AddressType {
	return AddressType{
		name:       fields.Name,
		address1:   fields.Address1,
		address2:   copyPointer(fields.Address2),
		city:       fields.City,
		postalCode: copyPointer(fields.PostalCode),
		country:    fields.Country,
		customData: copyPointer(fields.CustomData),
	}
}

// Name returns name (section 2.5).
func (a AddressType) Name() String50 {
	return a.name
}

// Address1 returns address1 (section 2.5).
func (a AddressType) Address1() String100 {
	return a.address1
}

// Address2 returns a copy of address2 (section 2.5), or nil if the field is
// absent.
func (a AddressType) Address2() *String100 {
	return copyPointer(a.address2)
}

// City returns city (section 2.5).
func (a AddressType) City() String100 {
	return a.city
}

// PostalCode returns a copy of postalCode (section 2.5), or nil if the
// field is absent.
func (a AddressType) PostalCode() *String20 {
	return copyPointer(a.postalCode)
}

// Country returns country (section 2.5).
func (a AddressType) Country() String50 {
	return a.country
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (a AddressType) CustomData() *CustomDataType {
	return copyPointer(a.customData)
}

// String returns a text form of the [AddressType] for debugging. It lists
// each field that is set, in spec order, under its spec field name. For
// example:
//
//	AddressType{name: ACME Charging B.V., address1: Main Street 1,
//		city: Arnhem, postalCode: 6811 AA, country: Netherlands}
//
// The format may change between releases; do not parse it.
func (a AddressType) String() string {
	text := newClassText("AddressType")
	text.add("name", a.name.String())
	text.add("address1", a.address1.String())
	addOptional(text, "address2", a.address2)
	text.add("city", a.city.String())
	addOptional(text, "postalCode", a.postalCode)
	text.add("country", a.country.String())
	addOptional(text, "customData", a.customData)

	return text.String()
}
