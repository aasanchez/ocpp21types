package ocpp21types

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*MessageInfoType)(nil)

const (
	// messageInfoSection is the section of Part 2 that defines MessageInfoType.
	messageInfoSection = "Datatypes 2.67"
	// priorityRule is the description of priority in section 2.67.
	priorityRule = "Required. With what priority should this message be shown"
	// messageExtraRule is the description of messageExtra in section 2.67, with
	// its cardinality.
	messageExtraRule = "Optional. (2.1) Contains message details for extra " +
		"languages to be displayed on a Charging Station. [cardinality " +
		"0..4]"
	// messageExtraField is the spec name of the field messageExtra.
	messageExtraField = "messageExtra"
	// messageExtraMax is the most items messageExtra can hold (cardinality
	// 0..4).
	messageExtraMax = 4
)

// MessageInfoTypeFields holds the validated fields of a [MessageInfoType]
// (section 2.67). Build each field with its own constructor;
// [NewMessageInfoType] checks them.
type MessageInfoTypeFields struct {
	// Id is id, integer, 0 <= val, 1..1. Spec: "Required. Unique id within an
	// exchange context. It is defined within the OCPP context as a positive
	// Integer value (greater or equal to zero)."
	Id Integer
	// Priority is priority, [MessagePriorityEnumType], 1..1 (section 3.61).
	// Spec: "Required. With what priority should this message be shown"
	Priority MessagePriorityEnumType
	// State is state, [MessageStateEnumType], 0..1 (section 3.62). Spec:
	// "Optional. During what state should this message be shown. When omitted
	// this message should be shown in any state of the Charging Station." Set
	// it to nil to leave the field absent.
	State *MessageStateEnumType
	// StartDateTime is startDateTime, dateTime, 0..1. Spec: "Optional. From
	// what date-time should this message be shown. If omitted: directly." Set
	// it to nil to leave the field absent.
	StartDateTime *DateTime
	// EndDateTime is endDateTime, dateTime, 0..1. Spec: "Optional. Until what
	// date-time should this message be shown, after this date/time this message
	// SHALL be removed." Set it to nil to leave the field absent.
	EndDateTime *DateTime
	// TransactionId is transactionId, identifierString[0..36], 0..1. Spec:
	// "Optional. During which transaction shall this message be shown. Message
	// SHALL be removed by the Charging Station after transaction has ended."
	// Set it to nil to leave the field absent.
	TransactionId *IdentifierString36
	// Message is message, [MessageContentType], 1..1 (section 2.66). Spec:
	// "Required. Contains message details for the message to be displayed on a
	// Charging Station."
	Message MessageContentType
	// Display is display, [ComponentType], 0..1 (section 2.25). Spec:
	// "Optional. When a Charging Station has multiple Displays, this field can
	// be used to define to which Display this message belongs." Set it to nil
	// to leave the field absent.
	Display *ComponentType
	// MessageExtra is messageExtra, [MessageContentType], 0..4 (section 2.66).
	// Spec: "Optional. (2.1) Contains message details for extra languages to be
	// displayed on a Charging Station." Set it to nil to leave the field
	// absent; an empty list also leaves it absent.
	MessageExtra []MessageContentType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// MessageInfoType is the OCPP 2.1 class MessageInfoType: "Contains message
// details, for a message to be displayed on a Charging Station."
//
// Fields: id (integer, 0 <= val, 1..1), priority ([MessagePriorityEnumType],
// 1..1), state ([MessageStateEnumType], 0..1), startDateTime (dateTime, 0..1),
// endDateTime (dateTime, 0..1), transactionId (identifierString[0..36], 0..1),
// message ([MessageContentType], 1..1), display ([ComponentType], 0..1),
// messageExtra ([MessageContentType], 0..4) and customData ([CustomDataType],
// 0..1).
//
// The zero value MessageInfoType{} is not valid.
//
// MessageInfoType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.67 MessageInfoType.
type MessageInfoType struct {
	id            Integer
	priority      MessagePriorityEnumType
	state         *MessageStateEnumType
	startDateTime *DateTime
	endDateTime   *DateTime
	transactionId *IdentifierString36
	message       MessageContentType
	display       *ComponentType
	messageExtra  []MessageContentType
	customData    *CustomDataType
}

// NewMessageInfoType creates a new [MessageInfoType] from validated fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - Id is in the range "0 <= val" (section 2.67). A value out of the range
//     wraps [ErrInvalidValue].
//   - Priority is "Required" and is a [MessagePriorityEnumType] value
//     (sections 2.67 and 3.61). An empty value wraps [ErrEmptyValue]; any
//     other value wraps [ErrInvalidValue].
//   - State, when set, is a [MessageStateEnumType] value (section 3.62). An
//     empty value wraps [ErrEmptyValue]; any other value wraps
//     [ErrInvalidValue].
//   - Message meets the rules of [MessageContentType] (section 2.66). The
//     Field of its error starts with "message.".
//   - MessageExtra has at most 4 items (section 2.67, cardinality 0..4). More
//     items wrap ErrInvalidValue.
//   - Each item of MessageExtra meets the rules of [MessageContentType]
//     (section 2.66). The Field of each error starts with "messageExtra[i].".
func NewMessageInfoType(
	fields MessageInfoTypeFields,
) (MessageInfoType, error) {
	messageInfo := MessageInfoType{
		id:            fields.Id,
		priority:      fields.Priority,
		state:         copyPointer(fields.State),
		startDateTime: copyPointer(fields.StartDateTime),
		endDateTime:   copyPointer(fields.EndDateTime),
		transactionId: copyPointer(fields.TransactionId),
		message:       fields.Message,
		display:       copyPointer(fields.Display),
		messageExtra:  cloneList(fields.MessageExtra),
		customData:    copyPointer(fields.CustomData),
	}

	err := messageInfo.validate()
	if err != nil {
		return MessageInfoType{}, err
	}

	return messageInfo, nil
}

// Id returns id (section 2.67).
func (m MessageInfoType) Id() Integer {
	return m.id
}

// Priority returns priority (section 2.67).
func (m MessageInfoType) Priority() MessagePriorityEnumType {
	return m.priority
}

// State returns a copy of state (section 2.67), or nil if the field is absent.
func (m MessageInfoType) State() *MessageStateEnumType {
	return copyPointer(m.state)
}

// StartDateTime returns a copy of startDateTime (section 2.67), or nil if the
// field is absent.
func (m MessageInfoType) StartDateTime() *DateTime {
	return copyPointer(m.startDateTime)
}

// EndDateTime returns a copy of endDateTime (section 2.67), or nil if the
// field is absent.
func (m MessageInfoType) EndDateTime() *DateTime {
	return copyPointer(m.endDateTime)
}

// TransactionId returns a copy of transactionId (section 2.67), or nil if the
// field is absent.
func (m MessageInfoType) TransactionId() *IdentifierString36 {
	return copyPointer(m.transactionId)
}

// Message returns message (section 2.67).
func (m MessageInfoType) Message() MessageContentType {
	return m.message
}

// Display returns a copy of display (section 2.67), or nil if the field is
// absent.
func (m MessageInfoType) Display() *ComponentType {
	return copyPointer(m.display)
}

// MessageExtra returns a copy of messageExtra (section 2.67), or nil if the
// field is absent. A change to the returned slice does not change the
// [MessageInfoType].
func (m MessageInfoType) MessageExtra() []MessageContentType {
	return slices.Clone(m.messageExtra)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (m MessageInfoType) CustomData() *CustomDataType {
	return copyPointer(m.customData)
}

// String returns a text form of the [MessageInfoType] for debugging. It lists
// each field that is set, in spec order, under its spec field name, and a list
// only by its length. For example:
//
//	MessageInfoType{id: 3, priority: NormalCycle,
//		message: MessageContentType{format: UTF8, content: Welcome}}
//
// The format may change between releases; do not parse it.
func (m MessageInfoType) String() string {
	text := newClassText("MessageInfoType")
	text.add("id", m.id.String())
	text.add("priority", m.priority.String())
	addOptional(text, "state", m.state)
	addOptional(text, "startDateTime", m.startDateTime)
	addOptional(text, "endDateTime", m.endDateTime)
	addOptional(text, "transactionId", m.transactionId)
	text.add("message", m.message.String())
	addOptional(text, "display", m.display)
	text.list(messageExtraField, len(m.messageExtra))
	addOptional(text, "customData", m.customData)

	return text.String()
}

// validate reports whether the [MessageInfoType] meets the rules of section
// 2.67 and of the sections of its fields. It returns nil for every value from
// [NewMessageInfoType]. validate never panics.
func (m MessageInfoType) validate() error {
	return errors.Join(
		integerRange(
			"id",
			nonNegativeType,
			nonNegativeRule,
			messageInfoSection,
			&m.id,
			minNonNegative,
			math.MaxInt32,
		),
		requiredEnum(
			"priority",
			"MessagePriorityEnumType",
			m.priority,
			priorityRule,
			messageInfoSection,
			"Enumerations 3.61",
		),
		optionalEnum(
			"state",
			"MessageStateEnumType",
			m.state,
			"Enumerations 3.62",
		),
		inField("message", m.message.validate()),
		maxItems(
			messageExtraField,
			"MessageContentType",
			messageExtraRule,
			messageInfoSection,
			len(m.messageExtra),
			messageExtraMax,
		),
		classItems(messageExtraField, m.messageExtra),
	)
}
