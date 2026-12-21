//go:build !functional && !integration

package ocpp21types

import (
	"slices"
	"strings"
	"testing"
)

// Values that the class tests use for generated fields.
const (
	genText        = "A1"
	genDecimal     = "1.5"
	genDateTime    = "2026-12-12T10:00:00Z"
	genInteger     = 2
	genIntegerText = "2"
	genBoolText    = "true"
)

// fieldText returns the text of one field in a String result.
func fieldText(name, value string) string {
	return name + ": " + value
}

// classString returns the String result of a class with the given fields.
func classString(name string, fields ...string) string {
	return name + "{" + strings.Join(fields, ", ") + classEnd
}

// genOneItem is the String text of a list with one item.
const genOneItem = "[1 item]"

// genTime returns the DateTime of genDateTime.
func genTime(t *testing.T) DateTime {
	t.Helper()

	return must[DateTime](t)(NewDateTime(genDateTime))
}

// genDec returns the Decimal of genDecimal.
func genDec(t *testing.T) Decimal {
	t.Helper()

	return must[Decimal](t)(NewDecimal(genDecimal))
}

// tooMany returns a list of limit+1 copies of the first item of items.
func tooMany[T any](items []T, limit int) []T {
	return slices.Repeat(items[firstIndex:oneItem], limit+oneItem)
}

// requireFieldPrefix fails the test unless err holds at least one
// *ValidationError and the Field of each starts with prefix.
func requireFieldPrefix(t *testing.T, err error, prefix string) {
	t.Helper()

	found := ValidationErrors(err)
	if len(found) == noItems {
		t.Fatalf("no ValidationError in %v", err)
	}

	for index, item := range found {
		if !strings.HasPrefix(item.Field, prefix) {
			t.Errorf("error %d: Field = %q, want prefix %q",
				index, item.Field, prefix)
		}
	}
}

// testNegativeDecimal is a decimal below zero.
const testNegativeDecimal = "-1.5"

// testTimeOfDay and testDate are valid local time and date strings of
// TariffConditionsType (section 2.97).
const (
	testTimeOfDay = "08:00"
	testDate      = "2026-12-24"
)

// testMessageContentType returns a valid MessageContentType with every
// required field set.
func testMessageContentType(t *testing.T) MessageContentType {
	t.Helper()

	return must[MessageContentType](t)(
		NewMessageContentType(
			messageFields(t, MessageFormatEnumTypeUTF8, genText),
		),
	)
}

// testStatusInfoType returns a StatusInfoType with only its reason code.
func testStatusInfoType(t *testing.T) StatusInfoType {
	t.Helper()

	return NewStatusInfoType(StatusInfoTypeFields{
		ReasonCode:     must[String20](t)(NewString20(genText)),
		AdditionalInfo: nil,
		CustomData:     nil,
	})
}

// genIdentifier36 returns genText as an IdentifierString36.
func genIdentifier36(t *testing.T) IdentifierString36 {
	t.Helper()

	return must[IdentifierString36](t)(NewIdentifierString36(genText))
}

// overPercentText is a decimal just above the range "0 <= val <= 100".
const overPercentText = "100.5"

// testComponentType returns the ComponentType named EVSE.
func testComponentType(t *testing.T) ComponentType {
	t.Helper()

	return testComponent(t)
}

// testVariableType returns the VariableType named Power.
func testVariableType(t *testing.T) VariableType {
	t.Helper()

	return testVariable(t)
}

// testPeriodicEventStreamParamsType returns a PeriodicEventStreamParamsType
// with every field set.
func testPeriodicEventStreamParamsType(
	t *testing.T,
) PeriodicEventStreamParamsType {
	t.Helper()

	return must[PeriodicEventStreamParamsType](t)(
		NewPeriodicEventStreamParamsType(PeriodicEventStreamParamsTypeFields{
			Interval:   new(mustInteger(t, genInteger)),
			Values:     new(mustInteger(t, genInteger)),
			CustomData: nil,
		}),
	)
}
