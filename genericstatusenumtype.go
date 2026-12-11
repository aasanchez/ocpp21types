package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = GenericStatusEnumType("")

// GenericStatusEnumType is the OCPP 2.1 enumeration GenericStatusEnumType:
// "Generic message response status"
//
// Part 2 says that GenericStatusEnumType is used by:
// openPeriodicEventStream:OpenPeriodicEventStreamResponse,
// adjustPeriodicEventStream:AdjustPeriodicEventStreamResponse,
// getCompositeSchedule:GetCompositeScheduleResponse,
// notifyEVChargingSchedule:NotifyEVChargingScheduleResponse,
// signCertificate:SignCertificateResponse,
// setMonitoringLevel:SetMonitoringLevelResponse,
// publishFirmware:PublishFirmwareResponse, aFRRSignal:AFRRSignalResponse,
// requestBatterySwap:RequestBatterySwapResponse,
// vatNumberValidation:VatNumberValidationResponse.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.43
// GenericStatusEnumType.
type GenericStatusEnumType string

// [GenericStatusEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.43.
const (
	// GenericStatusEnumTypeAccepted is "Accepted": "Request has been accepted
	// and will be executed."
	GenericStatusEnumTypeAccepted GenericStatusEnumType = "Accepted"
	// GenericStatusEnumTypeRejected is "Rejected": "Request has not been
	// accepted and will not be executed."
	GenericStatusEnumTypeRejected GenericStatusEnumType = "Rejected"
)

// IsValid reports whether the value is one of the [GenericStatusEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.43.
func (g GenericStatusEnumType) IsValid() bool {
	switch g {
	case GenericStatusEnumTypeAccepted,
		GenericStatusEnumTypeRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (g GenericStatusEnumType) String() string {
	return string(g)
}

// ParseGenericStatusEnumType returns the [GenericStatusEnumType] whose value
// is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.43. The match is case-sensitive and input is not trimmed. For
// example, ParseGenericStatusEnumType("Accepted") returns
// GenericStatusEnumTypeAccepted, but ParseGenericStatusEnumType("accepted")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     GenericStatusEnumType values of section 3.43.
func ParseGenericStatusEnumType(
	input string,
) (GenericStatusEnumType, error) {
	return parseEnum[GenericStatusEnumType](
		input,
		"GenericStatusEnumType",
		"Enumerations 3.43",
	)
}
