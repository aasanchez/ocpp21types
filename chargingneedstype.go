package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingNeedsType)(nil)

const (
	// chargingNeedsSection is the section of Part 2 that defines
	// ChargingNeedsType.
	chargingNeedsSection = "Datatypes 2.14"
	// requestedEnergyTransferRule is the description of requestedEnergyTransfer
	// in section 2.14.
	requestedEnergyTransferRule = "Required. Mode of energy transfer " +
		"requested by the EV."
)

// ChargingNeedsTypeFields holds the validated fields of a [ChargingNeedsType]
// (section 2.14). Build each field with its own constructor;
// [NewChargingNeedsType] checks them.
type ChargingNeedsTypeFields struct {
	// RequestedEnergyTransfer is requestedEnergyTransfer,
	// [EnergyTransferModeEnumType], 1..1 (section 3.37). Spec: "Required. Mode
	// of energy transfer requested by the EV."
	RequestedEnergyTransfer EnergyTransferModeEnumType
	// AvailableEnergyTransfer is availableEnergyTransfer,
	// [EnergyTransferModeEnumType], 0..* (section 3.37). Spec: "Optional. (2.1)
	// Modes of energy transfer that are marked as available by EV." Set it to
	// nil to leave the field absent; an empty list also leaves it absent.
	AvailableEnergyTransfer []EnergyTransferModeEnumType
	// ControlMode is controlMode, [ControlModeEnumType], 0..1 (section 3.25).
	// Spec: "Optional. (2.1) Indicates whether EV wants to operate in Dynamic
	// or Scheduled mode. When absent, Scheduled mode is assumed for backwards
	// compatibility. ISO 15118-20:
	// ServiceSelectionReq(SelectedEnergyTransferService)" Set it to nil to
	// leave the field absent.
	ControlMode *ControlModeEnumType
	// MobilityNeedsMode is mobilityNeedsMode, [MobilityNeedsModeEnumType], 0..1
	// (section 3.64). Spec: "Optional. (2.1) Value of EVCC indicates that EV
	// determines min/target SOC and departure time. A value of EVCC_SECC
	// indicates that charging station or CSMS may also update min/target SOC
	// and departure time. ISO 15118-20:
	// ServiceSelectionReq(SelectedEnergyTransferService)" Set it to nil to
	// leave the field absent.
	MobilityNeedsMode *MobilityNeedsModeEnumType
	// DepartureTime is departureTime, dateTime, 0..1. Spec: "Optional.
	// Estimated departure time of the EV. ISO 15118-2:
	// AC/DC_EVChargeParameterType: DepartureTime ISO 15118-20:
	// Dynamic/Scheduled_SEReqControlModeType: DepartureTIme" Set it to nil to
	// leave the field absent.
	DepartureTime *DateTime
	// V2xChargingParameters is v2xChargingParameters,
	// [V2XChargingParametersType], 0..1 (section 2.113). Spec: "Optional. (2.1)
	// The list of charging parameters that apply to an ISO 15118-20 session or
	// any other session that supports bidirectional charging." Set it to nil to
	// leave the field absent.
	V2xChargingParameters *V2XChargingParametersType
	// DcChargingParameters is dcChargingParameters, [DCChargingParametersType],
	// 0..1 (section 2.33). Spec: "Optional. EV DC charging parameters" Set it
	// to nil to leave the field absent.
	DcChargingParameters *DCChargingParametersType
	// AcChargingParameters is acChargingParameters, [ACChargingParametersType],
	// 0..1 (section 2.2). Spec: "Optional. EV AC charging parameters." Set it
	// to nil to leave the field absent.
	AcChargingParameters *ACChargingParametersType
	// EvEnergyOffer is evEnergyOffer, [EVEnergyOfferType], 0..1 (section 2.42).
	// Spec: "Optional. (2.1) Discharging and associated price offered by EV.
	// Schedule periods during which EV is willing to discharge have a negative
	// value for power." Set it to nil to leave the field absent.
	EvEnergyOffer *EVEnergyOfferType
	// DerChargingParameters is derChargingParameters,
	// [DERChargingParametersType], 0..1 (section 2.34). Spec: "Optional. (2.1)
	// Additional charging parameters for ISO 15118-20 AC bidirectional sessions
	// with DER control (AC_BPT_DER)" Set it to nil to leave the field absent.
	DerChargingParameters *DERChargingParametersType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// ChargingNeedsType is the OCPP 2.1 class ChargingNeedsType. Section 2.14
// gives it no description.
//
// Fields: requestedEnergyTransfer ([EnergyTransferModeEnumType], 1..1),
// availableEnergyTransfer ([EnergyTransferModeEnumType], 0..*), controlMode
// ([ControlModeEnumType], 0..1), mobilityNeedsMode
// ([MobilityNeedsModeEnumType], 0..1), departureTime (dateTime, 0..1),
// v2xChargingParameters ([V2XChargingParametersType], 0..1),
// dcChargingParameters ([DCChargingParametersType], 0..1),
// acChargingParameters ([ACChargingParametersType], 0..1), evEnergyOffer
// ([EVEnergyOfferType], 0..1), derChargingParameters
// ([DERChargingParametersType], 0..1) and customData ([CustomDataType], 0..1).
//
// The zero value ChargingNeedsType{} is not valid.
//
// ChargingNeedsType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.14 ChargingNeedsType.
type ChargingNeedsType struct {
	requestedEnergyTransfer EnergyTransferModeEnumType
	availableEnergyTransfer []EnergyTransferModeEnumType
	controlMode             *ControlModeEnumType
	mobilityNeedsMode       *MobilityNeedsModeEnumType
	departureTime           *DateTime
	v2xChargingParameters   *V2XChargingParametersType
	dcChargingParameters    *DCChargingParametersType
	acChargingParameters    *ACChargingParametersType
	evEnergyOffer           *EVEnergyOfferType
	derChargingParameters   *DERChargingParametersType
	customData              *CustomDataType
}

// NewChargingNeedsType creates a new [ChargingNeedsType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - RequestedEnergyTransfer is "Required" and is an
//     [EnergyTransferModeEnumType] value (sections 2.14 and 3.37). An empty
//     value wraps [ErrEmptyValue]; any other value wraps [ErrInvalidValue].
//   - Each item of AvailableEnergyTransfer is an [EnergyTransferModeEnumType]
//     value (section 3.37). The Field of each error is
//     "availableEnergyTransfer[i]".
//   - ControlMode, when set, is a [ControlModeEnumType] value (section 3.25).
//     An empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - MobilityNeedsMode, when set, is a [MobilityNeedsModeEnumType] value
//     (section 3.64). An empty value wraps [ErrEmptyValue]; any other value
//     wraps [ErrInvalidValue].
//   - V2xChargingParameters, when set, meets the rules of
//     [V2XChargingParametersType] (section 2.113). The Field of its error
//     starts with "v2xChargingParameters.".
//   - DcChargingParameters, when set, meets the rules of
//     [DCChargingParametersType] (section 2.33). The Field of its error starts
//     with "dcChargingParameters.".
//   - EvEnergyOffer, when set, meets the rules of [EVEnergyOfferType] (section
//     2.42). The Field of its error starts with "evEnergyOffer.".
//   - DerChargingParameters, when set, meets the rules of
//     [DERChargingParametersType] (section 2.34). The Field of its error
//     starts with "derChargingParameters.".
func NewChargingNeedsType(
	fields ChargingNeedsTypeFields,
) (ChargingNeedsType, error) {
	chargingNeeds := ChargingNeedsType{
		requestedEnergyTransfer: fields.RequestedEnergyTransfer,
		availableEnergyTransfer: cloneList(fields.AvailableEnergyTransfer),
		controlMode:             copyPointer(fields.ControlMode),
		mobilityNeedsMode:       copyPointer(fields.MobilityNeedsMode),
		departureTime:           copyPointer(fields.DepartureTime),
		v2xChargingParameters:   copyPointer(fields.V2xChargingParameters),
		dcChargingParameters:    copyPointer(fields.DcChargingParameters),
		acChargingParameters:    copyPointer(fields.AcChargingParameters),
		evEnergyOffer:           copyPointer(fields.EvEnergyOffer),
		derChargingParameters:   copyPointer(fields.DerChargingParameters),
		customData:              copyPointer(fields.CustomData),
	}

	err := chargingNeeds.validate()
	if err != nil {
		return ChargingNeedsType{}, err
	}

	return chargingNeeds, nil
}

// RequestedEnergyTransfer returns requestedEnergyTransfer (section 2.14).
func (c ChargingNeedsType) RequestedEnergyTransfer() EnergyTransferModeEnumType {
	return c.requestedEnergyTransfer
}

// AvailableEnergyTransfer returns a copy of availableEnergyTransfer (section
// 2.14), or nil if the field is absent. A change to the returned slice does
// not change the [ChargingNeedsType].
func (c ChargingNeedsType) AvailableEnergyTransfer() []EnergyTransferModeEnumType {
	return slices.Clone(c.availableEnergyTransfer)
}

// ControlMode returns a copy of controlMode (section 2.14), or nil if the
// field is absent.
func (c ChargingNeedsType) ControlMode() *ControlModeEnumType {
	return copyPointer(c.controlMode)
}

// MobilityNeedsMode returns a copy of mobilityNeedsMode (section 2.14), or nil
// if the field is absent.
func (c ChargingNeedsType) MobilityNeedsMode() *MobilityNeedsModeEnumType {
	return copyPointer(c.mobilityNeedsMode)
}

// DepartureTime returns a copy of departureTime (section 2.14), or nil if the
// field is absent.
func (c ChargingNeedsType) DepartureTime() *DateTime {
	return copyPointer(c.departureTime)
}

// V2xChargingParameters returns a copy of v2xChargingParameters (section
// 2.14), or nil if the field is absent.
func (c ChargingNeedsType) V2xChargingParameters() *V2XChargingParametersType {
	return copyPointer(c.v2xChargingParameters)
}

// DcChargingParameters returns a copy of dcChargingParameters (section 2.14),
// or nil if the field is absent.
func (c ChargingNeedsType) DcChargingParameters() *DCChargingParametersType {
	return copyPointer(c.dcChargingParameters)
}

// AcChargingParameters returns a copy of acChargingParameters (section 2.14),
// or nil if the field is absent.
func (c ChargingNeedsType) AcChargingParameters() *ACChargingParametersType {
	return copyPointer(c.acChargingParameters)
}

// EvEnergyOffer returns a copy of evEnergyOffer (section 2.14), or nil if the
// field is absent.
func (c ChargingNeedsType) EvEnergyOffer() *EVEnergyOfferType {
	return copyPointer(c.evEnergyOffer)
}

// DerChargingParameters returns a copy of derChargingParameters (section
// 2.14), or nil if the field is absent.
func (c ChargingNeedsType) DerChargingParameters() *DERChargingParametersType {
	return copyPointer(c.derChargingParameters)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (c ChargingNeedsType) CustomData() *CustomDataType {
	return copyPointer(c.customData)
}

// String returns a text form of the [ChargingNeedsType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	ChargingNeedsType{requestedEnergyTransfer: AC_three_phase,
//		departureTime: 2026-01-02T18:00:00Z,
//		acChargingParameters: ACChargingParametersType{energyAmount: 20000,
//			evMinCurrent: 6, evMaxCurrent: 32, evMaxVoltage: 400}}
//
// The format may change between releases; do not parse it.
func (c ChargingNeedsType) String() string {
	text := newClassText("ChargingNeedsType")
	text.add("requestedEnergyTransfer", c.requestedEnergyTransfer.String())
	text.list("availableEnergyTransfer", len(c.availableEnergyTransfer))
	addOptional(text, "controlMode", c.controlMode)
	addOptional(text, "mobilityNeedsMode", c.mobilityNeedsMode)
	addOptional(text, "departureTime", c.departureTime)
	addOptional(text, "v2xChargingParameters", c.v2xChargingParameters)
	addOptional(text, "dcChargingParameters", c.dcChargingParameters)
	addOptional(text, "acChargingParameters", c.acChargingParameters)
	addOptional(text, "evEnergyOffer", c.evEnergyOffer)
	addOptional(text, "derChargingParameters", c.derChargingParameters)
	addOptional(text, "customData", c.customData)

	return text.String()
}

// validate reports whether the [ChargingNeedsType] meets the rules of section
// 2.14 and of the sections of its fields. It returns nil for every value from
// [NewChargingNeedsType]. validate never panics.
func (c ChargingNeedsType) validate() error {
	return errors.Join(
		requiredEnum(
			"requestedEnergyTransfer",
			"EnergyTransferModeEnumType",
			c.requestedEnergyTransfer,
			requestedEnergyTransferRule,
			chargingNeedsSection,
			"Enumerations 3.37",
		),
		enumItems(
			"availableEnergyTransfer",
			"EnergyTransferModeEnumType",
			c.availableEnergyTransfer,
			"Enumerations 3.37",
		),
		optionalEnum(
			"controlMode",
			"ControlModeEnumType",
			c.controlMode,
			"Enumerations 3.25",
		),
		optionalEnum(
			"mobilityNeedsMode",
			"MobilityNeedsModeEnumType",
			c.mobilityNeedsMode,
			"Enumerations 3.64",
		),
		optionalClass("v2xChargingParameters", c.v2xChargingParameters),
		optionalClass("dcChargingParameters", c.dcChargingParameters),
		optionalClass("evEnergyOffer", c.evEnergyOffer),
		optionalClass("derChargingParameters", c.derChargingParameters),
	)
}
