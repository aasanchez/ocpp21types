//go:build !functional && !integration

package ocpp21types

import "testing"

// Field names and values that the tests below use.
const (
	genComponentName             = "component"
	genEventNotificationTypeName = "eventNotificationType"
	genSeverityName              = "severity"
	genTriggerName               = "trigger"
	genVariableName              = "variable"
)

// testBatteryDataType returns a valid BatteryDataType with every field set.
func testBatteryDataType(t *testing.T) BatteryDataType {
	t.Helper()

	return must[BatteryDataType](t)(
		NewBatteryDataType(testBatteryDataTypeFields(t)),
	)
}

// testBatteryDataTypeFields returns the fields of a valid BatteryDataType with
// every field set.
func testBatteryDataTypeFields(t *testing.T) BatteryDataTypeFields {
	t.Helper()

	return BatteryDataTypeFields{
		EvseId:         mustInteger(t, genInteger),
		SerialNumber:   must[String50](t)(NewString50(genText)),
		SoC:            genDec(t),
		SoH:            genDec(t),
		ProductionDate: new(genTime(t)),
		VendorInfo:     new(must[String500](t)(NewString500(genText))),
		CustomData:     nil,
	}
}

func TestNewBatteryDataType(t *testing.T) {
	t.Parallel()

	fields := testBatteryDataTypeFields(t)
	value := testBatteryDataType(t)

	if value.EvseId() != fields.EvseId ||
		value.SerialNumber() != fields.SerialNumber ||
		value.SoC() != fields.SoC ||
		value.SoH() != fields.SoH ||
		*value.ProductionDate() != *fields.ProductionDate ||
		*value.VendorInfo() != *fields.VendorInfo ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("BatteryDataType",
		fieldText("evseId", genIntegerText),
		fieldText("serialNumber", genText),
		fieldText("soC", genDecimal),
		fieldText("soH", genDecimal),
		fieldText("productionDate", genDateTime),
		fieldText("vendorInfo", genText),
	))
}

func TestNewBatteryDataType_EvseIdLow(t *testing.T) {
	t.Parallel()

	fields := testBatteryDataTypeFields(t)
	fields.EvseId = mustInteger(t, testNegative)

	_, err := NewBatteryDataType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "evseId")
}

func TestNewBatteryDataType_SoCHigh(t *testing.T) {
	t.Parallel()

	fields := testBatteryDataTypeFields(t)
	fields.SoC = must[Decimal](t)(NewDecimal(overPercentText))

	_, err := NewBatteryDataType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "soC")
}

func TestNewBatteryDataType_SoHHigh(t *testing.T) {
	t.Parallel()

	fields := testBatteryDataTypeFields(t)
	fields.SoH = must[Decimal](t)(NewDecimal(overPercentText))

	_, err := NewBatteryDataType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "soH")
}

// testClearMonitoringResultType returns a valid ClearMonitoringResultType with
// every field set.
func testClearMonitoringResultType(t *testing.T) ClearMonitoringResultType {
	t.Helper()

	return must[ClearMonitoringResultType](t)(
		NewClearMonitoringResultType(testClearMonitoringResultTypeFields(t)),
	)
}

// testClearMonitoringResultTypeFields returns the fields of a valid
// ClearMonitoringResultType with every field set.
func testClearMonitoringResultTypeFields(
	t *testing.T,
) ClearMonitoringResultTypeFields {
	t.Helper()

	return ClearMonitoringResultTypeFields{
		Status:     ClearMonitoringStatusEnumTypeAccepted,
		Id:         mustInteger(t, genInteger),
		StatusInfo: new(testStatusInfoType(t)),
		CustomData: nil,
	}
}

func TestNewClearMonitoringResultType(t *testing.T) {
	t.Parallel()

	fields := testClearMonitoringResultTypeFields(t)
	value := testClearMonitoringResultType(t)

	if value.Status() != fields.Status ||
		value.Id() != fields.Id ||
		value.StatusInfo().String() != fields.StatusInfo.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("ClearMonitoringResultType",
		fieldText(
			genStatusName, ClearMonitoringStatusEnumTypeAccepted.String(),
		),
		fieldText(genIdName, genIntegerText),
		fieldText("statusInfo", fields.StatusInfo.String()),
	))
}

func TestNewClearMonitoringResultType_StatusEmpty(t *testing.T) {
	t.Parallel()

	fields := testClearMonitoringResultTypeFields(t)
	fields.Status = ""

	_, err := NewClearMonitoringResultType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genStatusName)
}

func TestNewClearMonitoringResultType_StatusInvalid(t *testing.T) {
	t.Parallel()

	fields := testClearMonitoringResultTypeFields(t)
	fields.Status = testUnknownValue

	_, err := NewClearMonitoringResultType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genStatusName)
}

func TestNewClearMonitoringResultType_IdLow(t *testing.T) {
	t.Parallel()

	fields := testClearMonitoringResultTypeFields(t)
	fields.Id = mustInteger(t, testNegative)

	_, err := NewClearMonitoringResultType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genIdName)
}

// testEventDataType returns a valid EventDataType with every field set.
func testEventDataType(t *testing.T) EventDataType {
	t.Helper()

	return must[EventDataType](t)(
		NewEventDataType(testEventDataTypeFields(t)),
	)
}

// testEventDataTypeFields returns the fields of a valid EventDataType with
// every field set.
func testEventDataTypeFields(t *testing.T) EventDataTypeFields {
	t.Helper()

	return EventDataTypeFields{
		EventId:     mustInteger(t, genInteger),
		Timestamp:   genTime(t),
		Trigger:     EventTriggerEnumTypeDelta,
		Cause:       new(mustInteger(t, genInteger)),
		ActualValue: must[String2500](t)(NewString2500(genText)),
		TechCode:    new(must[String50](t)(NewString50(genText))),
		TechInfo:    new(must[String500](t)(NewString500(genText))),
		Cleared:     new(true),
		TransactionId: new(
			must[IdentifierString36](t)(NewIdentifierString36(genText)),
		),
		VariableMonitoringId:  new(mustInteger(t, genInteger)),
		EventNotificationType: EventNotificationEnumTypeCustomMonitor,
		Severity:              new(mustInteger(t, genInteger)),
		Component:             testComponentType(t),
		Variable:              testVariableType(t),
		CustomData:            nil,
	}
}

func TestNewEventDataType(t *testing.T) {
	t.Parallel()

	fields := testEventDataTypeFields(t)
	value := testEventDataType(t)

	for _, differs := range []bool{
		value.EventId() != fields.EventId,
		value.Timestamp() != fields.Timestamp,
		value.Trigger() != fields.Trigger,
		*value.Cause() != *fields.Cause,
		value.ActualValue() != fields.ActualValue,
		*value.TechCode() != *fields.TechCode,
		*value.TechInfo() != *fields.TechInfo,
		*value.Cleared() != *fields.Cleared,
		*value.TransactionId() != *fields.TransactionId,
		*value.VariableMonitoringId() != *fields.VariableMonitoringId,
		value.EventNotificationType() != fields.EventNotificationType,
		*value.Severity() != *fields.Severity,
		value.Component().String() != fields.Component.String(),
		value.Variable().String() != fields.Variable.String(),
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}
}

func TestNewEventDataType_String(t *testing.T) {
	t.Parallel()

	fields := testEventDataTypeFields(t)
	value := testEventDataType(t)

	wantString(t, value.String(), classString("EventDataType",
		fieldText("eventId", genIntegerText),
		fieldText("timestamp", genDateTime),
		fieldText(genTriggerName, EventTriggerEnumTypeDelta.String()),
		fieldText("cause", genIntegerText),
		fieldText("actualValue", genText),
		fieldText("techCode", genText),
		fieldText("techInfo", genText),
		fieldText("cleared", genBoolText),
		fieldText("transactionId", genText),
		fieldText("variableMonitoringId", genIntegerText),
		fieldText(genEventNotificationTypeName,
			EventNotificationEnumTypeCustomMonitor.String(),
		),
		fieldText(genSeverityName, genIntegerText),
		fieldText(genComponentName, fields.Component.String()),
		fieldText(genVariableName, fields.Variable.String()),
	))
}

func TestNewEventDataType_EventIdLow(t *testing.T) {
	t.Parallel()

	fields := testEventDataTypeFields(t)
	fields.EventId = mustInteger(t, testNegative)

	_, err := NewEventDataType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "eventId")
}

func TestNewEventDataType_TriggerEmpty(t *testing.T) {
	t.Parallel()

	fields := testEventDataTypeFields(t)
	fields.Trigger = ""

	_, err := NewEventDataType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genTriggerName)
}

func TestNewEventDataType_TriggerInvalid(t *testing.T) {
	t.Parallel()

	fields := testEventDataTypeFields(t)
	fields.Trigger = testUnknownValue

	_, err := NewEventDataType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genTriggerName)
}

func TestNewEventDataType_CauseLow(t *testing.T) {
	t.Parallel()

	fields := testEventDataTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.Cause = &bad

	_, err := NewEventDataType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "cause")
}

func TestNewEventDataType_VariableMonitoringIdLow(t *testing.T) {
	t.Parallel()

	fields := testEventDataTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.VariableMonitoringId = &bad

	_, err := NewEventDataType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "variableMonitoringId")
}

func TestNewEventDataType_EventNotificationTypeEmpty(t *testing.T) {
	t.Parallel()

	fields := testEventDataTypeFields(t)
	fields.EventNotificationType = ""

	_, err := NewEventDataType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genEventNotificationTypeName)
}

func TestNewEventDataType_EventNotificationTypeInvalid(t *testing.T) {
	t.Parallel()

	fields := testEventDataTypeFields(t)
	fields.EventNotificationType = testUnknownValue

	_, err := NewEventDataType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genEventNotificationTypeName)
}

func TestNewEventDataType_SeverityLow(t *testing.T) {
	t.Parallel()

	fields := testEventDataTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.Severity = &bad

	_, err := NewEventDataType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genSeverityName)
}

// testFirmwareType returns a valid FirmwareType with every field set.
func testFirmwareType(t *testing.T) FirmwareType {
	t.Helper()

	return NewFirmwareType(testFirmwareTypeFields(t))
}

// testFirmwareTypeFields returns the fields of a valid FirmwareType with every
// field set.
func testFirmwareTypeFields(t *testing.T) FirmwareTypeFields {
	t.Helper()

	return FirmwareTypeFields{
		Location:           must[String2000](t)(NewString2000(genText)),
		RetrieveDateTime:   genTime(t),
		InstallDateTime:    new(genTime(t)),
		SigningCertificate: new(must[String5500](t)(NewString5500(genText))),
		Signature:          new(must[String800](t)(NewString800(genText))),
		CustomData:         nil,
	}
}

func TestNewFirmwareType(t *testing.T) {
	t.Parallel()

	fields := testFirmwareTypeFields(t)
	value := testFirmwareType(t)

	if value.Location() != fields.Location ||
		value.RetrieveDateTime() != fields.RetrieveDateTime ||
		*value.InstallDateTime() != *fields.InstallDateTime ||
		*value.SigningCertificate() != *fields.SigningCertificate ||
		*value.Signature() != *fields.Signature ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("FirmwareType",
		fieldText("location", genText),
		fieldText("retrieveDateTime", genDateTime),
		fieldText("installDateTime", genDateTime),
		fieldText("signingCertificate", genText),
		fieldText("signature", genText),
	))
}

// testLogParametersType returns a valid LogParametersType with every field
// set.
func testLogParametersType(t *testing.T) LogParametersType {
	t.Helper()

	return NewLogParametersType(testLogParametersTypeFields(t))
}

// testLogParametersTypeFields returns the fields of a valid LogParametersType
// with every field set.
func testLogParametersTypeFields(t *testing.T) LogParametersTypeFields {
	t.Helper()

	return LogParametersTypeFields{
		RemoteLocation:  must[String2000](t)(NewString2000(genText)),
		OldestTimestamp: new(genTime(t)),
		LatestTimestamp: new(genTime(t)),
		CustomData:      nil,
	}
}

func TestNewLogParametersType(t *testing.T) {
	t.Parallel()

	fields := testLogParametersTypeFields(t)
	value := testLogParametersType(t)

	if value.RemoteLocation() != fields.RemoteLocation ||
		*value.OldestTimestamp() != *fields.OldestTimestamp ||
		*value.LatestTimestamp() != *fields.LatestTimestamp ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("LogParametersType",
		fieldText("remoteLocation", genText),
		fieldText("oldestTimestamp", genDateTime),
		fieldText("latestTimestamp", genDateTime),
	))
}

// testMessageInfoType returns a valid MessageInfoType with every field set.
func testMessageInfoType(t *testing.T) MessageInfoType {
	t.Helper()

	return must[MessageInfoType](t)(
		NewMessageInfoType(testMessageInfoTypeFields(t)),
	)
}

// testMessageInfoTypeFields returns the fields of a valid MessageInfoType with
// every field set.
func testMessageInfoTypeFields(t *testing.T) MessageInfoTypeFields {
	t.Helper()

	messageExtraValue := testMessageContentType(t)

	return MessageInfoTypeFields{
		Id:            mustInteger(t, genInteger),
		Priority:      MessagePriorityEnumTypeInFront,
		State:         new(MessageStateEnumTypeIdle),
		StartDateTime: new(genTime(t)),
		EndDateTime:   new(genTime(t)),
		TransactionId: new(
			must[IdentifierString36](t)(NewIdentifierString36(genText)),
		),
		Message:      testMessageContentType(t),
		Display:      new(testComponentType(t)),
		MessageExtra: []MessageContentType{messageExtraValue},
		CustomData:   nil,
	}
}

func TestNewMessageInfoType(t *testing.T) {
	t.Parallel()

	fields := testMessageInfoTypeFields(t)
	value := testMessageInfoType(t)

	for _, differs := range []bool{
		value.Id() != fields.Id,
		value.Priority() != fields.Priority,
		*value.State() != *fields.State,
		*value.StartDateTime() != *fields.StartDateTime,
		*value.EndDateTime() != *fields.EndDateTime,
		*value.TransactionId() != *fields.TransactionId,
		value.Message().String() != fields.Message.String(),
		value.Display().String() != fields.Display.String(),
		len(value.MessageExtra()) != len(fields.MessageExtra),
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}

	wantString(t, value.String(), classString("MessageInfoType",
		fieldText(genIdName, genIntegerText),
		fieldText(genPriorityName, MessagePriorityEnumTypeInFront.String()),
		fieldText("state", MessageStateEnumTypeIdle.String()),
		fieldText("startDateTime", genDateTime),
		fieldText("endDateTime", genDateTime),
		fieldText("transactionId", genText),
		fieldText("message", fields.Message.String()),
		fieldText("display", fields.Display.String()),
		fieldText("messageExtra", genOneItem),
	))
}

func TestNewMessageInfoType_IdLow(t *testing.T) {
	t.Parallel()

	fields := testMessageInfoTypeFields(t)
	fields.Id = mustInteger(t, testNegative)

	_, err := NewMessageInfoType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genIdName)
}

func TestNewMessageInfoType_PriorityEmpty(t *testing.T) {
	t.Parallel()

	fields := testMessageInfoTypeFields(t)
	fields.Priority = ""

	_, err := NewMessageInfoType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genPriorityName)
}

func TestNewMessageInfoType_PriorityInvalid(t *testing.T) {
	t.Parallel()

	fields := testMessageInfoTypeFields(t)
	fields.Priority = testUnknownValue

	_, err := NewMessageInfoType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genPriorityName)
}

func TestNewMessageInfoType_StateInvalid(t *testing.T) {
	t.Parallel()

	fields := testMessageInfoTypeFields(t)
	bad := MessageStateEnumType(testUnknownValue)
	fields.State = &bad

	_, err := NewMessageInfoType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "state")
}

func TestNewMessageInfoType_MessageInvalid(t *testing.T) {
	t.Parallel()

	fields := testMessageInfoTypeFields(t)
	fields.Message = MessageContentType{}

	_, err := NewMessageInfoType(fields)
	requireFieldPrefix(t, err, "message.")
}

func TestNewMessageInfoType_MessageExtraTooMany(t *testing.T) {
	t.Parallel()

	fields := testMessageInfoTypeFields(t)
	fields.MessageExtra = tooMany(fields.MessageExtra, messageExtraMax)

	_, err := NewMessageInfoType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, messageExtraField)
}

func TestNewMessageInfoType_MessageExtraItem(t *testing.T) {
	t.Parallel()

	fields := testMessageInfoTypeFields(t)
	fields.MessageExtra = append(fields.MessageExtra, MessageContentType{})

	_, err := NewMessageInfoType(fields)
	requireFieldPrefix(t, err, "messageExtra[1].")
}

// testVariableMonitoringType returns a valid VariableMonitoringType with every
// field set.
func testVariableMonitoringType(t *testing.T) VariableMonitoringType {
	t.Helper()

	return must[VariableMonitoringType](t)(
		NewVariableMonitoringType(testVariableMonitoringTypeFields(t)),
	)
}

// testVariableMonitoringTypeFields returns the fields of a valid
// VariableMonitoringType with every field set.
func testVariableMonitoringTypeFields(
	t *testing.T,
) VariableMonitoringTypeFields {
	t.Helper()

	return VariableMonitoringTypeFields{
		Id:                    mustInteger(t, genInteger),
		Transaction:           true,
		Value:                 genDec(t),
		Type:                  MonitorEnumTypeDelta,
		Severity:              mustInteger(t, genInteger),
		EventNotificationType: EventNotificationEnumTypeCustomMonitor,
		CustomData:            nil,
	}
}

func TestNewVariableMonitoringType(t *testing.T) {
	t.Parallel()

	fields := testVariableMonitoringTypeFields(t)
	value := testVariableMonitoringType(t)

	if value.Id() != fields.Id ||
		value.Transaction() != fields.Transaction ||
		value.Value() != fields.Value ||
		value.Type() != fields.Type ||
		value.Severity() != fields.Severity ||
		value.EventNotificationType() != fields.EventNotificationType ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("VariableMonitoringType",
		fieldText(genIdName, genIntegerText),
		fieldText("transaction", genBoolText),
		fieldText("value", genDecimal),
		fieldText(genTypeName, MonitorEnumTypeDelta.String()),
		fieldText(genSeverityName, genIntegerText),
		fieldText(genEventNotificationTypeName,
			EventNotificationEnumTypeCustomMonitor.String(),
		),
	))
}

func TestNewVariableMonitoringType_IdLow(t *testing.T) {
	t.Parallel()

	fields := testVariableMonitoringTypeFields(t)
	fields.Id = mustInteger(t, testNegative)

	_, err := NewVariableMonitoringType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genIdName)
}

func TestNewVariableMonitoringType_TypeEmpty(t *testing.T) {
	t.Parallel()

	fields := testVariableMonitoringTypeFields(t)
	fields.Type = ""

	_, err := NewVariableMonitoringType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genTypeName)
}

func TestNewVariableMonitoringType_TypeInvalid(t *testing.T) {
	t.Parallel()

	fields := testVariableMonitoringTypeFields(t)
	fields.Type = testUnknownValue

	_, err := NewVariableMonitoringType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genTypeName)
}

func TestNewVariableMonitoringType_SeverityLow(t *testing.T) {
	t.Parallel()

	fields := testVariableMonitoringTypeFields(t)
	fields.Severity = mustInteger(t, testNegative)

	_, err := NewVariableMonitoringType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genSeverityName)
}

func TestNewVariableMonitoringType_EventNotificationTypeEmpty(t *testing.T) {
	t.Parallel()

	fields := testVariableMonitoringTypeFields(t)
	fields.EventNotificationType = ""

	_, err := NewVariableMonitoringType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genEventNotificationTypeName)
}

func TestNewVariableMonitoringType_EventNotificationTypeInvalid(t *testing.T) {
	t.Parallel()

	fields := testVariableMonitoringTypeFields(t)
	fields.EventNotificationType = testUnknownValue

	_, err := NewVariableMonitoringType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genEventNotificationTypeName)
}

// testMonitoringDataType returns a valid MonitoringDataType with every field
// set.
func testMonitoringDataType(t *testing.T) MonitoringDataType {
	t.Helper()

	return must[MonitoringDataType](t)(
		NewMonitoringDataType(testMonitoringDataTypeFields(t)),
	)
}

// testMonitoringDataTypeFields returns the fields of a valid
// MonitoringDataType with every field set.
func testMonitoringDataTypeFields(t *testing.T) MonitoringDataTypeFields {
	t.Helper()

	variableMonitoringValue := testVariableMonitoringType(t)

	return MonitoringDataTypeFields{
		Component:          testComponentType(t),
		Variable:           testVariableType(t),
		VariableMonitoring: []VariableMonitoringType{variableMonitoringValue},
		CustomData:         nil,
	}
}

func TestNewMonitoringDataType(t *testing.T) {
	t.Parallel()

	fields := testMonitoringDataTypeFields(t)
	value := testMonitoringDataType(t)

	if value.Component().String() != fields.Component.String() ||
		value.Variable().String() != fields.Variable.String() ||
		len(value.VariableMonitoring()) != len(fields.VariableMonitoring) ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("MonitoringDataType",
		fieldText(genComponentName, fields.Component.String()),
		fieldText(genVariableName, fields.Variable.String()),
		fieldText("variableMonitoring", genOneItem),
	))
}

func TestNewMonitoringDataType_VariableMonitoringEmpty(t *testing.T) {
	t.Parallel()

	fields := testMonitoringDataTypeFields(t)
	fields.VariableMonitoring = nil

	_, err := NewMonitoringDataType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, variableMonitoringField)
}

func TestNewMonitoringDataType_VariableMonitoringItem(t *testing.T) {
	t.Parallel()

	fields := testMonitoringDataTypeFields(t)
	fields.VariableMonitoring = append(
		fields.VariableMonitoring, VariableMonitoringType{},
	)

	_, err := NewMonitoringDataType(fields)
	requireFieldPrefix(t, err, "variableMonitoring[1].")
}

// testSetMonitoringDataType returns a valid SetMonitoringDataType with every
// field set.
func testSetMonitoringDataType(t *testing.T) SetMonitoringDataType {
	t.Helper()

	return must[SetMonitoringDataType](t)(
		NewSetMonitoringDataType(testSetMonitoringDataTypeFields(t)),
	)
}

// testSetMonitoringDataTypeFields returns the fields of a valid
// SetMonitoringDataType with every field set.
func testSetMonitoringDataTypeFields(t *testing.T) SetMonitoringDataTypeFields {
	t.Helper()

	return SetMonitoringDataTypeFields{
		Id:                  new(mustInteger(t, genInteger)),
		Transaction:         new(true),
		Value:               genDec(t),
		Type:                MonitorEnumTypeDelta,
		Severity:            mustInteger(t, genInteger),
		Component:           testComponentType(t),
		Variable:            testVariableType(t),
		PeriodicEventStream: new(testPeriodicEventStreamParamsType(t)),
		CustomData:          nil,
	}
}

func TestNewSetMonitoringDataType(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringDataTypeFields(t)
	value := testSetMonitoringDataType(t)

	for _, differs := range []bool{
		*value.Id() != *fields.Id,
		*value.Transaction() != *fields.Transaction,
		value.Value() != fields.Value,
		value.Type() != fields.Type,
		value.Severity() != fields.Severity,
		value.Component().String() != fields.Component.String(),
		value.Variable().String() != fields.Variable.String(),
		value.PeriodicEventStream().String() !=
			fields.PeriodicEventStream.String(),
		value.CustomData() != nil,
	} {
		if differs {
			t.Errorf(errAccessorsFmt, value)
		}
	}

	wantString(t, value.String(), classString("SetMonitoringDataType",
		fieldText(genIdName, genIntegerText),
		fieldText("transaction", genBoolText),
		fieldText("value", genDecimal),
		fieldText(genTypeName, MonitorEnumTypeDelta.String()),
		fieldText(genSeverityName, genIntegerText),
		fieldText(genComponentName, fields.Component.String()),
		fieldText(genVariableName, fields.Variable.String()),
		fieldText("periodicEventStream", fields.PeriodicEventStream.String()),
	))
}

func TestNewSetMonitoringDataType_IdLow(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringDataTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.Id = &bad

	_, err := NewSetMonitoringDataType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genIdName)
}

func TestNewSetMonitoringDataType_TypeEmpty(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringDataTypeFields(t)
	fields.Type = ""

	_, err := NewSetMonitoringDataType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genTypeName)
}

func TestNewSetMonitoringDataType_TypeInvalid(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringDataTypeFields(t)
	fields.Type = testUnknownValue

	_, err := NewSetMonitoringDataType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genTypeName)
}

func TestNewSetMonitoringDataType_SeverityLow(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringDataTypeFields(t)
	fields.Severity = mustInteger(t, testNegative)

	_, err := NewSetMonitoringDataType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genSeverityName)
}

// testSetMonitoringResultType returns a valid SetMonitoringResultType with
// every field set.
func testSetMonitoringResultType(t *testing.T) SetMonitoringResultType {
	t.Helper()

	return must[SetMonitoringResultType](t)(
		NewSetMonitoringResultType(testSetMonitoringResultTypeFields(t)),
	)
}

// testSetMonitoringResultTypeFields returns the fields of a valid
// SetMonitoringResultType with every field set.
func testSetMonitoringResultTypeFields(
	t *testing.T,
) SetMonitoringResultTypeFields {
	t.Helper()

	return SetMonitoringResultTypeFields{
		Id:         new(mustInteger(t, genInteger)),
		Status:     SetMonitoringStatusEnumTypeAccepted,
		Type:       MonitorEnumTypeDelta,
		Severity:   mustInteger(t, genInteger),
		Component:  testComponentType(t),
		Variable:   testVariableType(t),
		StatusInfo: new(testStatusInfoType(t)),
		CustomData: nil,
	}
}

func TestNewSetMonitoringResultType(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringResultTypeFields(t)
	value := testSetMonitoringResultType(t)

	if *value.Id() != *fields.Id ||
		value.Status() != fields.Status ||
		value.Type() != fields.Type ||
		value.Severity() != fields.Severity ||
		value.Component().String() != fields.Component.String() ||
		value.Variable().String() != fields.Variable.String() ||
		value.StatusInfo().String() != fields.StatusInfo.String() ||
		value.CustomData() != nil {
		t.Errorf(errAccessorsFmt, value)
	}

	wantString(t, value.String(), classString("SetMonitoringResultType",
		fieldText(genIdName, genIntegerText),
		fieldText(genStatusName, SetMonitoringStatusEnumTypeAccepted.String()),
		fieldText(genTypeName, MonitorEnumTypeDelta.String()),
		fieldText(genSeverityName, genIntegerText),
		fieldText(genComponentName, fields.Component.String()),
		fieldText(genVariableName, fields.Variable.String()),
		fieldText("statusInfo", fields.StatusInfo.String()),
	))
}

func TestNewSetMonitoringResultType_IdLow(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringResultTypeFields(t)
	bad := mustInteger(t, testNegative)
	fields.Id = &bad

	_, err := NewSetMonitoringResultType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genIdName)
}

func TestNewSetMonitoringResultType_StatusEmpty(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringResultTypeFields(t)
	fields.Status = ""

	_, err := NewSetMonitoringResultType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genStatusName)
}

func TestNewSetMonitoringResultType_StatusInvalid(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringResultTypeFields(t)
	fields.Status = testUnknownValue

	_, err := NewSetMonitoringResultType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genStatusName)
}

func TestNewSetMonitoringResultType_TypeEmpty(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringResultTypeFields(t)
	fields.Type = ""

	_, err := NewSetMonitoringResultType(fields)
	requireFieldErrors(t, err, ErrEmptyValue, genTypeName)
}

func TestNewSetMonitoringResultType_TypeInvalid(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringResultTypeFields(t)
	fields.Type = testUnknownValue

	_, err := NewSetMonitoringResultType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genTypeName)
}

func TestNewSetMonitoringResultType_SeverityLow(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringResultTypeFields(t)
	fields.Severity = mustInteger(t, testNegative)

	_, err := NewSetMonitoringResultType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, genSeverityName)
}

// testOverSeverity is just above the severity range 0-9.
const testOverSeverity = maxSeverity + 1

func TestMonitors_SeverityRange(t *testing.T) {
	t.Parallel()

	over := mustInteger(t, testOverSeverity)
	top := mustInteger(t, maxSeverity)

	monitor := testVariableMonitoringTypeFields(t)
	monitor.Severity = over
	_, err := NewVariableMonitoringType(monitor)
	requireFieldErrors(t, err, ErrInvalidValue, severityField)

	monitor.Severity = top
	_, err = NewVariableMonitoringType(monitor)
	requireNoError(t, err)

	data := testSetMonitoringDataTypeFields(t)
	data.Severity = over
	_, err = NewSetMonitoringDataType(data)
	requireFieldErrors(t, err, ErrInvalidValue, severityField)

	result := testSetMonitoringResultTypeFields(t)
	result.Severity = over
	_, err = NewSetMonitoringResultType(result)
	requireFieldErrors(t, err, ErrInvalidValue, severityField)
}

func TestNewSetMonitoringResultType_IdOnlyWhenAccepted(t *testing.T) {
	t.Parallel()

	fields := testSetMonitoringResultTypeFields(t)
	fields.Status = SetMonitoringStatusEnumTypeRejected

	_, err := NewSetMonitoringResultType(fields)
	requireFieldErrors(t, err, ErrInvalidValue, "id")

	fields.Id = nil

	_, err = NewSetMonitoringResultType(fields)
	requireNoError(t, err)
}

// severityField is the spec name of the severity fields of the monitors.
const severityField = "severity"
