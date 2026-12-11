package ocpp21types

// ChargingLimitSourceEnumStringType values, as defined in OCPP 2.1 Edition 2,
// Part 2 - Appendices, section 7.2 ChargingLimitSourceEnumStringType:
// "Standardized values for a chargingLimitSource field. Before OCPP 2.1 this
// used to be an enumeration. This has been changed to a predefined set of
// strings for more flexibility."
//
// ChargingLimitSourceEnumStringType is not a Go type. The spec writes the
// chargingLimitSource fields of the classes in this package as string[0..20],
// so a value is a [String20], and other values are allowed. Pass a constant to
// [NewString20], for example NewString20(ChargingLimitSourceEnumStringTypeEMS).
// The package does not check that a value is in this list.
//
// Spec: OCPP 2.1 Edition 2, Part 2 - Appendices, section 7.2
// ChargingLimitSourceEnumStringType.
const (
	// ChargingLimitSourceEnumStringTypeEMS is "EMS": "Indicates that an Energy
	// Management System has sent a charging limit."
	ChargingLimitSourceEnumStringTypeEMS = "EMS"
	// ChargingLimitSourceEnumStringTypeOther is "Other": "Indicates that an
	// external source, not being an EMS or system operator, has sent a charging
	// limit."
	ChargingLimitSourceEnumStringTypeOther = "Other"
	// ChargingLimitSourceEnumStringTypeSO is "SO": "Indicates that a System
	// Operator (DSO or TSO) has sent a charging limit."
	ChargingLimitSourceEnumStringTypeSO = "SO"
	// ChargingLimitSourceEnumStringTypeCSO is "CSO": "Indicates that the CSO
	// has set this charging profile."
	ChargingLimitSourceEnumStringTypeCSO = "CSO"
)
