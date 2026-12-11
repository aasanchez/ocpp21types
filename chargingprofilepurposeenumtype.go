package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ChargingProfilePurposeEnumType("")

// ChargingProfilePurposeEnumType is the OCPP 2.1 enumeration
// ChargingProfilePurposeEnumType: "Purpose of the charging profile."
//
// Part 2 says that ChargingProfilePurposeEnumType is used by:
// Common:ChargingProfileType,
// clearChargingProfile:ClearChargingProfileRequest.ClearChargingProfileType,
// getChargingProfiles:GetChargingProfilesRequest.ChargingProfileCriterionType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.15
// ChargingProfilePurposeEnumType.
type ChargingProfilePurposeEnumType string

// [ChargingProfilePurposeEnumType] values, as defined in OCPP 2.1 Edition 2,
// Part 2, Enumerations, section 3.15.
const (
	// ChargingProfilePurposeEnumTypeChargingStationExternalConstraints is
	// "ChargingStationExternalConstraints": "Additional constraints from an
	// external source (e.g. an EMS) that will be incorporated into a local
	// power schedule. When applied to evse.Id = 0 it sets a limit to the
	// entire Charging Station. Note: In OCPP 2.0.1 this purpose was only
	// allowed on evse.Id = 0. In OCPP 2.1 it can be set to an individual
	// EVSE."
	ChargingProfilePurposeEnumTypeChargingStationExternalConstraints ChargingProfilePurposeEnumType = "ChargingStationExternalConstraints"
	// ChargingProfilePurposeEnumTypeChargingStationMaxProfile is
	// "ChargingStationMaxProfile": "Configuration for the maximum power or
	// current available for an entire Charging Station."
	ChargingProfilePurposeEnumTypeChargingStationMaxProfile ChargingProfilePurposeEnumType = "ChargingStationMaxProfile"
	// ChargingProfilePurposeEnumTypeTxDefaultProfile is "TxDefaultProfile":
	// "Default profile that can be configured in the Charging Station. When a
	// new transaction is started, this profile SHALL be used, unless it was a
	// transaction that was started by a RequestStartTransactionRequest with a
	// ChargingProfile that is accepted by the Charging Station."
	ChargingProfilePurposeEnumTypeTxDefaultProfile ChargingProfilePurposeEnumType = "TxDefaultProfile"
	// ChargingProfilePurposeEnumTypeTxProfile is "TxProfile": "Profile with
	// constraints to be imposed by the Charging Station on the current
	// transaction, or on a new transaction when this is started via a
	// RequestStartTransactionRequest with a ChargingProfile. A profile with
	// this purpose SHALL cease to be valid when the transaction terminates."
	ChargingProfilePurposeEnumTypeTxProfile ChargingProfilePurposeEnumType = "TxProfile"
	// ChargingProfilePurposeEnumTypePriorityCharging is "PriorityCharging":
	// "(2.1) This profile is used in place of a Tx(Default)Profile, when
	// priority charging is requested, either locally on Charging Station or
	// via a request from CSMS."
	ChargingProfilePurposeEnumTypePriorityCharging ChargingProfilePurposeEnumType = "PriorityCharging"
	// ChargingProfilePurposeEnumTypeLocalGeneration is "LocalGeneration":
	// "(2.1) This profile adds capacity from local generation. Its capacity is
	// added on top of other charging profiles."
	ChargingProfilePurposeEnumTypeLocalGeneration ChargingProfilePurposeEnumType = "LocalGeneration"
)

// IsValid reports whether the value is one of the
// [ChargingProfilePurposeEnumType] values in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.15.
func (c ChargingProfilePurposeEnumType) IsValid() bool {
	switch c {
	case ChargingProfilePurposeEnumTypeChargingStationExternalConstraints,
		ChargingProfilePurposeEnumTypeChargingStationMaxProfile,
		ChargingProfilePurposeEnumTypeTxDefaultProfile,
		ChargingProfilePurposeEnumTypeTxProfile,
		ChargingProfilePurposeEnumTypePriorityCharging,
		ChargingProfilePurposeEnumTypeLocalGeneration:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ChargingProfilePurposeEnumType) String() string {
	return string(c)
}

// ParseChargingProfilePurposeEnumType returns the
// [ChargingProfilePurposeEnumType] whose value is exactly input, as spelled in
// OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.15. The match is
// case-sensitive and input is not trimmed. For example,
// ParseChargingProfilePurposeEnumType("ChargingStationExternalConstraints")
// returns ChargingProfilePurposeEnumTypeChargingStationExternalConstraints,
// but
// ParseChargingProfilePurposeEnumType("chargingstationexternalconstraints")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     ChargingProfilePurposeEnumType values of section 3.15.
func ParseChargingProfilePurposeEnumType(
	input string,
) (ChargingProfilePurposeEnumType, error) {
	return parseEnum[ChargingProfilePurposeEnumType](
		input,
		"ChargingProfilePurposeEnumType",
		"Enumerations 3.15",
	)
}
