//nolint:dupl // Each class follows one pattern (CONTRIBUTING.md).
package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*DERChargingParametersType)(nil)

const (
	// derChargingParametersSection is the section of Part 2 that defines
	// DERChargingParametersType.
	derChargingParametersSection = "Datatypes 2.34"
	// derChargingParametersNonNegativeRule is the text of section 2.34 that
	// sets the decimal fields to zero or more.
	derChargingParametersNonNegativeRule = "NOTE: All these fields have " +
		"values greater or equal to zero (i.e. are non-negative)"
)

// DERChargingParametersTypeFields holds the validated fields of a
// [DERChargingParametersType] (section 2.34). Build each field with its own
// constructor; [NewDERChargingParametersType] checks them.
type DERChargingParametersTypeFields struct {
	// EvSupportedDERControl is evSupportedDERControl, [DERControlEnumType],
	// 0..* (section 3.33). Spec: "Optional. DER control functions supported by
	// EV. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:DERCon
	// trolFunctions (bitmap)" Set it to nil to leave the field absent; an empty
	// list also leaves it absent.
	EvSupportedDERControl []DERControlEnumType
	// EvOverExcitedMaxDischargePower is evOverExcitedMaxDischargePower,
	// decimal, 0..1. Spec: "Optional. Rated maximum injected active power by
	// EV, at specified over-excited power factor (overExcitedPowerFactor). It
	// can also be defined as the rated maximum discharge power at the rated
	// minimum injected reactive power value. This means that if the EV is
	// providing reactive power support, and it is requested to discharge at max
	// power (e.g. to satisfy an EMS request), the EV may override the request
	// and discharge up to overExcitedMaximumDischargePower to meet the minimum
	// reactive power requirements. Corresponds to the WOvPF attribute in IEC
	// 61850. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVOverExcitedMaximumDischargePower" Set it to nil to leave the field
	// absent.
	EvOverExcitedMaxDischargePower *Decimal
	// EvOverExcitedPowerFactor is evOverExcitedPowerFactor, decimal, 0..1.
	// Spec: "Optional. EV power factor when injecting (over excited) the
	// minimum reactive power. Corresponds to the OvPF attribute in IEC 61850.
	// ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVOverExcitedPowerFactor" Set it to nil to leave the field absent.
	EvOverExcitedPowerFactor *Decimal
	// EvUnderExcitedMaxDischargePower is evUnderExcitedMaxDischargePower,
	// decimal, 0..1. Spec: "Optional. Rated maximum injected active power by EV
	// supported at specified under-excited power factor
	// (EVUnderExcitedPowerFactor). It can also be defined as the rated maximum
	// dischargePower at the rated minimum absorbed reactive power value. This
	// means that if the EV is providing reactive power support, and it is
	// requested to discharge at max power (e.g. to satisfy an EMS request), the
	// EV may override the request and discharge up to
	// underExcitedMaximumDischargePower to meet the minimum reactive power
	// requirements. This corresponds to the WUnPF attribute in the IEC 61850.
	// ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVUnderExcitedMaximumDischargePower" Set it to nil to leave the field
	// absent.
	EvUnderExcitedMaxDischargePower *Decimal
	// EvUnderExcitedPowerFactor is evUnderExcitedPowerFactor, decimal, 0..1.
	// Spec: "Optional. EV power factor when injecting (under excited) the
	// minimum reactive power. Corresponds to the OvPF attribute in IEC 61850.
	// ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVUnderExcitedPowerFactor" Set it to nil to leave the field absent.
	EvUnderExcitedPowerFactor *Decimal
	// MaxApparentPower is maxApparentPower, decimal, 0..1. Spec: "Optional.
	// Rated maximum total apparent power, defined by min(EV, EVSE) in va.
	// Corresponds to the VAMaxRtg in IEC 61850. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType: EVMaximumApparentPower" Set it
	// to nil to leave the field absent.
	MaxApparentPower *Decimal
	// MaxChargeApparentPower is maxChargeApparentPower, decimal, 0..1. Spec:
	// "Optional. Rated maximum absorbed apparent power, defined by min(EV,
	// EVSE) in va. This field represents the sum of all phases, unless values
	// are provided for L2 and L3, in which case this field represents phase L1.
	// Corresponds to the ChaVAMaxRtg in IEC 61850. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType: EVMaximumChargeApparentPower"
	// Set it to nil to leave the field absent.
	MaxChargeApparentPower *Decimal
	// MaxChargeApparentPowerL2 is maxChargeApparentPower_L2, decimal, 0..1.
	// Spec: "Optional. Rated maximum absorbed apparent power on phase L2,
	// defined by min(EV, EVSE) in va. Corresponds to the ChaVAMaxRtg in IEC
	// 61850. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumChargeApparentPower_L2" Set it to nil to leave the field absent.
	MaxChargeApparentPowerL2 *Decimal
	// MaxChargeApparentPowerL3 is maxChargeApparentPower_L3, decimal, 0..1.
	// Spec: "Optional. Rated maximum absorbed apparent power on phase L3,
	// defined by min(EV, EVSE) in va. Corresponds to the ChaVAMaxRtg in IEC
	// 61850. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumChargeApparentPower_L3" Set it to nil to leave the field absent.
	MaxChargeApparentPowerL3 *Decimal
	// MaxDischargeApparentPower is maxDischargeApparentPower, decimal, 0..1.
	// Spec: "Optional. Rated maximum injected apparent power, defined by
	// min(EV, EVSE) in va. This field represents the sum of all phases, unless
	// values are provided for L2 and L3, in which case this field represents
	// phase L1. Corresponds to the DisVAMaxRtg in IEC 61850. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType: EVMaximumDischargeApparentPower"
	// Set it to nil to leave the field absent.
	MaxDischargeApparentPower *Decimal
	// MaxDischargeApparentPowerL2 is maxDischargeApparentPower_L2, decimal,
	// 0..1. Spec: "Optional. Rated maximum injected apparent power on phase L2,
	// defined by min(EV, EVSE) in va. Corresponds to the DisVAMaxRtg in IEC
	// 61850. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumDischargeApparentPower_L2" Set it to nil to leave the field
	// absent.
	MaxDischargeApparentPowerL2 *Decimal
	// MaxDischargeApparentPowerL3 is maxDischargeApparentPower_L3, decimal,
	// 0..1. Spec: "Optional. Rated maximum injected apparent power on phase L3,
	// defined by min(EV, EVSE) in va. Corresponds to the DisVAMaxRtg in IEC
	// 61850. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumDischargeApparentPower_L3" Set it to nil to leave the field
	// absent.
	MaxDischargeApparentPowerL3 *Decimal
	// MaxChargeReactivePower is maxChargeReactivePower, decimal, 0..1. Spec:
	// "Optional. Rated maximum absorbed reactive power, defined by min(EV,
	// EVSE), in vars. This field represents the sum of all phases, unless
	// values are provided for L2 and L3, in which case this field represents
	// phase L1. Corresponds to the AvarMax attribute in the IEC 61850. ISO
	// 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumChargeReactivePower" Set it to nil to leave the field absent.
	MaxChargeReactivePower *Decimal
	// MaxChargeReactivePowerL2 is maxChargeReactivePower_L2, decimal, 0..1.
	// Spec: "Optional. Rated maximum absorbed reactive power, defined by
	// min(EV, EVSE), in vars on phase L2. Corresponds to the AvarMax attribute
	// in the IEC 61850. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumChargeReactivePower_L2" Set it to nil to leave the field absent.
	MaxChargeReactivePowerL2 *Decimal
	// MaxChargeReactivePowerL3 is maxChargeReactivePower_L3, decimal, 0..1.
	// Spec: "Optional. Rated maximum absorbed reactive power, defined by
	// min(EV, EVSE), in vars on phase L3. Corresponds to the AvarMax attribute
	// in the IEC 61850. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumChargeReactivePower_L3" Set it to nil to leave the field absent.
	MaxChargeReactivePowerL3 *Decimal
	// MinChargeReactivePower is minChargeReactivePower, decimal, 0..1. Spec:
	// "Optional. Rated minimum absorbed reactive power, defined by max(EV,
	// EVSE), in vars. This field represents the sum of all phases, unless
	// values are provided for L2 and L3, in which case this field represents
	// phase L1. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMinimumChargeReactivePower" Set it to nil to leave the field absent.
	MinChargeReactivePower *Decimal
	// MinChargeReactivePowerL2 is minChargeReactivePower_L2, decimal, 0..1.
	// Spec: "Optional. Rated minimum absorbed reactive power, defined by
	// max(EV, EVSE), in vars on phase L2. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType: EVMinimumChargeReactivePower_L2"
	// Set it to nil to leave the field absent.
	MinChargeReactivePowerL2 *Decimal
	// MinChargeReactivePowerL3 is minChargeReactivePower_L3, decimal, 0..1.
	// Spec: "Optional. Rated minimum absorbed reactive power, defined by
	// max(EV, EVSE), in vars on phase L3. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType: EVMinimumChargeReactivePower_L3"
	// Set it to nil to leave the field absent.
	MinChargeReactivePowerL3 *Decimal
	// MaxDischargeReactivePower is maxDischargeReactivePower, decimal, 0..1.
	// Spec: "Optional. Rated maximum injected reactive power, defined by
	// min(EV, EVSE), in vars. This field represents the sum of all phases,
	// unless values are provided for L2 and L3, in which case this field
	// represents phase L1. Corresponds to the IvarMax attribute in the IEC
	// 61850. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumDischargeReactivePower" Set it to nil to leave the field absent.
	MaxDischargeReactivePower *Decimal
	// MaxDischargeReactivePowerL2 is maxDischargeReactivePower_L2, decimal,
	// 0..1. Spec: "Optional. Rated maximum injected reactive power, defined by
	// min(EV, EVSE), in vars on phase L2. Corresponds to the IvarMax attribute
	// in the IEC 61850. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumDischargeReactivePower_L2" Set it to nil to leave the field
	// absent.
	MaxDischargeReactivePowerL2 *Decimal
	// MaxDischargeReactivePowerL3 is maxDischargeReactivePower_L3, decimal,
	// 0..1. Spec: "Optional. Rated maximum injected reactive power, defined by
	// min(EV, EVSE), in vars on phase L3. Corresponds to the IvarMax attribute
	// in the IEC 61850. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumDischargeReactivePower_L3" Set it to nil to leave the field
	// absent.
	MaxDischargeReactivePowerL3 *Decimal
	// MinDischargeReactivePower is minDischargeReactivePower, decimal, 0..1.
	// Spec: "Optional. Rated minimum injected reactive power, defined by
	// max(EV, EVSE), in vars. This field represents the sum of all phases,
	// unless values are provided for L2 and L3, in which case this field
	// represents phase L1. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType: EVMinimumDischargeReactivePower"
	// Set it to nil to leave the field absent.
	MinDischargeReactivePower *Decimal
	// MinDischargeReactivePowerL2 is minDischargeReactivePower_L2, decimal,
	// 0..1. Spec: "Optional. Rated minimum injected reactive power, defined by
	// max(EV, EVSE), in var on phase L2. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMinimumDischargeReactivePower_L2" Set it to nil to leave the field
	// absent.
	MinDischargeReactivePowerL2 *Decimal
	// MinDischargeReactivePowerL3 is minDischargeReactivePower_L3, decimal,
	// 0..1. Spec: "Optional. Rated minimum injected reactive power, defined by
	// max(EV, EVSE), in var on phase L3. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMinimumDischargeReactivePower_L3" Set it to nil to leave the field
	// absent.
	MinDischargeReactivePowerL3 *Decimal
	// NominalVoltage is nominalVoltage, decimal, 0..1. Spec: "Optional. Line
	// voltage supported by EVSE and EV. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType: EVNominalVoltage" Set it to nil
	// to leave the field absent.
	NominalVoltage *Decimal
	// NominalVoltageOffset is nominalVoltageOffset, decimal, 0..1. Spec:
	// "Optional. The nominal AC voltage (rms) offset between the Charging
	// Station’s electrical connection point and the utility’s point of common
	// coupling. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVNominalVoltageOffset" Set it to nil to leave the field absent.
	NominalVoltageOffset *Decimal
	// MaxNominalVoltage is maxNominalVoltage, decimal, 0..1. Spec: "Optional.
	// Maximum AC rms voltage, as defined by min(EV, EVSE) to operate with. ISO
	// 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumNominalVoltage" Set it to nil to leave the field absent.
	MaxNominalVoltage *Decimal
	// MinNominalVoltage is minNominalVoltage, decimal, 0..1. Spec: "Optional.
	// Minimum AC rms voltage, as defined by max(EV, EVSE) to operate with. ISO
	// 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMinimumNominalVoltage" Set it to nil to leave the field absent.
	MinNominalVoltage *Decimal
	// EvInverterManufacturer is evInverterManufacturer, string[0..50], 0..1.
	// Spec: "Optional. Manufacturer of the EV inverter. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType: EVInverterManufacturer" Set it
	// to nil to leave the field absent.
	EvInverterManufacturer *String50
	// EvInverterModel is evInverterModel, string[0..50], 0..1. Spec: "Optional.
	// Model name of the EV inverter. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType: EVInverterModel" Set it to nil
	// to leave the field absent.
	EvInverterModel *String50
	// EvInverterSerialNumber is evInverterSerialNumber, string[0..50], 0..1.
	// Spec: "Optional. Serial number of the EV inverter. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType: EVInverterSerialNumber" Set it
	// to nil to leave the field absent.
	EvInverterSerialNumber *String50
	// EvInverterSwVersion is evInverterSwVersion, string[0..50], 0..1. Spec:
	// "Optional. Software version of EV inverter. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType: EVInverterSwVersion" Set it to
	// nil to leave the field absent.
	EvInverterSwVersion *String50
	// EvInverterHwVersion is evInverterHwVersion, string[0..50], 0..1. Spec:
	// "Optional. Hardware version of EV inverter. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType: EVInverterHwVersion" Set it to
	// nil to leave the field absent.
	EvInverterHwVersion *String50
	// EvIslandingDetectionMethod is evIslandingDetectionMethod,
	// [IslandingDetectionEnumType], 0..* (section 3.54). Spec: "Optional. Type
	// of islanding detection method. Only mandatory when islanding detection is
	// required at the site, as set in the ISO 15118 Service Details
	// configuration. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVIslandingDetectionMethod" Set it to nil to leave the field absent; an
	// empty list also leaves it absent.
	EvIslandingDetectionMethod []IslandingDetectionEnumType
	// EvIslandingTripTime is evIslandingTripTime, decimal, 0..1. Spec:
	// "Optional. Time after which EV will trip if an island has been detected.
	// ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVIslandingTripTime" Set it to nil to leave the field absent.
	EvIslandingTripTime *Decimal
	// EvMaximumLevel1DCInjection is evMaximumLevel1DCInjection, decimal, 0..1.
	// Spec: "Optional. Maximum injected DC current allowed at level 1 charging.
	// ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumLevel1DCInjection" Set it to nil to leave the field absent.
	EvMaximumLevel1DCInjection *Decimal
	// EvDurationLevel1DCInjection is evDurationLevel1DCInjection, decimal,
	// 0..1. Spec: "Optional. Maximum allowed duration of DC injection at level
	// 1 charging. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVDurationLevel1DCInjection" Set it to nil to leave the field absent.
	EvDurationLevel1DCInjection *Decimal
	// EvMaximumLevel2DCInjection is evMaximumLevel2DCInjection, decimal, 0..1.
	// Spec: "Optional. Maximum injected DC current allowed at level 2 charging.
	// ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVMaximumLevel2DCInjection" Set it to nil to leave the field absent.
	EvMaximumLevel2DCInjection *Decimal
	// EvDurationLevel2DCInjection is evDurationLevel2DCInjection, decimal,
	// 0..1. Spec: "Optional. Maximum allowed duration of DC injection at level
	// 2 charging. ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVDurationLevel2DCInjection" Set it to nil to leave the field absent.
	EvDurationLevel2DCInjection *Decimal
	// EvReactiveSusceptance is evReactiveSusceptance, decimal, 0..1. Spec:
	// "Optional. Measure of the susceptibility of the circuit to reactance, in
	// Siemens (S). ISO 15118-20: DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVReactiveSusceptance" Set it to nil to leave the field absent.
	EvReactiveSusceptance *Decimal
	// EvSessionTotalDischargeEnergyAvailable is
	// evSessionTotalDischargeEnergyAvailable, decimal, 0..1. Spec: "Optional.
	// Total energy value, in Wh, that EV is allowed to provide during the
	// entire V2G session. The value is independent of the V2X Cycling area.
	// Once this value reaches the value of 0, the EV may block any attempt to
	// discharge in order to protect the battery health. ISO 15118-20:
	// DER_BPT_AC_CPDReqEnergyTransferModeType:
	// EVSessionTotalDischargeEnergyAvailable" Set it to nil to leave the field
	// absent.
	EvSessionTotalDischargeEnergyAvailable *Decimal
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// DERChargingParametersType is the OCPP 2.1 class DERChargingParametersType:
// "(2.1) DERChargingParametersType is used in ChargingNeedsType during an ISO
// 15118-20 session for AC_BPT_DER to report the inverter settings related to
// DER control that were agreed between EVSE and EV. Fields starting with "ev"
// contain values from the EV. Other fields contain a value that is supported
// by both EV and EVSE. DERChargingParametersType type is only relevant in case
// of an ISO 15118-20 AC_BPT_DER/AC_DER charging session."
//
// Fields: evSupportedDERControl ([DERControlEnumType], 0..*),
// evOverExcitedMaxDischargePower (decimal, 0..1), evOverExcitedPowerFactor
// (decimal, 0..1), evUnderExcitedMaxDischargePower (decimal, 0..1),
// evUnderExcitedPowerFactor (decimal, 0..1), maxApparentPower (decimal, 0..1),
// maxChargeApparentPower (decimal, 0..1), maxChargeApparentPower_L2 (decimal,
// 0..1), maxChargeApparentPower_L3 (decimal, 0..1), maxDischargeApparentPower
// (decimal, 0..1), maxDischargeApparentPower_L2 (decimal, 0..1),
// maxDischargeApparentPower_L3 (decimal, 0..1), maxChargeReactivePower
// (decimal, 0..1), maxChargeReactivePower_L2 (decimal, 0..1),
// maxChargeReactivePower_L3 (decimal, 0..1), minChargeReactivePower (decimal,
// 0..1), minChargeReactivePower_L2 (decimal, 0..1), minChargeReactivePower_L3
// (decimal, 0..1), maxDischargeReactivePower (decimal, 0..1),
// maxDischargeReactivePower_L2 (decimal, 0..1), maxDischargeReactivePower_L3
// (decimal, 0..1), minDischargeReactivePower (decimal, 0..1),
// minDischargeReactivePower_L2 (decimal, 0..1), minDischargeReactivePower_L3
// (decimal, 0..1), nominalVoltage (decimal, 0..1), nominalVoltageOffset
// (decimal, 0..1), maxNominalVoltage (decimal, 0..1), minNominalVoltage
// (decimal, 0..1), evInverterManufacturer (string[0..50], 0..1),
// evInverterModel (string[0..50], 0..1), evInverterSerialNumber
// (string[0..50], 0..1), evInverterSwVersion (string[0..50], 0..1),
// evInverterHwVersion (string[0..50], 0..1), evIslandingDetectionMethod
// ([IslandingDetectionEnumType], 0..*), evIslandingTripTime (decimal, 0..1),
// evMaximumLevel1DCInjection (decimal, 0..1), evDurationLevel1DCInjection
// (decimal, 0..1), evMaximumLevel2DCInjection (decimal, 0..1),
// evDurationLevel2DCInjection (decimal, 0..1), evReactiveSusceptance (decimal,
// 0..1), evSessionTotalDischargeEnergyAvailable (decimal, 0..1) and customData
// ([CustomDataType], 0..1).
//
// The zero value DERChargingParametersType{} is valid.
//
// DERChargingParametersType holds a list, so == does not compile for it.
// Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.34
// DERChargingParametersType.
type DERChargingParametersType struct {
	evSupportedDERControl                  []DERControlEnumType
	evOverExcitedMaxDischargePower         *Decimal
	evOverExcitedPowerFactor               *Decimal
	evUnderExcitedMaxDischargePower        *Decimal
	evUnderExcitedPowerFactor              *Decimal
	maxApparentPower                       *Decimal
	maxChargeApparentPower                 *Decimal
	maxChargeApparentPowerL2               *Decimal
	maxChargeApparentPowerL3               *Decimal
	maxDischargeApparentPower              *Decimal
	maxDischargeApparentPowerL2            *Decimal
	maxDischargeApparentPowerL3            *Decimal
	maxChargeReactivePower                 *Decimal
	maxChargeReactivePowerL2               *Decimal
	maxChargeReactivePowerL3               *Decimal
	minChargeReactivePower                 *Decimal
	minChargeReactivePowerL2               *Decimal
	minChargeReactivePowerL3               *Decimal
	maxDischargeReactivePower              *Decimal
	maxDischargeReactivePowerL2            *Decimal
	maxDischargeReactivePowerL3            *Decimal
	minDischargeReactivePower              *Decimal
	minDischargeReactivePowerL2            *Decimal
	minDischargeReactivePowerL3            *Decimal
	nominalVoltage                         *Decimal
	nominalVoltageOffset                   *Decimal
	maxNominalVoltage                      *Decimal
	minNominalVoltage                      *Decimal
	evInverterManufacturer                 *String50
	evInverterModel                        *String50
	evInverterSerialNumber                 *String50
	evInverterSwVersion                    *String50
	evInverterHwVersion                    *String50
	evIslandingDetectionMethod             []IslandingDetectionEnumType
	evIslandingTripTime                    *Decimal
	evMaximumLevel1DCInjection             *Decimal
	evDurationLevel1DCInjection            *Decimal
	evMaximumLevel2DCInjection             *Decimal
	evDurationLevel2DCInjection            *Decimal
	evReactiveSusceptance                  *Decimal
	evSessionTotalDischargeEnergyAvailable *Decimal
	customData                             *CustomDataType
}

// NewDERChargingParametersType creates a new [DERChargingParametersType] from
// validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Each item of EvSupportedDERControl is a [DERControlEnumType] value
//     (section 3.33). The Field of each error is "evSupportedDERControl[i]".
//   - Each item of EvIslandingDetectionMethod is an
//     [IslandingDetectionEnumType] value (section 3.54). The Field of each
//     error is "evIslandingDetectionMethod[i]".
//   - Each decimal field, when set, is greater than or equal to zero (section
//     2.34). A negative value wraps [ErrInvalidValue].
//
//nolint:funlen,revive // One line for each field of the class.
func NewDERChargingParametersType(
	fields DERChargingParametersTypeFields,
) (DERChargingParametersType, error) {
	derChargingParameters := DERChargingParametersType{
		evSupportedDERControl: cloneList(
			fields.EvSupportedDERControl,
		),
		evOverExcitedMaxDischargePower: copyPointer(
			fields.EvOverExcitedMaxDischargePower,
		),
		evOverExcitedPowerFactor: copyPointer(
			fields.EvOverExcitedPowerFactor,
		),
		evUnderExcitedMaxDischargePower: copyPointer(
			fields.EvUnderExcitedMaxDischargePower,
		),
		evUnderExcitedPowerFactor: copyPointer(
			fields.EvUnderExcitedPowerFactor,
		),
		maxApparentPower: copyPointer(
			fields.MaxApparentPower,
		),
		maxChargeApparentPower: copyPointer(
			fields.MaxChargeApparentPower,
		),
		maxChargeApparentPowerL2: copyPointer(
			fields.MaxChargeApparentPowerL2,
		),
		maxChargeApparentPowerL3: copyPointer(
			fields.MaxChargeApparentPowerL3,
		),
		maxDischargeApparentPower: copyPointer(
			fields.MaxDischargeApparentPower,
		),
		maxDischargeApparentPowerL2: copyPointer(
			fields.MaxDischargeApparentPowerL2,
		),
		maxDischargeApparentPowerL3: copyPointer(
			fields.MaxDischargeApparentPowerL3,
		),
		maxChargeReactivePower: copyPointer(
			fields.MaxChargeReactivePower,
		),
		maxChargeReactivePowerL2: copyPointer(
			fields.MaxChargeReactivePowerL2,
		),
		maxChargeReactivePowerL3: copyPointer(
			fields.MaxChargeReactivePowerL3,
		),
		minChargeReactivePower: copyPointer(
			fields.MinChargeReactivePower,
		),
		minChargeReactivePowerL2: copyPointer(
			fields.MinChargeReactivePowerL2,
		),
		minChargeReactivePowerL3: copyPointer(
			fields.MinChargeReactivePowerL3,
		),
		maxDischargeReactivePower: copyPointer(
			fields.MaxDischargeReactivePower,
		),
		maxDischargeReactivePowerL2: copyPointer(
			fields.MaxDischargeReactivePowerL2,
		),
		maxDischargeReactivePowerL3: copyPointer(
			fields.MaxDischargeReactivePowerL3,
		),
		minDischargeReactivePower: copyPointer(
			fields.MinDischargeReactivePower,
		),
		minDischargeReactivePowerL2: copyPointer(
			fields.MinDischargeReactivePowerL2,
		),
		minDischargeReactivePowerL3: copyPointer(
			fields.MinDischargeReactivePowerL3,
		),
		nominalVoltage: copyPointer(
			fields.NominalVoltage,
		),
		nominalVoltageOffset: copyPointer(
			fields.NominalVoltageOffset,
		),
		maxNominalVoltage: copyPointer(
			fields.MaxNominalVoltage,
		),
		minNominalVoltage: copyPointer(
			fields.MinNominalVoltage,
		),
		evInverterManufacturer: copyPointer(
			fields.EvInverterManufacturer,
		),
		evInverterModel: copyPointer(
			fields.EvInverterModel,
		),
		evInverterSerialNumber: copyPointer(
			fields.EvInverterSerialNumber,
		),
		evInverterSwVersion: copyPointer(
			fields.EvInverterSwVersion,
		),
		evInverterHwVersion: copyPointer(
			fields.EvInverterHwVersion,
		),
		evIslandingDetectionMethod: cloneList(
			fields.EvIslandingDetectionMethod,
		),
		evIslandingTripTime: copyPointer(
			fields.EvIslandingTripTime,
		),
		evMaximumLevel1DCInjection: copyPointer(
			fields.EvMaximumLevel1DCInjection,
		),
		evDurationLevel1DCInjection: copyPointer(
			fields.EvDurationLevel1DCInjection,
		),
		evMaximumLevel2DCInjection: copyPointer(
			fields.EvMaximumLevel2DCInjection,
		),
		evDurationLevel2DCInjection: copyPointer(
			fields.EvDurationLevel2DCInjection,
		),
		evReactiveSusceptance: copyPointer(
			fields.EvReactiveSusceptance,
		),
		evSessionTotalDischargeEnergyAvailable: copyPointer(
			fields.EvSessionTotalDischargeEnergyAvailable,
		),
		customData: copyPointer(fields.CustomData),
	}

	err := derChargingParameters.validate()
	if err != nil {
		return DERChargingParametersType{}, err
	}

	return derChargingParameters, nil
}

// EvSupportedDERControl returns a copy of evSupportedDERControl (section
// 2.34), or nil if the field is absent. A change to the returned slice does
// not change the [DERChargingParametersType].
func (d DERChargingParametersType) EvSupportedDERControl() []DERControlEnumType {
	return slices.Clone(d.evSupportedDERControl)
}

// EvOverExcitedMaxDischargePower returns a copy of
// evOverExcitedMaxDischargePower (section 2.34), or nil if the field is
// absent.
func (d DERChargingParametersType) EvOverExcitedMaxDischargePower() *Decimal {
	return copyPointer(d.evOverExcitedMaxDischargePower)
}

// EvOverExcitedPowerFactor returns a copy of evOverExcitedPowerFactor (section
// 2.34), or nil if the field is absent.
func (d DERChargingParametersType) EvOverExcitedPowerFactor() *Decimal {
	return copyPointer(d.evOverExcitedPowerFactor)
}

// EvUnderExcitedMaxDischargePower returns a copy of
// evUnderExcitedMaxDischargePower (section 2.34), or nil if the field is
// absent.
func (d DERChargingParametersType) EvUnderExcitedMaxDischargePower() *Decimal {
	return copyPointer(d.evUnderExcitedMaxDischargePower)
}

// EvUnderExcitedPowerFactor returns a copy of evUnderExcitedPowerFactor
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) EvUnderExcitedPowerFactor() *Decimal {
	return copyPointer(d.evUnderExcitedPowerFactor)
}

// MaxApparentPower returns a copy of maxApparentPower (section 2.34), or nil
// if the field is absent.
func (d DERChargingParametersType) MaxApparentPower() *Decimal {
	return copyPointer(d.maxApparentPower)
}

// MaxChargeApparentPower returns a copy of maxChargeApparentPower (section
// 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MaxChargeApparentPower() *Decimal {
	return copyPointer(d.maxChargeApparentPower)
}

// MaxChargeApparentPowerL2 returns a copy of maxChargeApparentPower_L2
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MaxChargeApparentPowerL2() *Decimal {
	return copyPointer(d.maxChargeApparentPowerL2)
}

// MaxChargeApparentPowerL3 returns a copy of maxChargeApparentPower_L3
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MaxChargeApparentPowerL3() *Decimal {
	return copyPointer(d.maxChargeApparentPowerL3)
}

// MaxDischargeApparentPower returns a copy of maxDischargeApparentPower
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MaxDischargeApparentPower() *Decimal {
	return copyPointer(d.maxDischargeApparentPower)
}

// MaxDischargeApparentPowerL2 returns a copy of maxDischargeApparentPower_L2
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MaxDischargeApparentPowerL2() *Decimal {
	return copyPointer(d.maxDischargeApparentPowerL2)
}

// MaxDischargeApparentPowerL3 returns a copy of maxDischargeApparentPower_L3
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MaxDischargeApparentPowerL3() *Decimal {
	return copyPointer(d.maxDischargeApparentPowerL3)
}

// MaxChargeReactivePower returns a copy of maxChargeReactivePower (section
// 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MaxChargeReactivePower() *Decimal {
	return copyPointer(d.maxChargeReactivePower)
}

// MaxChargeReactivePowerL2 returns a copy of maxChargeReactivePower_L2
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MaxChargeReactivePowerL2() *Decimal {
	return copyPointer(d.maxChargeReactivePowerL2)
}

// MaxChargeReactivePowerL3 returns a copy of maxChargeReactivePower_L3
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MaxChargeReactivePowerL3() *Decimal {
	return copyPointer(d.maxChargeReactivePowerL3)
}

// MinChargeReactivePower returns a copy of minChargeReactivePower (section
// 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MinChargeReactivePower() *Decimal {
	return copyPointer(d.minChargeReactivePower)
}

// MinChargeReactivePowerL2 returns a copy of minChargeReactivePower_L2
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MinChargeReactivePowerL2() *Decimal {
	return copyPointer(d.minChargeReactivePowerL2)
}

// MinChargeReactivePowerL3 returns a copy of minChargeReactivePower_L3
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MinChargeReactivePowerL3() *Decimal {
	return copyPointer(d.minChargeReactivePowerL3)
}

// MaxDischargeReactivePower returns a copy of maxDischargeReactivePower
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MaxDischargeReactivePower() *Decimal {
	return copyPointer(d.maxDischargeReactivePower)
}

// MaxDischargeReactivePowerL2 returns a copy of maxDischargeReactivePower_L2
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MaxDischargeReactivePowerL2() *Decimal {
	return copyPointer(d.maxDischargeReactivePowerL2)
}

// MaxDischargeReactivePowerL3 returns a copy of maxDischargeReactivePower_L3
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MaxDischargeReactivePowerL3() *Decimal {
	return copyPointer(d.maxDischargeReactivePowerL3)
}

// MinDischargeReactivePower returns a copy of minDischargeReactivePower
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MinDischargeReactivePower() *Decimal {
	return copyPointer(d.minDischargeReactivePower)
}

// MinDischargeReactivePowerL2 returns a copy of minDischargeReactivePower_L2
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MinDischargeReactivePowerL2() *Decimal {
	return copyPointer(d.minDischargeReactivePowerL2)
}

// MinDischargeReactivePowerL3 returns a copy of minDischargeReactivePower_L3
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) MinDischargeReactivePowerL3() *Decimal {
	return copyPointer(d.minDischargeReactivePowerL3)
}

// NominalVoltage returns a copy of nominalVoltage (section 2.34), or nil if
// the field is absent.
func (d DERChargingParametersType) NominalVoltage() *Decimal {
	return copyPointer(d.nominalVoltage)
}

// NominalVoltageOffset returns a copy of nominalVoltageOffset (section 2.34),
// or nil if the field is absent.
func (d DERChargingParametersType) NominalVoltageOffset() *Decimal {
	return copyPointer(d.nominalVoltageOffset)
}

// MaxNominalVoltage returns a copy of maxNominalVoltage (section 2.34), or nil
// if the field is absent.
func (d DERChargingParametersType) MaxNominalVoltage() *Decimal {
	return copyPointer(d.maxNominalVoltage)
}

// MinNominalVoltage returns a copy of minNominalVoltage (section 2.34), or nil
// if the field is absent.
func (d DERChargingParametersType) MinNominalVoltage() *Decimal {
	return copyPointer(d.minNominalVoltage)
}

// EvInverterManufacturer returns a copy of evInverterManufacturer (section
// 2.34), or nil if the field is absent.
func (d DERChargingParametersType) EvInverterManufacturer() *String50 {
	return copyPointer(d.evInverterManufacturer)
}

// EvInverterModel returns a copy of evInverterModel (section 2.34), or nil if
// the field is absent.
func (d DERChargingParametersType) EvInverterModel() *String50 {
	return copyPointer(d.evInverterModel)
}

// EvInverterSerialNumber returns a copy of evInverterSerialNumber (section
// 2.34), or nil if the field is absent.
func (d DERChargingParametersType) EvInverterSerialNumber() *String50 {
	return copyPointer(d.evInverterSerialNumber)
}

// EvInverterSwVersion returns a copy of evInverterSwVersion (section 2.34), or
// nil if the field is absent.
func (d DERChargingParametersType) EvInverterSwVersion() *String50 {
	return copyPointer(d.evInverterSwVersion)
}

// EvInverterHwVersion returns a copy of evInverterHwVersion (section 2.34), or
// nil if the field is absent.
func (d DERChargingParametersType) EvInverterHwVersion() *String50 {
	return copyPointer(d.evInverterHwVersion)
}

// EvIslandingDetectionMethod returns a copy of evIslandingDetectionMethod
// (section 2.34), or nil if the field is absent. A change to the returned
// slice does not change the [DERChargingParametersType].
func (d DERChargingParametersType) EvIslandingDetectionMethod() []IslandingDetectionEnumType {
	return slices.Clone(d.evIslandingDetectionMethod)
}

// EvIslandingTripTime returns a copy of evIslandingTripTime (section 2.34), or
// nil if the field is absent.
func (d DERChargingParametersType) EvIslandingTripTime() *Decimal {
	return copyPointer(d.evIslandingTripTime)
}

// EvMaximumLevel1DCInjection returns a copy of evMaximumLevel1DCInjection
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) EvMaximumLevel1DCInjection() *Decimal {
	return copyPointer(d.evMaximumLevel1DCInjection)
}

// EvDurationLevel1DCInjection returns a copy of evDurationLevel1DCInjection
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) EvDurationLevel1DCInjection() *Decimal {
	return copyPointer(d.evDurationLevel1DCInjection)
}

// EvMaximumLevel2DCInjection returns a copy of evMaximumLevel2DCInjection
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) EvMaximumLevel2DCInjection() *Decimal {
	return copyPointer(d.evMaximumLevel2DCInjection)
}

// EvDurationLevel2DCInjection returns a copy of evDurationLevel2DCInjection
// (section 2.34), or nil if the field is absent.
func (d DERChargingParametersType) EvDurationLevel2DCInjection() *Decimal {
	return copyPointer(d.evDurationLevel2DCInjection)
}

// EvReactiveSusceptance returns a copy of evReactiveSusceptance (section
// 2.34), or nil if the field is absent.
func (d DERChargingParametersType) EvReactiveSusceptance() *Decimal {
	return copyPointer(d.evReactiveSusceptance)
}

// EvSessionTotalDischargeEnergyAvailable returns a copy of
// evSessionTotalDischargeEnergyAvailable (section 2.34), or nil if the field
// is absent.
func (d DERChargingParametersType) EvSessionTotalDischargeEnergyAvailable() *Decimal {
	return copyPointer(d.evSessionTotalDischargeEnergyAvailable)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (d DERChargingParametersType) CustomData() *CustomDataType {
	return copyPointer(d.customData)
}

// String returns a text form of the [DERChargingParametersType] for debugging.
// It lists each field that is set, in spec order, under its spec field name,
// and a list only by its length. For example:
//
//	DERChargingParametersType{evSupportedDERControl: [2 items],
//		maxApparentPower: 11000, nominalVoltage: 230}
//
// The format may change between releases; do not parse it.
//
//nolint:funlen,revive // One line for each field of the class.
func (d DERChargingParametersType) String() string {
	text := newClassText("DERChargingParametersType")
	text.list("evSupportedDERControl", len(d.evSupportedDERControl))
	addOptional(
		text,
		"evOverExcitedMaxDischargePower",
		d.evOverExcitedMaxDischargePower,
	)
	addOptional(text, "evOverExcitedPowerFactor", d.evOverExcitedPowerFactor)
	addOptional(
		text,
		"evUnderExcitedMaxDischargePower",
		d.evUnderExcitedMaxDischargePower,
	)
	addOptional(text, "evUnderExcitedPowerFactor", d.evUnderExcitedPowerFactor)
	addOptional(text, "maxApparentPower", d.maxApparentPower)
	addOptional(text, "maxChargeApparentPower", d.maxChargeApparentPower)
	addOptional(text, "maxChargeApparentPower_L2", d.maxChargeApparentPowerL2)
	addOptional(text, "maxChargeApparentPower_L3", d.maxChargeApparentPowerL3)
	addOptional(text, "maxDischargeApparentPower", d.maxDischargeApparentPower)
	addOptional(
		text, "maxDischargeApparentPower_L2", d.maxDischargeApparentPowerL2,
	)
	addOptional(
		text, "maxDischargeApparentPower_L3", d.maxDischargeApparentPowerL3,
	)
	addOptional(text, "maxChargeReactivePower", d.maxChargeReactivePower)
	addOptional(text, "maxChargeReactivePower_L2", d.maxChargeReactivePowerL2)
	addOptional(text, "maxChargeReactivePower_L3", d.maxChargeReactivePowerL3)
	addOptional(text, "minChargeReactivePower", d.minChargeReactivePower)
	addOptional(text, "minChargeReactivePower_L2", d.minChargeReactivePowerL2)
	addOptional(text, "minChargeReactivePower_L3", d.minChargeReactivePowerL3)
	addOptional(text, "maxDischargeReactivePower", d.maxDischargeReactivePower)
	addOptional(
		text, "maxDischargeReactivePower_L2", d.maxDischargeReactivePowerL2,
	)
	addOptional(
		text, "maxDischargeReactivePower_L3", d.maxDischargeReactivePowerL3,
	)
	addOptional(text, "minDischargeReactivePower", d.minDischargeReactivePower)
	addOptional(
		text, "minDischargeReactivePower_L2", d.minDischargeReactivePowerL2,
	)
	addOptional(
		text, "minDischargeReactivePower_L3", d.minDischargeReactivePowerL3,
	)
	addOptional(text, "nominalVoltage", d.nominalVoltage)
	addOptional(text, "nominalVoltageOffset", d.nominalVoltageOffset)
	addOptional(text, "maxNominalVoltage", d.maxNominalVoltage)
	addOptional(text, "minNominalVoltage", d.minNominalVoltage)
	addOptional(text, "evInverterManufacturer", d.evInverterManufacturer)
	addOptional(text, "evInverterModel", d.evInverterModel)
	addOptional(text, "evInverterSerialNumber", d.evInverterSerialNumber)
	addOptional(text, "evInverterSwVersion", d.evInverterSwVersion)
	addOptional(text, "evInverterHwVersion", d.evInverterHwVersion)
	text.list("evIslandingDetectionMethod", len(d.evIslandingDetectionMethod))
	addOptional(text, "evIslandingTripTime", d.evIslandingTripTime)
	addOptional(
		text, "evMaximumLevel1DCInjection", d.evMaximumLevel1DCInjection,
	)
	addOptional(
		text, "evDurationLevel1DCInjection", d.evDurationLevel1DCInjection,
	)
	addOptional(
		text, "evMaximumLevel2DCInjection", d.evMaximumLevel2DCInjection,
	)
	addOptional(
		text, "evDurationLevel2DCInjection", d.evDurationLevel2DCInjection,
	)
	addOptional(text, "evReactiveSusceptance", d.evReactiveSusceptance)
	addOptional(
		text,
		"evSessionTotalDischargeEnergyAvailable",
		d.evSessionTotalDischargeEnergyAvailable,
	)
	addOptional(text, "customData", d.customData)

	return text.String()
}

// validate reports whether the [DERChargingParametersType] meets the rules of
// section 2.34 and of the sections of its fields. It returns nil for every
// value from [NewDERChargingParametersType]. validate never panics.
//
//nolint:funlen,revive // One line for each field of the class.
func (d DERChargingParametersType) validate() error {
	return errors.Join(
		enumItems(
			"evSupportedDERControl",
			"DERControlEnumType",
			d.evSupportedDERControl,
			"Enumerations 3.33",
		),
		enumItems(
			"evIslandingDetectionMethod",
			"IslandingDetectionEnumType",
			d.evIslandingDetectionMethod,
			"Enumerations 3.54",
		),
		nonNegativeDecimals(
			derChargingParametersNonNegativeRule,
			derChargingParametersSection,
			decimalField{
				"evOverExcitedMaxDischargePower",
				d.evOverExcitedMaxDischargePower,
			},
			decimalField{
				"evOverExcitedPowerFactor",
				d.evOverExcitedPowerFactor,
			},
			decimalField{
				"evUnderExcitedMaxDischargePower",
				d.evUnderExcitedMaxDischargePower,
			},
			decimalField{
				"evUnderExcitedPowerFactor",
				d.evUnderExcitedPowerFactor,
			},
			decimalField{"maxApparentPower", d.maxApparentPower},
			decimalField{"maxChargeApparentPower", d.maxChargeApparentPower},
			decimalField{
				"maxChargeApparentPower_L2",
				d.maxChargeApparentPowerL2,
			},
			decimalField{
				"maxChargeApparentPower_L3",
				d.maxChargeApparentPowerL3,
			},
			decimalField{
				"maxDischargeApparentPower",
				d.maxDischargeApparentPower,
			},
			decimalField{
				"maxDischargeApparentPower_L2",
				d.maxDischargeApparentPowerL2,
			},
			decimalField{
				"maxDischargeApparentPower_L3",
				d.maxDischargeApparentPowerL3,
			},
			decimalField{"maxChargeReactivePower", d.maxChargeReactivePower},
			decimalField{
				"maxChargeReactivePower_L2",
				d.maxChargeReactivePowerL2,
			},
			decimalField{
				"maxChargeReactivePower_L3",
				d.maxChargeReactivePowerL3,
			},
			decimalField{"minChargeReactivePower", d.minChargeReactivePower},
			decimalField{
				"minChargeReactivePower_L2",
				d.minChargeReactivePowerL2,
			},
			decimalField{
				"minChargeReactivePower_L3",
				d.minChargeReactivePowerL3,
			},
			decimalField{
				"maxDischargeReactivePower",
				d.maxDischargeReactivePower,
			},
			decimalField{
				"maxDischargeReactivePower_L2",
				d.maxDischargeReactivePowerL2,
			},
			decimalField{
				"maxDischargeReactivePower_L3",
				d.maxDischargeReactivePowerL3,
			},
			decimalField{
				"minDischargeReactivePower",
				d.minDischargeReactivePower,
			},
			decimalField{
				"minDischargeReactivePower_L2",
				d.minDischargeReactivePowerL2,
			},
			decimalField{
				"minDischargeReactivePower_L3",
				d.minDischargeReactivePowerL3,
			},
			decimalField{"nominalVoltage", d.nominalVoltage},
			decimalField{"nominalVoltageOffset", d.nominalVoltageOffset},
			decimalField{"maxNominalVoltage", d.maxNominalVoltage},
			decimalField{"minNominalVoltage", d.minNominalVoltage},
			decimalField{"evIslandingTripTime", d.evIslandingTripTime},
			decimalField{
				"evMaximumLevel1DCInjection",
				d.evMaximumLevel1DCInjection,
			},
			decimalField{
				"evDurationLevel1DCInjection",
				d.evDurationLevel1DCInjection,
			},
			decimalField{
				"evMaximumLevel2DCInjection",
				d.evMaximumLevel2DCInjection,
			},
			decimalField{
				"evDurationLevel2DCInjection",
				d.evDurationLevel2DCInjection,
			},
			decimalField{"evReactiveSusceptance", d.evReactiveSusceptance},
			decimalField{
				"evSessionTotalDischargeEnergyAvailable",
				d.evSessionTotalDischargeEnergyAvailable,
			},
		),
	)
}
