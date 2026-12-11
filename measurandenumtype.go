package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = MeasurandEnumType("")

// MeasurandEnumType is the OCPP 2.1 enumeration MeasurandEnumType: "Allowable
// values of the optional "measurand" field of a Value element, as used in
// MeterValuesRequest and TransactionEventRequest with eventTypes Started,
// Ended and Updated. Default value of "measurand" is always
// "Energy.Active.Import.Register". Note 1: Two measurands (Current.Offered and
// Power.Offered) are available that are strictly speaking no measured values.
// They indicate the maximum amount of current/power that is being offered to
// the EV and are intended for use in smart charging applications. The
// measurands with .Setpoint are not measured values, but are a value that
// should be followed as closely as possible. Note 2: Import is energy flow
// from the Grid to the Charging Station, EV or other load. Export is energy
// flow from the EV to the Charging Station and/or from the Charging Station to
// the Grid. Except in the case of a meter replacement, all "Register" values
// relating to a single charging transaction, or a non-transactional consumer
// (e.g. Charging Station internal power supply, overall supply) MUST be
// monotonically increasing in time. Note 3: The actual quantity of energy
// corresponding to a reported ".Register" value is computed as the register
// value in question minus the register value recorded/reported at the start of
// the transaction or other relevant starting reference point in time. For
// improved auditability, ".Register" values SHOULD be reported exactly as they
// are directly read from a non-volatile register in the electrical metering
// hardware, and SHOULD NOT be re-based to zero at the start of transactions.
// This allows any "missing energy" between sequential transactions, due to
// hardware fault, meter replacement, mis-wiring, fraud, etc. to be identified,
// by allowing the CSMS to confirm that the starting register value of any
// transaction is identical to the finishing register value of the preceding
// transaction on the same connector. Note 4: Measurands that have a direction
// as part of the name (.Import or .Export) have non-negative values.
// Measurands with .Setpoint, .Net or .Residual in the name can have negative
// values. Note 5: Measurands starting with Display represent the optional ISO
// 15118-20 DisplayParameters."
//
// Part 2 says that MeasurandEnumType is used by: Common:SampledValueType.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.59
// MeasurandEnumType.
type MeasurandEnumType string

// [MeasurandEnumType] values, as defined in OCPP 2.1 Edition 2, Part 2,
// Enumerations, section 3.59.
const (
	// MeasurandEnumTypeCurrentExport is "Current.Export": "Instantaneous
	// current flow from EV"
	MeasurandEnumTypeCurrentExport MeasurandEnumType = "Current.Export"
	// MeasurandEnumTypeCurrentExportOffered is "Current.Export.Offered":
	// "(2.1) Maximum current EV is offered to export. Min(EV, EVSE)"
	MeasurandEnumTypeCurrentExportOffered MeasurandEnumType = "Current.Export.Offered"
	// MeasurandEnumTypeCurrentExportMinimum is "Current.Export.Minimum":
	// "(2.1) Minimum current EV can discharge with. Max(EV, EVSE)"
	MeasurandEnumTypeCurrentExportMinimum MeasurandEnumType = "Current.Export.Minimum"
	// MeasurandEnumTypeCurrentImport is "Current.Import": "Instantaneous
	// current flow to EV"
	MeasurandEnumTypeCurrentImport MeasurandEnumType = "Current.Import"
	// MeasurandEnumTypeCurrentImportOffered is "Current.Import.Offered":
	// "(2.1) Maximum current offered to EV."
	MeasurandEnumTypeCurrentImportOffered MeasurandEnumType = "Current.Import.Offered"
	// MeasurandEnumTypeCurrentImportMinimum is "Current.Import.Minimum":
	// "(2.1) Minimum current EV can be charged with. Max(EV, EVSE)."
	MeasurandEnumTypeCurrentImportMinimum MeasurandEnumType = "Current.Import.Minimum"
	// MeasurandEnumTypeCurrentOffered is "Current.Offered": "Maximum current
	// offered to EV. Synonymous to Current.Import.Offered."
	MeasurandEnumTypeCurrentOffered MeasurandEnumType = "Current.Offered"
	// MeasurandEnumTypeDisplayPresentSOC is "Display.PresentSOC": "(2.1)
	// Current state of charge of the EV battery."
	MeasurandEnumTypeDisplayPresentSOC MeasurandEnumType = "Display.PresentSOC"
	// MeasurandEnumTypeDisplayMinimumSOC is "Display.MinimumSOC": "(2.1)
	// Minimum State of Charge EV needs after charging of the EV battery the EV
	// to keep throughout the charging session."
	MeasurandEnumTypeDisplayMinimumSOC MeasurandEnumType = "Display.MinimumSOC"
	// MeasurandEnumTypeDisplayTargetSOC is "Display.TargetSOC": "(2.1) Target
	// State of Charge of the EV battery EV needs after charging."
	MeasurandEnumTypeDisplayTargetSOC MeasurandEnumType = "Display.TargetSOC"
	// MeasurandEnumTypeDisplayMaximumSOC is "Display.MaximumSOC": "(2.1) The
	// SOC at which the EV will prohibit any further charging."
	MeasurandEnumTypeDisplayMaximumSOC MeasurandEnumType = "Display.MaximumSOC"
	// MeasurandEnumTypeDisplayRemainingTimeToMinimumSOC is
	// "Display.RemainingTimeToMinimumSOC": "(2.1) The remaining time it takes
	// to reach the minimum SOC. It is communicated as the offset in seconds
	// from the point in time this value was received from EV."
	MeasurandEnumTypeDisplayRemainingTimeToMinimumSOC MeasurandEnumType = "Display.RemainingTimeToMinimumSOC"
	// MeasurandEnumTypeDisplayRemainingTimeToTargetSOC is
	// "Display.RemainingTimeToTargetSOC": "(2.1) The remaining time it takes
	// to reach the TargetSOC. It is communicated as the offset in seconds from
	// the point in time this value was received from EV."
	MeasurandEnumTypeDisplayRemainingTimeToTargetSOC MeasurandEnumType = "Display.RemainingTimeToTargetSOC"
	// MeasurandEnumTypeDisplayRemainingTimeToMaximumSOC is
	// "Display.RemainingTimeToMaximumSOC": "(2.1) The remaining time it takes
	// to reach the maximum SOC. It is communicated as the offset in seconds
	// from the point in time this value was received from EV."
	MeasurandEnumTypeDisplayRemainingTimeToMaximumSOC MeasurandEnumType = "Display.RemainingTimeToMaximumSOC"
	// MeasurandEnumTypeDisplayChargingComplete is "Display.ChargingComplete":
	// "(2.1) Indication if the charging is complete from EV point of view
	// (value = 1)."
	MeasurandEnumTypeDisplayChargingComplete MeasurandEnumType = "Display.ChargingComplete"
	// MeasurandEnumTypeDisplayBatteryEnergyCapacity is
	// "Display.BatteryEnergyCapacity": "(2.1) The calculated amount of
	// electrical Energy in Wh stored in the battery when the displayed SOC
	// equals 100 %."
	MeasurandEnumTypeDisplayBatteryEnergyCapacity MeasurandEnumType = "Display.BatteryEnergyCapacity"
	// MeasurandEnumTypeDisplayInletHot is "Display.InletHot": "(2.1) Inlet
	// temperature too high to accept specific operating condition."
	MeasurandEnumTypeDisplayInletHot MeasurandEnumType = "Display.InletHot"
	// MeasurandEnumTypeEnergyActiveExportInterval is
	// "Energy.Active.Export.Interval": "Absolute amount of "active electrical
	// energy" (Wh or kWh) exported (to the grid) during an associated time
	// "interval", specified by a Metervalues ReadingContext, and applicable
	// interval duration configuration values (in seconds) for
	// ClockAlignedDataInterval and TxnMeterValueSampleInterval."
	MeasurandEnumTypeEnergyActiveExportInterval MeasurandEnumType = "Energy.Active.Export.Interval"
	// MeasurandEnumTypeEnergyActiveExportRegister is
	// "Energy.Active.Export.Register": "Numerical value read from the "active
	// electrical energy" (Wh or kWh) register of the (most authoritative)
	// electrical meter measuring energy exported (to the grid)."
	MeasurandEnumTypeEnergyActiveExportRegister MeasurandEnumType = "Energy.Active.Export.Register"
	// MeasurandEnumTypeEnergyActiveImportInterval is
	// "Energy.Active.Import.Interval": "Absolute amount of "active electrical
	// energy" (Wh or kWh) imported (from the grid supply) during an associated
	// time "interval", specified by a Metervalues ReadingContext, and
	// applicable interval duration configuration values (in seconds) for
	// ClockAlignedDataInterval and TxnMeterValueSampleInterval."
	MeasurandEnumTypeEnergyActiveImportInterval MeasurandEnumType = "Energy.Active.Import.Interval"
	// MeasurandEnumTypeEnergyActiveImportRegister is
	// "Energy.Active.Import.Register": "Numerical value read from the "active
	// electrical energy" (Wh or kWh) register of the (most authoritative)
	// electrical meter measuring energy imported (from the grid supply)."
	MeasurandEnumTypeEnergyActiveImportRegister MeasurandEnumType = "Energy.Active.Import.Register"
	// MeasurandEnumTypeEnergyActiveImportCableLoss is
	// "Energy.Active.Import.CableLoss": "(2.1) Calculated energy loss after
	// energy meter. Will be reset to 0 at start of transaction. Unit is Wh."
	MeasurandEnumTypeEnergyActiveImportCableLoss MeasurandEnumType = "Energy.Active.Import.CableLoss"
	// MeasurandEnumTypeEnergyActiveImportLocalGenerationRegister is
	// "Energy.Active.Import.LocalGeneration.Register": "(2.1) Cumulative
	// amount of imported energy that was from local generation. Value will be
	// cumulative during a transaction, but is allowed to be reset to 0 at
	// start of a transaction."
	MeasurandEnumTypeEnergyActiveImportLocalGenerationRegister MeasurandEnumType = "Energy.Active.Import.LocalGeneration.Register"
	// MeasurandEnumTypeEnergyActiveNet is "Energy.Active.Net": "Numerical
	// value read from the “net active electrical energy" (Wh or kWh)
	// register."
	MeasurandEnumTypeEnergyActiveNet MeasurandEnumType = "Energy.Active.Net"
	// MeasurandEnumTypeEnergyActiveSetpointInterval is
	// "Energy.Active.Setpoint.Interval": "(2.1) Energy during interval when
	// Setpoint would be followed exactly, as calculated by Charging Station.
	// Relevant when Setpoint changes frequently during an interval as result
	// of LocalLoadBalancing or LocalFrequencyControl. Can be negative if
	// energy was exported."
	MeasurandEnumTypeEnergyActiveSetpointInterval MeasurandEnumType = "Energy.Active.Setpoint.Interval"
	// MeasurandEnumTypeEnergyApparentExport is "Energy.Apparent.Export":
	// "Numerical value read from the "apparent electrical export energy" (VAh
	// or kVAh) register."
	MeasurandEnumTypeEnergyApparentExport MeasurandEnumType = "Energy.Apparent.Export"
	// MeasurandEnumTypeEnergyApparentImport is "Energy.Apparent.Import":
	// "Numerical value read from the "apparent electrical import energy" (VAh
	// or kVAh) register."
	MeasurandEnumTypeEnergyApparentImport MeasurandEnumType = "Energy.Apparent.Import"
	// MeasurandEnumTypeEnergyApparentNet is "Energy.Apparent.Net": "Numerical
	// value read from the "apparent electrical energy" (VAh or kVAh)
	// register."
	MeasurandEnumTypeEnergyApparentNet MeasurandEnumType = "Energy.Apparent.Net"
	// MeasurandEnumTypeEnergyReactiveExportInterval is
	// "Energy.Reactive.Export.Interval": "Absolute amount of "reactive
	// electrical energy" (varh or kvarh) exported (to the grid) during an
	// associated time "interval", specified by a Metervalues ReadingContext,
	// and applicable interval duration configuration values (in seconds) for
	// ClockAlignedDataInterval and TxnMeterValueSampleInterval."
	MeasurandEnumTypeEnergyReactiveExportInterval MeasurandEnumType = "Energy.Reactive.Export.Interval"
	// MeasurandEnumTypeEnergyReactiveExportRegister is
	// "Energy.Reactive.Export.Register": "Numerical value read from the
	// "reactive electrical energy" (varh or kvarh) register of the (most
	// authoritative) electrical meter measuring energy exported (to the
	// grid)."
	MeasurandEnumTypeEnergyReactiveExportRegister MeasurandEnumType = "Energy.Reactive.Export.Register"
	// MeasurandEnumTypeEnergyReactiveImportInterval is
	// "Energy.Reactive.Import.Interval": "Absolute amount of "reactive
	// electrical energy" (varh or kvarh) imported (from the grid supply)
	// during an associated time "interval", specified by a Metervalues
	// ReadingContext, and applicable interval duration configuration values
	// (in seconds) for ClockAlignedDataInterval and
	// TxnMeterValueSampleInterval."
	MeasurandEnumTypeEnergyReactiveImportInterval MeasurandEnumType = "Energy.Reactive.Import.Interval"
	// MeasurandEnumTypeEnergyReactiveImportRegister is
	// "Energy.Reactive.Import.Register": "Numerical value read from the
	// "reactive electrical energy" (varh or kvarh) register of the (most
	// authoritative) electrical meter measuring energy imported (from the grid
	// supply)."
	MeasurandEnumTypeEnergyReactiveImportRegister MeasurandEnumType = "Energy.Reactive.Import.Register"
	// MeasurandEnumTypeEnergyReactiveNet is "Energy.Reactive.Net": "Numerical
	// value read from the “net reactive electrical energy" (varh or kvarh)
	// register."
	MeasurandEnumTypeEnergyReactiveNet MeasurandEnumType = "Energy.Reactive.Net"
	// MeasurandEnumTypeEnergyRequestTarget is "EnergyRequest.Target": "(2.1)
	// Energy to requested state of charge. (Wh)"
	MeasurandEnumTypeEnergyRequestTarget MeasurandEnumType = "EnergyRequest.Target"
	// MeasurandEnumTypeEnergyRequestMinimum is "EnergyRequest.Minimum": "(2.1)
	// Energy to minimum allowed state of charge. (Wh)"
	MeasurandEnumTypeEnergyRequestMinimum MeasurandEnumType = "EnergyRequest.Minimum"
	// MeasurandEnumTypeEnergyRequestMaximum is "EnergyRequest.Maximum": "(2.1)
	// Energy to maximum allowed state of charge. (Wh)"
	MeasurandEnumTypeEnergyRequestMaximum MeasurandEnumType = "EnergyRequest.Maximum"
	// MeasurandEnumTypeEnergyRequestMinimumV2X is "EnergyRequest.Minimum.V2X":
	// "(2.1) Energy to minimum state of charge for cycling (V2X) activity.
	// Positive value means that current state of charge is below V2X range.
	// (Wh)"
	MeasurandEnumTypeEnergyRequestMinimumV2X MeasurandEnumType = "EnergyRequest.Minimum.V2X"
	// MeasurandEnumTypeEnergyRequestMaximumV2X is "EnergyRequest.Maximum.V2X":
	// "(2.1) Energy to maximum state of charge for cycling (V2X) activity.
	// Negative value means that current state of charge is above V2X range.
	// (Wh)"
	MeasurandEnumTypeEnergyRequestMaximumV2X MeasurandEnumType = "EnergyRequest.Maximum.V2X"
	// MeasurandEnumTypeEnergyRequestBulk is "EnergyRequest.Bulk": "(2.1)
	// Energy to end of bulk charging. (Wh)"
	MeasurandEnumTypeEnergyRequestBulk MeasurandEnumType = "EnergyRequest.Bulk"
	// MeasurandEnumTypeFrequency is "Frequency": "Instantaneous reading of
	// powerline frequency."
	MeasurandEnumTypeFrequency MeasurandEnumType = "Frequency"
	// MeasurandEnumTypePowerActiveExport is "Power.Active.Export":
	// "Instantaneous active power exported by EV. (W or kW)"
	MeasurandEnumTypePowerActiveExport MeasurandEnumType = "Power.Active.Export"
	// MeasurandEnumTypePowerActiveImport is "Power.Active.Import":
	// "Instantaneous active power imported by EV. (W or kW)"
	MeasurandEnumTypePowerActiveImport MeasurandEnumType = "Power.Active.Import"
	// MeasurandEnumTypePowerActiveSetpoint is "Power.Active.Setpoint": "(2.1)
	// Power setpoint for charging or discharging (negative for discharging),
	// that should be followed as close as possible."
	MeasurandEnumTypePowerActiveSetpoint MeasurandEnumType = "Power.Active.Setpoint"
	// MeasurandEnumTypePowerActiveResidual is "Power.Active.Residual": "(2.1)
	// Difference between the given charging setpoint and the actual power
	// measured. Can be negative."
	MeasurandEnumTypePowerActiveResidual MeasurandEnumType = "Power.Active.Residual"
	// MeasurandEnumTypePowerExportMinimum is "Power.Export.Minimum": "(2.1)
	// Minimum power the EV can be discharged with. Max(EV, EVSE)"
	MeasurandEnumTypePowerExportMinimum MeasurandEnumType = "Power.Export.Minimum"
	// MeasurandEnumTypePowerExportOffered is "Power.Export.Offered": "(2.1)
	// Power offered to EV for discharging. Min(EV, EVSE)"
	MeasurandEnumTypePowerExportOffered MeasurandEnumType = "Power.Export.Offered"
	// MeasurandEnumTypePowerFactor is "Power.Factor": "Instantaneous power
	// factor of total energy flow"
	MeasurandEnumTypePowerFactor MeasurandEnumType = "Power.Factor"
	// MeasurandEnumTypePowerImportOffered is "Power.Import.Offered": "(2.1)
	// Power offered to EV for charging. Min(EV, EVSE)"
	MeasurandEnumTypePowerImportOffered MeasurandEnumType = "Power.Import.Offered"
	// MeasurandEnumTypePowerImportMinimum is "Power.Import.Minimum": "(2.1)
	// Minimum power the EV can be charged with. Max(EV, EVSE)"
	MeasurandEnumTypePowerImportMinimum MeasurandEnumType = "Power.Import.Minimum"
	// MeasurandEnumTypePowerOffered is "Power.Offered": "Maximum power offered
	// to EV. Synonymous to Power.Import.Offered."
	MeasurandEnumTypePowerOffered MeasurandEnumType = "Power.Offered"
	// MeasurandEnumTypePowerReactiveExport is "Power.Reactive.Export":
	// "Instantaneous reactive power exported by EV. (var or kvar)"
	MeasurandEnumTypePowerReactiveExport MeasurandEnumType = "Power.Reactive.Export"
	// MeasurandEnumTypePowerReactiveImport is "Power.Reactive.Import":
	// "Instantaneous reactive power imported by EV. (var or kvar)"
	MeasurandEnumTypePowerReactiveImport MeasurandEnumType = "Power.Reactive.Import"
	// MeasurandEnumTypeSoC is "SoC": "State of charge of charging vehicle in
	// percentage"
	MeasurandEnumTypeSoC MeasurandEnumType = "SoC"
	// MeasurandEnumTypeVoltage is "Voltage": "Instantaneous DC or AC RMS
	// supply voltage. For location = Inlet and evseId = 0: voltage at charging
	// station grid connection. For location = Outlet and evseId > 0: voltage
	// at EVSE outlet towards the EV."
	MeasurandEnumTypeVoltage MeasurandEnumType = "Voltage"
	// MeasurandEnumTypeVoltageMinimum is "Voltage.Minimum": "(2.1) Minimum
	// voltage the EV can be charged or discharged with. Max(EV, EVSE)"
	MeasurandEnumTypeVoltageMinimum MeasurandEnumType = "Voltage.Minimum"
	// MeasurandEnumTypeVoltageMaximum is "Voltage.Maximum": "(2.1) Maximum
	// voltage the EV can be charged or discharged with. Min(EV, EVSE)"
	MeasurandEnumTypeVoltageMaximum MeasurandEnumType = "Voltage.Maximum"
)

// IsValid reports whether the value is one of the [MeasurandEnumType] values
// in OCPP 2.1 Edition 2, Part 2, Enumerations, section 3.59.
//
//nolint:funlen // One case per value of section 3.59.
func (m MeasurandEnumType) IsValid() bool {
	switch m {
	case MeasurandEnumTypeCurrentExport,
		MeasurandEnumTypeCurrentExportOffered,
		MeasurandEnumTypeCurrentExportMinimum,
		MeasurandEnumTypeCurrentImport,
		MeasurandEnumTypeCurrentImportOffered,
		MeasurandEnumTypeCurrentImportMinimum,
		MeasurandEnumTypeCurrentOffered,
		MeasurandEnumTypeDisplayPresentSOC,
		MeasurandEnumTypeDisplayMinimumSOC,
		MeasurandEnumTypeDisplayTargetSOC,
		MeasurandEnumTypeDisplayMaximumSOC,
		MeasurandEnumTypeDisplayRemainingTimeToMinimumSOC,
		MeasurandEnumTypeDisplayRemainingTimeToTargetSOC,
		MeasurandEnumTypeDisplayRemainingTimeToMaximumSOC,
		MeasurandEnumTypeDisplayChargingComplete,
		MeasurandEnumTypeDisplayBatteryEnergyCapacity,
		MeasurandEnumTypeDisplayInletHot,
		MeasurandEnumTypeEnergyActiveExportInterval,
		MeasurandEnumTypeEnergyActiveExportRegister,
		MeasurandEnumTypeEnergyActiveImportInterval,
		MeasurandEnumTypeEnergyActiveImportRegister,
		MeasurandEnumTypeEnergyActiveImportCableLoss,
		MeasurandEnumTypeEnergyActiveImportLocalGenerationRegister,
		MeasurandEnumTypeEnergyActiveNet,
		MeasurandEnumTypeEnergyActiveSetpointInterval,
		MeasurandEnumTypeEnergyApparentExport,
		MeasurandEnumTypeEnergyApparentImport,
		MeasurandEnumTypeEnergyApparentNet,
		MeasurandEnumTypeEnergyReactiveExportInterval,
		MeasurandEnumTypeEnergyReactiveExportRegister,
		MeasurandEnumTypeEnergyReactiveImportInterval,
		MeasurandEnumTypeEnergyReactiveImportRegister,
		MeasurandEnumTypeEnergyReactiveNet,
		MeasurandEnumTypeEnergyRequestTarget,
		MeasurandEnumTypeEnergyRequestMinimum,
		MeasurandEnumTypeEnergyRequestMaximum,
		MeasurandEnumTypeEnergyRequestMinimumV2X,
		MeasurandEnumTypeEnergyRequestMaximumV2X,
		MeasurandEnumTypeEnergyRequestBulk,
		MeasurandEnumTypeFrequency,
		MeasurandEnumTypePowerActiveExport,
		MeasurandEnumTypePowerActiveImport,
		MeasurandEnumTypePowerActiveSetpoint,
		MeasurandEnumTypePowerActiveResidual,
		MeasurandEnumTypePowerExportMinimum,
		MeasurandEnumTypePowerExportOffered,
		MeasurandEnumTypePowerFactor,
		MeasurandEnumTypePowerImportOffered,
		MeasurandEnumTypePowerImportMinimum,
		MeasurandEnumTypePowerOffered,
		MeasurandEnumTypePowerReactiveExport,
		MeasurandEnumTypePowerReactiveImport,
		MeasurandEnumTypeSoC,
		MeasurandEnumTypeVoltage,
		MeasurandEnumTypeVoltageMinimum,
		MeasurandEnumTypeVoltageMaximum:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (m MeasurandEnumType) String() string {
	return string(m)
}

// ParseMeasurandEnumType returns the [MeasurandEnumType] whose value is
// exactly input, as spelled in OCPP 2.1 Edition 2, Part 2, Enumerations,
// section 3.59. The match is case-sensitive and input is not trimmed. For
// example, ParseMeasurandEnumType("Current.Export") returns
// MeasurandEnumTypeCurrentExport, but ParseMeasurandEnumType("current.export")
// returns an error.
//
// It returns a [*ValidationError] that wraps:
//   - [ErrEmptyValue] if input is empty.
//   - [ErrInvalidValue] if input is any other text that is not one of the
//     MeasurandEnumType values of section 3.59.
func ParseMeasurandEnumType(
	input string,
) (MeasurandEnumType, error) {
	return parseEnum[MeasurandEnumType](
		input,
		"MeasurandEnumType",
		"Enumerations 3.59",
	)
}
