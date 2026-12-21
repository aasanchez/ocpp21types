//go:build !functional && !integration

package ocpp21types_test

import (
	"strings"
	"testing"

	types "github.com/evcorehq/ocpp21types"
)

// The class fuzzers build each field with its own constructor, as a
// transport library does, and then call the class constructor. They check
// that the constructor accepts the fields exactly when the rules of its
// section hold. On an error the constructor must return the zero value and
// only *ValidationError values that wrap ErrInvalidValue or ErrEmptyValue.

const (
	// minNumberPhases and maxNumberPhases bound numberPhases (Part 2,
	// Datatypes, section 2.18: "0 <= val <= 3").
	minNumberPhases = 0
	maxNumberPhases = 3
	// minPhaseToUse and maxPhaseToUse bound phaseToUse (section 2.18:
	// "Values: 1..3").
	minPhaseToUse = 1
	maxPhaseToUse = 3
	// singlePhase is the only numberPhases that allows phaseToUse
	// (section 2.18: "Used if numberPhases=1").
	singlePhase = 1
	// minSeverity and maxSeverity bound severity (section 2.118: "The
	// severity range is 0-9").
	minSeverity = 0
	maxSeverity = 9
	// minPercent and maxPercent bound stateOfCharge, fullSoC and bulkSoC
	// (section 2.33: "0 <= val <= 100").
	minPercent = 0
	maxPercent = 100
	// nonZeroDigits are the digits that make a decimal value not zero.
	nonZeroDigits = "123456789"
	// minusSign starts a negative decimal value.
	minusSign = "-"
	// Seeds of the class fuzzers.
	seedThree       = 3
	seedFour        = 4
	seedNine        = 9
	seedTen         = 10
	seedHundred     = 100
	seedOverHundred = 101
	seedEvCurrent   = "32"
	seedEvVoltage   = "400"
	seedRate        = "8.1"
	seedDischarge   = "-8.1"
	seedZeroText    = "-0.0"
	seedMonitorUp   = "UpperThreshold"
	seedMonitorBad  = "Bogus"
)

// buildInteger builds an Integer with NewInteger and skips the input when
// the value is outside the 32-bit range: that case is FuzzInteger's.
func buildInteger(t *testing.T, value int) types.Integer {
	t.Helper()

	integer, err := types.NewInteger(value)
	if err != nil {
		t.Skip("integer out of range")
	}

	return integer
}

// buildDecimal builds a Decimal with NewDecimal and skips the input when
// it is not decimal notation: that case is FuzzDecimal's.
func buildDecimal(t *testing.T, text string) types.Decimal {
	t.Helper()
	skipLarge(t, text)

	decimal, err := types.NewDecimal(text)
	if err != nil {
		t.Skip("not decimal notation")
	}

	return decimal
}

// optionalInteger returns a pointer to an Integer built from value when
// present is true, and nil otherwise.
//
//nolint:revive // The fuzzer chooses whether the field is present.
func optionalInteger(t *testing.T, value int, present bool) *types.Integer {
	t.Helper()

	if !present {
		return nil
	}

	return new(buildInteger(t, value))
}

// checkAccepted fails t when the constructor accepted fields that break a
// rule, or rejected fields that meet every rule. valid reports whether the
// fields meet every rule.
func checkAccepted[T any](t *testing.T, value T, err error, valid func() bool) {
	t.Helper()

	if accepted(t, value, err) != valid() {
		t.Fatalf("valid = %t, but error = %v", valid(), err)
	}
}

// inRange reports whether integer is absent or within lower and upper.
func inRange(integer *types.Integer, lower, upper int32) bool {
	return integer == nil ||
		(integer.Value() >= lower && integer.Value() <= upper)
}

func FuzzChargingSchedulePeriodType(f *testing.F) {
	f.Add(seedDischarge, seedThree, true, seedOne, false)
	f.Add(seedZeroText, seedOne, true, seedThree, true)
	f.Add(seedRate, seedOne, true, seedOne, true)
	f.Add(seedDischarge, seedThree, true, seedOne, true)
	f.Add(seedDischarge, seedFour, true, seedZero, false)
	f.Add(seedDischarge, seedZero, false, seedZero, true)

	f.Fuzz(func(
		t *testing.T,
		dischargeText string,
		phases int,
		hasPhases bool,
		phaseToUse int,
		hasPhaseToUse bool,
	) {
		fields := types.ChargingSchedulePeriodTypeFields{
			StartPeriod:  buildInteger(t, seedZero),
			Limit:        new(buildDecimal(t, seedRate)),
			LimitL2:      nil,
			LimitL3:      nil,
			NumberPhases: optionalInteger(t, phases, hasPhases),
			PhaseToUse: optionalInteger(
				t,
				phaseToUse,
				hasPhaseToUse,
			),
			DischargeLimit:         new(buildDecimal(t, dischargeText)),
			DischargeLimitL2:       nil,
			DischargeLimitL3:       nil,
			Setpoint:               nil,
			SetpointL2:             nil,
			SetpointL3:             nil,
			SetpointReactive:       nil,
			SetpointReactiveL2:     nil,
			SetpointReactiveL3:     nil,
			PreconditioningRequest: nil,
			EvseSleep:              nil,
			V2xBaseline:            nil,
			OperationMode:          nil,
			V2xFreqWattCurve:       nil,
			V2xSignalWattCurve:     nil,
			CustomData:             nil,
		}

		period, err := types.NewChargingSchedulePeriodType(fields)
		checkAccepted(t, period, err, func() bool {
			return validPeriod(fields, dischargeText)
		})
	})
}

// validPeriod reports whether fields meet the rules of section 2.18.
// dischargeText is the text of dischargeLimit.
func validPeriod(
	fields types.ChargingSchedulePeriodTypeFields,
	dischargeText string,
) bool {
	if !nonPositive(dischargeText) ||
		!inRange(fields.NumberPhases, minNumberPhases, maxNumberPhases) {
		return false
	}

	if fields.PhaseToUse == nil {
		return true
	}

	return inRange(fields.PhaseToUse, minPhaseToUse, maxPhaseToUse) &&
		fields.NumberPhases != nil &&
		fields.NumberPhases.Value() == singlePhase
}

// nonPositive reports whether the decimal notation text is at most zero
// (section 2.18, dischargeLimit: "val <= 0"). It reads the text, not the
// number, so it is apart from the package code.
func nonPositive(text string) bool {
	return strings.HasPrefix(text, minusSign) ||
		!strings.ContainsAny(text, nonZeroDigits)
}

func FuzzVariableMonitoringType(f *testing.F) {
	f.Add(seedMonitorUp, seedZero)
	f.Add(seedMonitorUp, seedNine)
	f.Add(seedMonitorUp, seedTen)
	f.Add(seedMonitorUp, seedMinusOne)
	f.Add(seedMonitorBad, seedOne)
	f.Add("", seedOne)

	f.Fuzz(func(t *testing.T, monitorType string, severity int) {
		skipLarge(t, monitorType)

		fields := types.VariableMonitoringTypeFields{
			Id:          buildInteger(t, seedOne),
			Transaction: false,
			Value:       buildDecimal(t, seedEvCurrent),
			Type:        types.MonitorEnumType(monitorType),
			Severity:    buildInteger(t, severity),
			EventNotificationType: types.
				EventNotificationEnumTypeHardWiredMonitor,
			CustomData: nil,
		}

		monitoring, err := types.NewVariableMonitoringType(fields)
		checkAccepted(t, monitoring, err, func() bool {
			return fields.Type.IsValid() &&
				inRange(&fields.Severity, minSeverity, maxSeverity)
		})
	})
}

func FuzzDCChargingParametersType(f *testing.F) {
	f.Add(seedZero, true, seedHundred, true, seedNine, false)
	f.Add(seedOverHundred, true, seedZero, false, seedZero, false)
	f.Add(seedMinusOne, false, seedMinusOne, true, seedHundred, true)

	f.Fuzz(func(
		t *testing.T,
		stateOfCharge int,
		hasStateOfCharge bool,
		fullSoC int,
		hasFullSoC bool,
		bulkSoC int,
		hasBulkSoC bool,
	) {
		fields := types.DCChargingParametersTypeFields{
			EvMaxCurrent: buildDecimal(t, seedEvCurrent),
			EvMaxVoltage: buildDecimal(t, seedEvVoltage),
			EnergyAmount: nil,
			EvMaxPower:   nil,
			StateOfCharge: optionalInteger(
				t,
				stateOfCharge,
				hasStateOfCharge,
			),
			EvEnergyCapacity: nil,
			FullSoC:          optionalInteger(t, fullSoC, hasFullSoC),
			BulkSoC:          optionalInteger(t, bulkSoC, hasBulkSoC),
			CustomData:       nil,
		}

		parameters, err := types.NewDCChargingParametersType(fields)
		checkAccepted(t, parameters, err, func() bool {
			return inRange(fields.StateOfCharge, minPercent, maxPercent) &&
				inRange(fields.FullSoC, minPercent, maxPercent) &&
				inRange(fields.BulkSoC, minPercent, maxPercent)
		})
	})
}
