package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MessageTriggerEnumType("")

// MessageTriggerEnumType is the OCPP 2.1 enumeration MessageTriggerEnumType:
// "Type of request to be triggered by trigger messages."
//
// Part 2 says that MessageTriggerEnumType is used by:
// triggerMessage:TriggerMessageRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.63
// MessageTriggerEnumType.
type MessageTriggerEnumType string

// [MessageTriggerEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.63.
const (
	// MessageTriggerEnumTypeBootNotification is "BootNotification": "To
	// trigger BootNotification."
	MessageTriggerEnumTypeBootNotification MessageTriggerEnumType = "BootNotification"
	// MessageTriggerEnumTypeLogStatusNotification is "LogStatusNotification":
	// "To trigger LogStatusNotification."
	MessageTriggerEnumTypeLogStatusNotification MessageTriggerEnumType = "LogStatusNotification"
	// MessageTriggerEnumTypeFirmwareStatusNotification is
	// "FirmwareStatusNotification": "To trigger FirmwareStatusNotification."
	MessageTriggerEnumTypeFirmwareStatusNotification MessageTriggerEnumType = "FirmwareStatusNotification"
	// MessageTriggerEnumTypeHeartbeat is "Heartbeat": "To trigger Heartbeat."
	MessageTriggerEnumTypeHeartbeat MessageTriggerEnumType = "Heartbeat"
	// MessageTriggerEnumTypeMeterValues is "MeterValues": "To trigger
	// MeterValues."
	MessageTriggerEnumTypeMeterValues MessageTriggerEnumType = "MeterValues"
	// MessageTriggerEnumTypeSignChargingStationCertificate is
	// "SignChargingStationCertificate": "To trigger a SignCertificate with
	// typeOfCertificate: ChargingStationCertificate."
	MessageTriggerEnumTypeSignChargingStationCertificate MessageTriggerEnumType = "SignChargingStationCertificate"
	// MessageTriggerEnumTypeSignV2GCertificate is "SignV2GCertificate": "To
	// trigger a SignCertificate with typeOfCertificate: V2GCertificate"
	MessageTriggerEnumTypeSignV2GCertificate MessageTriggerEnumType = "SignV2GCertificate"
	// MessageTriggerEnumTypeSignV2G20Certificate is "SignV2G20Certificate":
	// "(2.1) Same as SignV2GCertificate, but this triggers Charging Station
	// explicitly to only sign V2G certificate for ISO 15118-20."
	MessageTriggerEnumTypeSignV2G20Certificate MessageTriggerEnumType = "SignV2G20Certificate"
	// MessageTriggerEnumTypeStatusNotification is "StatusNotification": "To
	// trigger StatusNotification."
	MessageTriggerEnumTypeStatusNotification MessageTriggerEnumType = "StatusNotification"
	// MessageTriggerEnumTypeTransactionEvent is "TransactionEvent": "To
	// trigger TransactionEvent."
	MessageTriggerEnumTypeTransactionEvent MessageTriggerEnumType = "TransactionEvent"
	// MessageTriggerEnumTypeSignCombinedCertificate is
	// "SignCombinedCertificate": "To trigger a SignCertificate with
	// typeOfCertificate: ChargingStationCertificate AND V2GCertificate"
	MessageTriggerEnumTypeSignCombinedCertificate MessageTriggerEnumType = "SignCombinedCertificate"
	// MessageTriggerEnumTypePublishFirmwareStatusNotification is
	// "PublishFirmwareStatusNotification": "To trigger
	// PublishFirmwareStatusNotification."
	MessageTriggerEnumTypePublishFirmwareStatusNotification MessageTriggerEnumType = "PublishFirmwareStatusNotification"
	// MessageTriggerEnumTypeCustomTrigger is "CustomTrigger": "(2.1) To
	// trigger the message referred to in customTrigger field."
	MessageTriggerEnumTypeCustomTrigger MessageTriggerEnumType = "CustomTrigger"
)

// IsValid reports whether the value is one of the [MessageTriggerEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.63.
func (m MessageTriggerEnumType) IsValid() bool {
	switch m {
	case MessageTriggerEnumTypeBootNotification,
		MessageTriggerEnumTypeLogStatusNotification,
		MessageTriggerEnumTypeFirmwareStatusNotification,
		MessageTriggerEnumTypeHeartbeat,
		MessageTriggerEnumTypeMeterValues,
		MessageTriggerEnumTypeSignChargingStationCertificate,
		MessageTriggerEnumTypeSignV2GCertificate,
		MessageTriggerEnumTypeSignV2G20Certificate,
		MessageTriggerEnumTypeStatusNotification,
		MessageTriggerEnumTypeTransactionEvent,
		MessageTriggerEnumTypeSignCombinedCertificate,
		MessageTriggerEnumTypePublishFirmwareStatusNotification,
		MessageTriggerEnumTypeCustomTrigger:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MessageTriggerEnumType) String() string {
	return string(m)
}

// ParseMessageTriggerEnumType returns the [MessageTriggerEnumType] whose value
// is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.63. The match is case-sensitive and input is not trimmed. For
// example, ParseMessageTriggerEnumType("BootNotification") returns
// MessageTriggerEnumTypeBootNotification, but
// ParseMessageTriggerEnumType("bootnotification") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MessageTriggerEnumType values of section 3.63.
func ParseMessageTriggerEnumType(
	input string,
) (MessageTriggerEnumType, error) {
	return parseEnum[MessageTriggerEnumType](
		input,
		"MessageTriggerEnumType",
		"Enumerations 3.63",
	)
}
