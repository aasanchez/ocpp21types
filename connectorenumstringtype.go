package ocpp21types

// ConnectorEnumStringType values, as defined in OCPP 2.1 Edition 2, Part 2 -
// Appendices, section 7.3 ConnectorEnumStringType: "Standardized values for a
// connectorType field. Before OCPP 2.1 this used to be an enumeration. This has
// been changed to a predefined set of strings for more flexibility."
//
// ConnectorEnumStringType is not a Go type. The spec writes the connectorType
// fields of the classes in this package as string[0..20], so a value is a
// [String20], and other values are allowed. Pass a constant to [NewString20],
// for example NewString20(ConnectorEnumStringTypeBBatterySlot). The package
// does not check that a value is in this list.
//
// The section names the values by their first letter: "Fixed cable connections
// have a name that starts with "c" for captive cabled. Socket connections have
// a name that starts with "s" for socket. Wireless connections have a name that
// starts with "w" for wireless. Swappable battery types have a name that starts
// with "b" for battery."
//
// Spec: OCPP 2.1 Edition 2, Part 2 - Appendices, section 7.3
// ConnectorEnumStringType.
const (
	// ConnectorEnumStringTypeBBatterySlot is "bBatterySlot": "Slot of a battery
	// swap station to accept battery cartridges (type unspecified)"
	ConnectorEnumStringTypeBBatterySlot = "bBatterySlot"
	// ConnectorEnumStringTypeCCCS1 is "cCCS1": "Combined Charging System 1
	// (captive cabled) a.k.a. Combo 1"
	ConnectorEnumStringTypeCCCS1 = "cCCS1"
	// ConnectorEnumStringTypeCCCS2 is "cCCS2": "Combined Charging System 2
	// (captive cabled) a.k.a. Combo 2"
	ConnectorEnumStringTypeCCCS2 = "cCCS2"
	// ConnectorEnumStringTypeCChaoJi is "cChaoJi": "ChaoJi (captive cabled)
	// a.k.a. CHAdeMO 3.0"
	ConnectorEnumStringTypeCChaoJi = "cChaoJi"
	// ConnectorEnumStringTypeCG105 is "cG105": "JARI G105-1993 (captive cabled)
	// a.k.a. CHAdeMO (captive cabled)"
	ConnectorEnumStringTypeCG105 = "cG105"
	// ConnectorEnumStringTypeCGBTDC is "cGBT-DC": "GB/T 20234.3 DC connector
	// (captive cabled)"
	ConnectorEnumStringTypeCGBTDC = "cGBT-DC"
	// ConnectorEnumStringTypeCLECCS is "cLECCS": "Light Equipment Combined
	// Charging System IS17017 (captive cabled)"
	ConnectorEnumStringTypeCLECCS = "cLECCS"
	// ConnectorEnumStringTypeCMCS is "cMCS": "Megawatt Charging System (captive
	// cabled)"
	ConnectorEnumStringTypeCMCS = "cMCS"
	// ConnectorEnumStringTypeCNACS is "cNACS": "North American Charging
	// Standard J3400 (captive cabled)"
	ConnectorEnumStringTypeCNACS = "cNACS"
	// ConnectorEnumStringTypeCNACSCCS1 is "cNACS-CCS1": "Built-in NACS to CCS1
	// adapter (captive cabled)"
	ConnectorEnumStringTypeCNACSCCS1 = "cNACS-CCS1"
	// ConnectorEnumStringTypeCCCS1NACS is "cCCS1-NACS": "Built-in CCS1 to NACS
	// adapter (captive cabled)"
	ConnectorEnumStringTypeCCCS1NACS = "cCCS1-NACS"
	// ConnectorEnumStringTypeCTesla is "cTesla": "Tesla Connector (captive
	// cabled)"
	ConnectorEnumStringTypeCTesla = "cTesla"
	// ConnectorEnumStringTypeCType1 is "cType1": "IEC62196-2 Type 1 connector
	// (captive cabled) a.k.a. J1772"
	ConnectorEnumStringTypeCType1 = "cType1"
	// ConnectorEnumStringTypeCType2 is "cType2": "IEC62196-2 Type 2 connector
	// (captive cabled) a.k.a. Mennekes connector"
	ConnectorEnumStringTypeCType2 = "cType2"
	// ConnectorEnumStringTypeCUltraChaoJi is "cUltraChaoJi": "Ultra-ChaoJi for
	// megawatt charging (captive cabled)"
	ConnectorEnumStringTypeCUltraChaoJi = "cUltraChaoJi"
	// ConnectorEnumStringTypeS3091P16A is "s309-1P-16A": "16A 1 phase IEC60309
	// socket"
	ConnectorEnumStringTypeS3091P16A = "s309-1P-16A"
	// ConnectorEnumStringTypeS3091P32A is "s309-1P-32A": "32A 1 phase IEC60309
	// socket"
	ConnectorEnumStringTypeS3091P32A = "s309-1P-32A"
	// ConnectorEnumStringTypeS3093P16A is "s309-3P-16A": "16A 3 phase IEC60309
	// socket"
	ConnectorEnumStringTypeS3093P16A = "s309-3P-16A"
	// ConnectorEnumStringTypeS3093P32A is "s309-3P-32A": "32A 3 phase IEC60309
	// socket"
	ConnectorEnumStringTypeS3093P32A = "s309-3P-32A"
	// ConnectorEnumStringTypeSBS1361 is "sBS1361": "UK domestic socket a.k.a.
	// 13Amp"
	ConnectorEnumStringTypeSBS1361 = "sBS1361"
	// ConnectorEnumStringTypeSCEE77 is "sCEE-7-7": "CEE 7/7 16A socket. May
	// represent 7/4 and 7/5 a.k.a Schuko"
	ConnectorEnumStringTypeSCEE77 = "sCEE-7-7"
	// ConnectorEnumStringTypeSType1 is "sType1": "IEC62196-2 Type 1 socket
	// a.k.a. J1772"
	ConnectorEnumStringTypeSType1 = "sType1"
	// ConnectorEnumStringTypeSType2 is "sType2": "IEC62196-2 Type 2 socket
	// a.k.a. Mennekes connector"
	ConnectorEnumStringTypeSType2 = "sType2"
	// ConnectorEnumStringTypeSType3 is "sType3": "IEC62196-2 Type 3 socket
	// a.k.a. Scame"
	ConnectorEnumStringTypeSType3 = "sType3"
	// ConnectorEnumStringTypeWInductive is "wInductive": "Wireless inductively
	// coupled connection (generic)"
	ConnectorEnumStringTypeWInductive = "wInductive"
	// ConnectorEnumStringTypeWResonant is "wResonant": "Wireless resonant
	// coupled connection (generic)"
	ConnectorEnumStringTypeWResonant = "wResonant"
	// ConnectorEnumStringTypeOppCharge is "OppCharge": "Pantograph down
	// connector"
	ConnectorEnumStringTypeOppCharge = "OppCharge"
	// ConnectorEnumStringTypeOther1PhMax16A is "Other1PhMax16A": "Other single
	// phase (domestic) sockets not mentioned above, rated at no more than 16A.
	// CEE7/17, AS3112, NEMA 5-15, NEMA 5-20, JISC8303, TIS166, SI 32, CPCS-CCC,
	// SEV1011, etc."
	ConnectorEnumStringTypeOther1PhMax16A = "Other1PhMax16A"
	// ConnectorEnumStringTypeOther1PhOver16A is "Other1PhOver16A": "Other
	// single phase sockets not mentioned above (over 16A)"
	ConnectorEnumStringTypeOther1PhOver16A = "Other1PhOver16A"
	// ConnectorEnumStringTypeOther3Ph is "Other3Ph": "Other 3 phase sockets not
	// mentioned above. NEMA14-30, NEMA14-50."
	ConnectorEnumStringTypeOther3Ph = "Other3Ph"
	// ConnectorEnumStringTypePan is "Pan": "Pantograph up connector"
	ConnectorEnumStringTypePan = "Pan"
	// ConnectorEnumStringTypeUndetermined is "Undetermined": "Yet to be
	// determined (e.g. before plugged in)"
	ConnectorEnumStringTypeUndetermined = "Undetermined"
	// ConnectorEnumStringTypeUnknown is "Unknown": "Unknown/not determinable"
	ConnectorEnumStringTypeUnknown = "Unknown"
)
