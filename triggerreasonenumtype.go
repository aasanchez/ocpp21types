package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = TriggerReasonEnumType("")

// TriggerReasonEnumType is the OCPP 2.1 enumeration TriggerReasonEnumType:
// "Reason that triggered a transactionEventRequest."
//
// Part 2 says that TriggerReasonEnumType is used by:
// transactionEvent:TransactionEventRequest.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.104
// TriggerReasonEnumType.
type TriggerReasonEnumType string

// [TriggerReasonEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.104.
const (
	// TriggerReasonEnumTypeAbnormalCondition is "AbnormalCondition": "An
	// Abnormal Error or Fault Condition has occurred."
	TriggerReasonEnumTypeAbnormalCondition TriggerReasonEnumType = "AbnormalCondition"
	// TriggerReasonEnumTypeAuthorized is "Authorized": "Charging is
	// authorized, by any means. Might be an RFID, or other authorization
	// means."
	TriggerReasonEnumTypeAuthorized TriggerReasonEnumType = "Authorized"
	// TriggerReasonEnumTypeCablePluggedIn is "CablePluggedIn": "Cable is
	// plugged in and EVDetected."
	TriggerReasonEnumTypeCablePluggedIn TriggerReasonEnumType = "CablePluggedIn"
	// TriggerReasonEnumTypeChargingRateChanged is "ChargingRateChanged": "Rate
	// of charging changed by more than LimitChangeSignificance by an external
	// actor (e.g. an EMS)."
	TriggerReasonEnumTypeChargingRateChanged TriggerReasonEnumType = "ChargingRateChanged"
	// TriggerReasonEnumTypeChargingStateChanged is "ChargingStateChanged":
	// "Charging State changed."
	TriggerReasonEnumTypeChargingStateChanged TriggerReasonEnumType = "ChargingStateChanged"
	// TriggerReasonEnumTypeCostLimitReached is "CostLimitReached": "(2.1)
	// Maximum cost has been reached, as defined by transactionLimit.maxCost."
	TriggerReasonEnumTypeCostLimitReached TriggerReasonEnumType = "CostLimitReached"
	// TriggerReasonEnumTypeDeauthorized is "Deauthorized": "The transaction
	// was stopped because of the authorization status in the response to a
	// transactionEventRequest."
	TriggerReasonEnumTypeDeauthorized TriggerReasonEnumType = "Deauthorized"
	// TriggerReasonEnumTypeEnergyLimitReached is "EnergyLimitReached":
	// "Maximum energy of charging reached as defined by
	// transactionLimit.maxEnergy."
	TriggerReasonEnumTypeEnergyLimitReached TriggerReasonEnumType = "EnergyLimitReached"
	// TriggerReasonEnumTypeEVCommunicationLost is "EVCommunicationLost":
	// "Communication with EV lost, for example: cable disconnected."
	TriggerReasonEnumTypeEVCommunicationLost TriggerReasonEnumType = "EVCommunicationLost"
	// TriggerReasonEnumTypeEVConnectTimeout is "EVConnectTimeout": "EV not
	// connected before the connection is timed out."
	TriggerReasonEnumTypeEVConnectTimeout TriggerReasonEnumType = "EVConnectTimeout"
	// TriggerReasonEnumTypeEVDeparted is "EVDeparted": "EV departed. For
	// example: When a departing EV triggers a parking bay detector."
	TriggerReasonEnumTypeEVDeparted TriggerReasonEnumType = "EVDeparted"
	// TriggerReasonEnumTypeEVDetected is "EVDetected": "EV detected. For
	// example: When an arriving EV triggers a parking bay detector."
	TriggerReasonEnumTypeEVDetected TriggerReasonEnumType = "EVDetected"
	// TriggerReasonEnumTypeLimitSet is "LimitSet": "(2.1) Limit of
	// cost/time/energy/SoC for transaction has set or changed."
	TriggerReasonEnumTypeLimitSet TriggerReasonEnumType = "LimitSet"
	// TriggerReasonEnumTypeMeterValueClock is "MeterValueClock": "Needed to
	// send a clock aligned meter value"
	TriggerReasonEnumTypeMeterValueClock TriggerReasonEnumType = "MeterValueClock"
	// TriggerReasonEnumTypeMeterValuePeriodic is "MeterValuePeriodic": "Needed
	// to send a periodic meter value"
	TriggerReasonEnumTypeMeterValuePeriodic TriggerReasonEnumType = "MeterValuePeriodic"
	// TriggerReasonEnumTypeOperationModeChanged is "OperationModeChanged":
	// "(2.1) V2X operation mode has changed (at start of a new charging
	// schedule period)."
	TriggerReasonEnumTypeOperationModeChanged TriggerReasonEnumType = "OperationModeChanged"
	// TriggerReasonEnumTypeRemoteStart is "RemoteStart": "A
	// RequestStartTransactionRequest has been sent."
	TriggerReasonEnumTypeRemoteStart TriggerReasonEnumType = "RemoteStart"
	// TriggerReasonEnumTypeRemoteStop is "RemoteStop": "A
	// RequestStopTransactionRequest has been sent."
	TriggerReasonEnumTypeRemoteStop TriggerReasonEnumType = "RemoteStop"
	// TriggerReasonEnumTypeResetCommand is "ResetCommand": "CSMS sent a Reset
	// Charging Station command."
	TriggerReasonEnumTypeResetCommand TriggerReasonEnumType = "ResetCommand"
	// TriggerReasonEnumTypeRunningCost is "RunningCost": "(2.1) Trigger used
	// when TransactionEvent is sent (only) to report a running cost update."
	TriggerReasonEnumTypeRunningCost TriggerReasonEnumType = "RunningCost"
	// TriggerReasonEnumTypeSignedDataReceived is "SignedDataReceived": "Signed
	// data is received from the energy meter."
	TriggerReasonEnumTypeSignedDataReceived TriggerReasonEnumType = "SignedDataReceived"
	// TriggerReasonEnumTypeSoCLimitReached is "SoCLimitReached": "(2.1) State
	// of charge limit has been reached, as defined by
	// transactionLimit.maxSoC."
	TriggerReasonEnumTypeSoCLimitReached TriggerReasonEnumType = "SoCLimitReached"
	// TriggerReasonEnumTypeStopAuthorized is "StopAuthorized": "An EV Driver
	// has been authorized to stop charging. For example: By swiping an RFID
	// card."
	TriggerReasonEnumTypeStopAuthorized TriggerReasonEnumType = "StopAuthorized"
	// TriggerReasonEnumTypeTariffChanged is "TariffChanged": "(2.1) Tariff for
	// transaction has changed."
	TriggerReasonEnumTypeTariffChanged TriggerReasonEnumType = "TariffChanged"
	// TriggerReasonEnumTypeTariffNotAccepted is "TariffNotAccepted": "(2.1)
	// Trigger to notify that EV Driver has not accepted the tariff for
	// transaction. idToken becomes deauthorized."
	TriggerReasonEnumTypeTariffNotAccepted TriggerReasonEnumType = "TariffNotAccepted"
	// TriggerReasonEnumTypeTimeLimitReached is "TimeLimitReached": "(2.1)
	// Maximum time of charging reached, as defined by
	// transactionLimit.maxTime."
	TriggerReasonEnumTypeTimeLimitReached TriggerReasonEnumType = "TimeLimitReached"
	// TriggerReasonEnumTypeTrigger is "Trigger": "Requested by the CSMS via a
	// TriggerMessageRequest."
	TriggerReasonEnumTypeTrigger TriggerReasonEnumType = "Trigger"
	// TriggerReasonEnumTypeTxResumed is "TxResumed": "(2.1) Transaction has
	// resumed after reset or power outage."
	TriggerReasonEnumTypeTxResumed TriggerReasonEnumType = "TxResumed"
	// TriggerReasonEnumTypeUnlockCommand is "UnlockCommand": "CSMS sent an
	// Unlock Connector command."
	TriggerReasonEnumTypeUnlockCommand TriggerReasonEnumType = "UnlockCommand"
)

// IsValid reports whether the value is one of the [TriggerReasonEnumType]
// values in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.104.
func (t TriggerReasonEnumType) IsValid() bool {
	switch t {
	case TriggerReasonEnumTypeAbnormalCondition,
		TriggerReasonEnumTypeAuthorized,
		TriggerReasonEnumTypeCablePluggedIn,
		TriggerReasonEnumTypeChargingRateChanged,
		TriggerReasonEnumTypeChargingStateChanged,
		TriggerReasonEnumTypeCostLimitReached,
		TriggerReasonEnumTypeDeauthorized,
		TriggerReasonEnumTypeEnergyLimitReached,
		TriggerReasonEnumTypeEVCommunicationLost,
		TriggerReasonEnumTypeEVConnectTimeout,
		TriggerReasonEnumTypeEVDeparted,
		TriggerReasonEnumTypeEVDetected,
		TriggerReasonEnumTypeLimitSet,
		TriggerReasonEnumTypeMeterValueClock,
		TriggerReasonEnumTypeMeterValuePeriodic,
		TriggerReasonEnumTypeOperationModeChanged,
		TriggerReasonEnumTypeRemoteStart,
		TriggerReasonEnumTypeRemoteStop,
		TriggerReasonEnumTypeResetCommand,
		TriggerReasonEnumTypeRunningCost,
		TriggerReasonEnumTypeSignedDataReceived,
		TriggerReasonEnumTypeSoCLimitReached,
		TriggerReasonEnumTypeStopAuthorized,
		TriggerReasonEnumTypeTariffChanged,
		TriggerReasonEnumTypeTariffNotAccepted,
		TriggerReasonEnumTypeTimeLimitReached,
		TriggerReasonEnumTypeTrigger,
		TriggerReasonEnumTypeTxResumed,
		TriggerReasonEnumTypeUnlockCommand:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (t TriggerReasonEnumType) String() string {
	return string(t)
}

// ParseTriggerReasonEnumType returns the [TriggerReasonEnumType] whose value
// is exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.104. The match is case-sensitive and input is not trimmed. For
// example, ParseTriggerReasonEnumType("AbnormalCondition") returns
// TriggerReasonEnumTypeAbnormalCondition, but
// ParseTriggerReasonEnumType("abnormalcondition") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     TriggerReasonEnumType values of section 3.104.
func ParseTriggerReasonEnumType(
	input string,
) (TriggerReasonEnumType, error) {
	return parseEnum[TriggerReasonEnumType](
		input,
		"TriggerReasonEnumType",
		"Enumerations 3.104",
	)
}
