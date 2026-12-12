package ocpp21types

import (
	"errors"
	"fmt"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*TransactionType)(nil)

// TransactionTypeFields holds the validated fields of a [TransactionType]
// (section 2.111). Build each field with its own constructor;
// [NewTransactionType] checks them.
type TransactionTypeFields struct {
	// TransactionId is transactionId, identifierString[0..36], 1..1. Spec:
	// "Required. This contains the Id of the transaction."
	TransactionId IdentifierString36
	// ChargingState is chargingState, [ChargingStateEnumType], 0..1
	// (section 3.18). Spec: "Optional. Current charging state, is required
	// when state has changed. Omitted when there is no communication
	// between EVSE and EV, because no cable is plugged in." Set it to nil to
	// leave the field absent.
	ChargingState *ChargingStateEnumType
	// TimeSpentCharging is timeSpentCharging, integer, 0..1. Spec:
	// "Optional. Contains the total time that energy flowed from EVSE to EV
	// during the transaction (in seconds). Note that timeSpentCharging is
	// smaller or equal to the duration of the transaction." Set it to nil
	// to leave the field absent.
	TimeSpentCharging *Integer
	// StoppedReason is stoppedReason, [ReasonEnumType], 0..1 (section
	// 3.83). Spec: "Optional. The stoppedReason is the reason/event that
	// initiated the process of stopping the transaction. It will normally
	// be the user stopping authorization via card (Local or MasterPass) or
	// app (Remote), but it can also be CSMS revoking authorization
	// (DeAuthorized), or disconnecting the EV when TxStopPoint =
	// EVConnected (EVDisconnected). Most other reasons are related to
	// technical faults or energy limitations. MAY only be omitted when
	// stoppedReason is "Local"" Set it to nil to leave the field absent.
	StoppedReason *ReasonEnumType
	// RemoteStartId is remoteStartId, integer, 0..1. Spec: "Optional. The
	// ID given to remote start request (RequestStartTransactionRequest.
	// This enables to CSMS to match the started transaction to the given
	// start request." Set it to nil to leave the field absent.
	RemoteStartId *Integer
	// OperationMode is operationMode, [OperationModeEnumType], 0..1
	// (section 3.75). Spec: "Optional. (2.1) The operationMode that is
	// currently in effect for the transaction." Set it to nil to leave the
	// field absent.
	OperationMode *OperationModeEnumType
	// TariffId is tariffId, string[0..60], 0..1. Spec: "Optional. (2.1) Id
	// of tariff in use for transaction" Set it to nil to leave the field
	// absent.
	TariffId *String60
	// TransactionLimit is transactionLimit, [TransactionLimitType], 0..1
	// (section 2.110). Spec: "Optional. (2.1) Maximum cost/energy/time
	// allowed for this transaction." Set it to nil to leave the field
	// absent.
	TransactionLimit *TransactionLimitType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// TransactionType is the OCPP 2.1 class TransactionType. Section 2.111
// gives it no description; it is used by TransactionEventRequest.
//
// Fields: transactionId (identifierString[0..36], 1..1), chargingState
// ([ChargingStateEnumType], 0..1), timeSpentCharging (integer, 0..1),
// stoppedReason ([ReasonEnumType], 0..1), remoteStartId (integer, 0..1),
// operationMode ([OperationModeEnumType], 0..1), tariffId
// (string[0..60], 0..1), transactionLimit ([TransactionLimitType], 0..1)
// and customData ([CustomDataType], 0..1).
//
// Not checked, because a type cannot know them: whether the charging state
// has changed, the duration of the transaction, and the event that stopped
// it. The sentence on stoppedReason ("MAY only be omitted when
// stoppedReason is "Local"") refers to the field itself, so it states no
// rule that a type can check.
//
// Do not compare two TransactionType values with ==: each optional field
// is a pointer to a private copy. Compare the accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.111
// TransactionType.
type TransactionType struct {
	transactionId     IdentifierString36
	chargingState     *ChargingStateEnumType
	timeSpentCharging *Integer
	stoppedReason     *ReasonEnumType
	remoteStartId     *Integer
	operationMode     *OperationModeEnumType
	tariffId          *String60
	transactionLimit  *TransactionLimitType
	customData        *CustomDataType
}

// NewTransactionType creates a new [TransactionType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - ChargingState, when set, is a [ChargingStateEnumType] value (section
//     3.18).
//   - StoppedReason, when set, is a [ReasonEnumType] value (section 3.83).
//   - OperationMode, when set, is an [OperationModeEnumType] value (section
//     3.75).
//   - TransactionLimit, when set, meets the rules of
//     [TransactionLimitType]. The Field of its error starts with
//     "transactionLimit.".
//
// An empty enumeration value wraps [ErrEmptyValue]; any other value that is
// not in the enumeration wraps [ErrInvalidValue].
func NewTransactionType(fields TransactionTypeFields) (TransactionType, error) {
	transaction := TransactionType{
		transactionId:     fields.TransactionId,
		chargingState:     copyPointer(fields.ChargingState),
		timeSpentCharging: copyPointer(fields.TimeSpentCharging),
		stoppedReason:     copyPointer(fields.StoppedReason),
		remoteStartId:     copyPointer(fields.RemoteStartId),
		operationMode:     copyPointer(fields.OperationMode),
		tariffId:          copyPointer(fields.TariffId),
		transactionLimit:  copyPointer(fields.TransactionLimit),
		customData:        copyPointer(fields.CustomData),
	}

	err := transaction.validate()
	if err != nil {
		return TransactionType{}, err
	}

	return transaction, nil
}

// TransactionId returns transactionId (section 2.111).
func (t TransactionType) TransactionId() IdentifierString36 {
	return t.transactionId
}

// ChargingState returns a copy of chargingState (section 2.111), or nil if
// the field is absent.
func (t TransactionType) ChargingState() *ChargingStateEnumType {
	return copyPointer(t.chargingState)
}

// TimeSpentCharging returns a copy of timeSpentCharging (section 2.111), or
// nil if the field is absent.
func (t TransactionType) TimeSpentCharging() *Integer {
	return copyPointer(t.timeSpentCharging)
}

// StoppedReason returns a copy of stoppedReason (section 2.111), or nil if
// the field is absent.
func (t TransactionType) StoppedReason() *ReasonEnumType {
	return copyPointer(t.stoppedReason)
}

// RemoteStartId returns a copy of remoteStartId (section 2.111), or nil if
// the field is absent.
func (t TransactionType) RemoteStartId() *Integer {
	return copyPointer(t.remoteStartId)
}

// OperationMode returns a copy of operationMode (section 2.111), or nil if
// the field is absent.
func (t TransactionType) OperationMode() *OperationModeEnumType {
	return copyPointer(t.operationMode)
}

// TariffId returns a copy of tariffId (section 2.111), or nil if the field
// is absent.
func (t TransactionType) TariffId() *String60 {
	return copyPointer(t.tariffId)
}

// TransactionLimit returns a copy of transactionLimit (section 2.111), or
// nil if the field is absent.
func (t TransactionType) TransactionLimit() *TransactionLimitType {
	return copyPointer(t.transactionLimit)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (t TransactionType) CustomData() *CustomDataType {
	return copyPointer(t.customData)
}

// String returns a text form of the [TransactionType] for debugging. It
// lists each field that is set, in spec order, under its spec field name.
// For example:
//
//	TransactionType{transactionId: TX-0001, chargingState: Charging}
//
// The format may change between releases; do not parse it.
func (t TransactionType) String() string {
	text := newClassText("TransactionType")
	text.add("transactionId", t.transactionId.String())
	addOptional(text, "chargingState", t.chargingState)
	addOptional(text, "timeSpentCharging", t.timeSpentCharging)
	addOptional(text, "stoppedReason", t.stoppedReason)
	addOptional(text, "remoteStartId", t.remoteStartId)
	addOptional(text, "operationMode", t.operationMode)
	addOptional(text, "tariffId", t.tariffId)
	addOptional(text, "transactionLimit", t.transactionLimit)
	addOptional(text, "customData", t.customData)

	return text.String()
}

// validate reports whether the [TransactionType] meets the rules of section
// 2.111 and of the sections of its fields. It returns nil for every value
// from [NewTransactionType]. validate never panics.
func (t TransactionType) validate() error {
	return errors.Join(
		optionalEnum(
			"chargingState",
			"ChargingStateEnumType",
			t.chargingState,
			"Enumerations 3.18",
		),
		optionalEnum(
			"stoppedReason",
			"ReasonEnumType",
			t.stoppedReason,
			"Enumerations 3.83",
		),
		optionalEnum(
			"operationMode",
			"OperationModeEnumType",
			t.operationMode,
			"Enumerations 3.75",
		),
		optionalClass("transactionLimit", t.transactionLimit),
	)
}
