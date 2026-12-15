package ocpp21types

import (
	"errors"
	"fmt"
	"slices"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*MonitoringDataType)(nil)

const (
	// monitoringDataSection is the section of Part 2 that defines
	// MonitoringDataType.
	monitoringDataSection = "Datatypes 2.70"
	// variableMonitoringRule is the description of variableMonitoring in
	// section 2.70, with its cardinality.
	variableMonitoringRule = "Required. List of monitors for this " +
		"Component-Variable pair. [cardinality 1..*]"
	// variableMonitoringField is the spec name of the field variableMonitoring.
	variableMonitoringField = "variableMonitoring"
)

// MonitoringDataTypeFields holds the validated fields of a
// [MonitoringDataType] (section 2.70). Build each field with its own
// constructor; [NewMonitoringDataType] checks them.
type MonitoringDataTypeFields struct {
	// Component is component, [ComponentType], 1..1 (section 2.25). Spec:
	// "Required. Component for which monitoring report was requested."
	Component ComponentType
	// Variable is variable, [VariableType], 1..1 (section 2.119). Spec:
	// "Required. Variable for which monitoring report was requested."
	Variable VariableType
	// VariableMonitoring is variableMonitoring, [VariableMonitoringType], 1..*
	// (section 2.118). Spec: "Required. List of monitors for this
	// Component-Variable pair."
	VariableMonitoring []VariableMonitoringType
	// CustomData is customData, [CustomDataType], 0..1. Set it to nil to
	// leave the field absent.
	CustomData *CustomDataType
}

// MonitoringDataType is the OCPP 2.1 class MonitoringDataType: "Class to hold
// parameters of SetVariableMonitoring request."
//
// Fields: component ([ComponentType], 1..1), variable ([VariableType], 1..1),
// variableMonitoring ([VariableMonitoringType], 1..*) and customData
// ([CustomDataType], 0..1).
//
// The zero value MonitoringDataType{} is not valid.
//
// MonitoringDataType holds a list, so == does not compile for it. Compare the
// accessors one by one.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Datatypes, section 2.70
// MonitoringDataType.
type MonitoringDataType struct {
	component          ComponentType
	variable           VariableType
	variableMonitoring []VariableMonitoringType
	customData         *CustomDataType
}

// NewMonitoringDataType creates a new [MonitoringDataType] from validated
// fields.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]):
//   - VariableMonitoring has at least one item (section 2.70, cardinality
//     1..*). An empty list wraps ErrEmptyValue.
//   - Each item of VariableMonitoring meets the rules of
//     [VariableMonitoringType] (section 2.118). The Field of each error starts
//     with "variableMonitoring[i].".
func NewMonitoringDataType(
	fields MonitoringDataTypeFields,
) (MonitoringDataType, error) {
	monitoringData := MonitoringDataType{
		component:          fields.Component,
		variable:           fields.Variable,
		variableMonitoring: cloneList(fields.VariableMonitoring),
		customData:         copyPointer(fields.CustomData),
	}

	err := monitoringData.validate()
	if err != nil {
		return MonitoringDataType{}, err
	}

	return monitoringData, nil
}

// Component returns component (section 2.70).
func (m MonitoringDataType) Component() ComponentType {
	return m.component
}

// Variable returns variable (section 2.70).
func (m MonitoringDataType) Variable() VariableType {
	return m.variable
}

// VariableMonitoring returns a copy of variableMonitoring (section 2.70). A
// change to the returned slice does not change the [MonitoringDataType].
func (m MonitoringDataType) VariableMonitoring() []VariableMonitoringType {
	return slices.Clone(m.variableMonitoring)
}

// CustomData returns a copy of customData (DataTransfer, section 1), or
// nil if the field is absent.
func (m MonitoringDataType) CustomData() *CustomDataType {
	return copyPointer(m.customData)
}

// String returns a text form of the [MonitoringDataType] for debugging. It
// lists each field that is set, in spec order, under its spec field name, and
// a list only by its length. For example:
//
//	MonitoringDataType{component: ComponentType{name: EVSE},
//		variable: VariableType{name: Power}, variableMonitoring: [1 item]}
//
// The format may change between releases; do not parse it.
func (m MonitoringDataType) String() string {
	text := newClassText("MonitoringDataType")
	text.add("component", m.component.String())
	text.add("variable", m.variable.String())
	text.list(variableMonitoringField, len(m.variableMonitoring))
	addOptional(text, "customData", m.customData)

	return text.String()
}

// validate reports whether the [MonitoringDataType] meets the rules of section
// 2.70 and of the sections of its fields. It returns nil for every value from
// [NewMonitoringDataType]. validate never panics.
func (m MonitoringDataType) validate() error {
	return errors.Join(
		m.checkVariableMonitoringCount(),
		classItems(variableMonitoringField, m.variableMonitoring),
	)
}

// checkVariableMonitoringCount reports whether variableMonitoring has at least
// one item (cardinality 1..*).
func (m MonitoringDataType) checkVariableMonitoringCount() error {
	count := len(m.variableMonitoring)
	if count == noLength {
		return emptyValue(
			variableMonitoringField,
			"VariableMonitoringType",
			variableMonitoringRule,
			monitoringDataSection,
		)
	}

	return nil
}
