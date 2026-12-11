package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ReasonEnumType("")

// ReasonEnumType is the OCPP 2.1 enumeration ReasonEnumType: "Reason for
// stopping a transaction. Each reason has a (Failed) or (Successful) label,
// that indicates whether this situation refers to a failed or successful
// charging session according to Charging Station. There may be situations,
// though, where a transaction is ended normally (e.g. stoppedReason = Local),
// but no energy was delivered because of a failure in EVSE or EV."
//
// Part 2 says that ReasonEnumType is used by: Common:TransactionType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.83 ReasonEnumType.
type ReasonEnumType string

// [ReasonEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.83.
const (
	// ReasonEnumTypeDeAuthorized is "DeAuthorized": "The transaction was
	// stopped because of the authorization status in the response to a
	// TransactionEventRequest. (Failed)"
	ReasonEnumTypeDeAuthorized ReasonEnumType = "DeAuthorized"
	// ReasonEnumTypeEmergencyStop is "EmergencyStop": "Emergency stop button
	// was used. (Failed)"
	ReasonEnumTypeEmergencyStop ReasonEnumType = "EmergencyStop"
	// ReasonEnumTypeEnergyLimitReached is "EnergyLimitReached":
	// "(2.1) Deprecated, because it stops energy transfer, not the
	// transaction. EV charging session reached a locally enforced maximum
	// energy transfer limit. (Successful)"
	ReasonEnumTypeEnergyLimitReached ReasonEnumType = "EnergyLimitReached"
	// ReasonEnumTypeEVDisconnected is "EVDisconnected": "Disconnecting of
	// cable, vehicle moved away from inductive charge unit. (Successful)"
	ReasonEnumTypeEVDisconnected ReasonEnumType = "EVDisconnected"
	// ReasonEnumTypeGroundFault is "GroundFault": "A GroundFault has occurred.
	// (Failed)"
	ReasonEnumTypeGroundFault ReasonEnumType = "GroundFault"
	// ReasonEnumTypeImmediateReset is "ImmediateReset": "A Reset(Immediate)
	// command was received. (Failed)"
	ReasonEnumTypeImmediateReset ReasonEnumType = "ImmediateReset"
	// ReasonEnumTypeMasterPass is "MasterPass": "The transaction was stopped
	// using a token that belongs to the MasterPassGroupId. (Successful)"
	ReasonEnumTypeMasterPass ReasonEnumType = "MasterPass"
	// ReasonEnumTypeLocal is "Local": "Stopped locally on request of the EV
	// Driver at the Charge Point. This is a regular termination of a
	// transaction. Examples: presenting an IdToken tag, pressing a button to
	// stop. (Successful)"
	ReasonEnumTypeLocal ReasonEnumType = "Local"
	// ReasonEnumTypeLocalOutOfCredit is "LocalOutOfCredit": "(2.1) Deprecated,
	// because it stops energy transfer, not the transaction. A local credit
	// limit enforced through the Charging Station has been exceeded.
	// (Successful)"
	ReasonEnumTypeLocalOutOfCredit ReasonEnumType = "LocalOutOfCredit"
	// ReasonEnumTypeOther is "Other": "Any other reason. (Failed)"
	ReasonEnumTypeOther ReasonEnumType = "Other"
	// ReasonEnumTypeOvercurrentFault is "OvercurrentFault": "A larger than
	// intended electric current has occurred. (Failed)"
	ReasonEnumTypeOvercurrentFault ReasonEnumType = "OvercurrentFault"
	// ReasonEnumTypePowerLoss is "PowerLoss": "Complete loss of power.
	// (Failed)"
	ReasonEnumTypePowerLoss ReasonEnumType = "PowerLoss"
	// ReasonEnumTypePowerQuality is "PowerQuality": "Quality of power too low,
	// e.g. voltage too low/high, phase imbalance, etc. (Failed)"
	ReasonEnumTypePowerQuality ReasonEnumType = "PowerQuality"
	// ReasonEnumTypeReboot is "Reboot": "A locally initiated reset/reboot
	// occurred. (for instance watchdog kicked in). (Failed)"
	ReasonEnumTypeReboot ReasonEnumType = "Reboot"
	// ReasonEnumTypeRemote is "Remote": "Stopped remotely on request of the
	// CSMS. This is a regular termination of a transaction. Examples:
	// termination using a smartphone app, exceeding a (non local) prepaid
	// credit. (Successful)"
	ReasonEnumTypeRemote ReasonEnumType = "Remote"
	// ReasonEnumTypeSOCLimitReached is "SOCLimitReached": "(2.1) Deprecated,
	// because it stops energy transfer, not the transaction. Electric vehicle
	// has reported reaching a locally enforced maximum battery State of Charge
	// (SOC). (Successful)"
	ReasonEnumTypeSOCLimitReached ReasonEnumType = "SOCLimitReached"
	// ReasonEnumTypeStoppedByEV is "StoppedByEV": "The transaction was stopped
	// by the EV. (Successful)"
	ReasonEnumTypeStoppedByEV ReasonEnumType = "StoppedByEV"
	// ReasonEnumTypeTimeLimitReached is "TimeLimitReached": "(2.1) Deprecated,
	// because it stops energy transfer, not the transaction. EV charging
	// session reached a locally enforced time limit. (Successful)"
	ReasonEnumTypeTimeLimitReached ReasonEnumType = "TimeLimitReached"
	// ReasonEnumTypeTimeout is "Timeout": "EV not connected within timeout.
	// (Failed)"
	ReasonEnumTypeTimeout ReasonEnumType = "Timeout"
	// ReasonEnumTypeReqEnergyTransferRejected is "ReqEnergyTransferRejected":
	// "(2.1) CSMS cannot accept the requested energy transfer type. (Failed)"
	ReasonEnumTypeReqEnergyTransferRejected ReasonEnumType = "ReqEnergyTransferRejected"
)

// IsValid reports whether the value is one of the [ReasonEnumType] values in
// OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.83.
func (r ReasonEnumType) IsValid() bool {
	switch r {
	case ReasonEnumTypeDeAuthorized,
		ReasonEnumTypeEmergencyStop,
		ReasonEnumTypeEnergyLimitReached,
		ReasonEnumTypeEVDisconnected,
		ReasonEnumTypeGroundFault,
		ReasonEnumTypeImmediateReset,
		ReasonEnumTypeMasterPass,
		ReasonEnumTypeLocal,
		ReasonEnumTypeLocalOutOfCredit,
		ReasonEnumTypeOther,
		ReasonEnumTypeOvercurrentFault,
		ReasonEnumTypePowerLoss,
		ReasonEnumTypePowerQuality,
		ReasonEnumTypeReboot,
		ReasonEnumTypeRemote,
		ReasonEnumTypeSOCLimitReached,
		ReasonEnumTypeStoppedByEV,
		ReasonEnumTypeTimeLimitReached,
		ReasonEnumTypeTimeout,
		ReasonEnumTypeReqEnergyTransferRejected:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (r ReasonEnumType) String() string {
	return string(r)
}

// ParseReasonEnumType returns the [ReasonEnumType] whose value is exactly
// input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.83.
// The match is case-sensitive and input is not trimmed. For example,
// ParseReasonEnumType("DeAuthorized") returns ReasonEnumTypeDeAuthorized, but
// ParseReasonEnumType("deauthorized") returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ReasonEnumType values of section 3.83.
func ParseReasonEnumType(
	input string,
) (ReasonEnumType, error) {
	return parseEnum[ReasonEnumType](
		input,
		"ReasonEnumType",
		"Enumerations 3.83",
	)
}
