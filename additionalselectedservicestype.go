//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*AdditionalSelectedServicesType)(nil)

// AdditionalSelectedServicesTypeFields holds the validated fields of an
// [AdditionalSelectedServicesType] (section 2.4). Build each field with its
// own constructor.
type AdditionalSelectedServicesTypeFields struct {
	// ServiceName is serviceName, string[0..80], 1..1. Spec: "Required. Human
	// readable string to identify this service."
	ServiceName String80
	// ServiceFee is serviceFee, [RationalNumberType], 1..1 (section 2.81).
	// Spec: "Required. Cost of the service."
	ServiceFee RationalNumberType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// AdditionalSelectedServicesType is the OCPP 2.1 class
// AdditionalSelectedServicesType: "Part of ISO 15118-20 price schedule."
//
// Fields: serviceName (string[0..80], 1..1), serviceFee ([RationalNumberType],
// 1..1) and customData ([CustomDataType], 0..1).
//
// Section 2.4 states no rule beyond the field types, so every
// AdditionalSelectedServicesType, including the zero value
// AdditionalSelectedServicesType{}, is valid.
//
// Do not compare two AdditionalSelectedServicesType values with ==: each
// optional field is a pointer to a private copy. Compare the accessors one by
// one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.4
// AdditionalSelectedServicesType.
type AdditionalSelectedServicesType struct {
	serviceName String80
	serviceFee  RationalNumberType
	customData  *CustomDataType
}

// NewAdditionalSelectedServicesType creates a new
// [AdditionalSelectedServicesType] from validated fields (section 2.4). It
// cannot fail: section 2.4 states no rule beyond the field types, which the
// field constructors check.
func NewAdditionalSelectedServicesType(
	fields AdditionalSelectedServicesTypeFields,
) AdditionalSelectedServicesType {
	return AdditionalSelectedServicesType{
		serviceName: fields.ServiceName,
		serviceFee:  fields.ServiceFee,
		customData:  copyPointer(fields.CustomData),
	}
}

// ServiceName returns serviceName (section 2.4).
func (a AdditionalSelectedServicesType) ServiceName() String80 {
	return a.serviceName
}

// ServiceFee returns serviceFee (section 2.4).
func (a AdditionalSelectedServicesType) ServiceFee() RationalNumberType {
	return a.serviceFee
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (a AdditionalSelectedServicesType) CustomData() *CustomDataType {
	return copyPointer(a.customData)
}

// String returns a text form of the [AdditionalSelectedServicesType] for
// debugging. It lists each field that is set, in spec order, under its spec
// field name. For example:
//
//	AdditionalSelectedServicesType{serviceName: valet,
//		serviceFee: RationalNumberType{exponent: 0, value: 10}}
//
// The format may change between releases; do not parse it.
func (a AdditionalSelectedServicesType) String() string {
	text := newClassText("AdditionalSelectedServicesType")
	text.add("serviceName", a.serviceName.String())
	text.add("serviceFee", a.serviceFee.String())
	addOptional(text, "customData", a.customData)

	return text.String()
}
