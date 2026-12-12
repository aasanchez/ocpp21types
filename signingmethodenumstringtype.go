package ocpp21types

// SigningMethodEnumStringType values, as defined in OCPP 2.1 Edition 2, Part
// 2 - Appendices, section 7.4 SigningMethodEnumStringType: "Standardized
// values for the signingMethod in a SignedMeterValueType."
//
// SigningMethodEnumStringType is not a Go type. The spec writes the
// signingMethod field of [SignedMeterValueType] as string[0..50], so a value
// is a [String50], and other values are allowed. Pass a constant to
// [NewString50], for example
// NewString50(SigningMethodEnumStringTypeECDSAsecp256r1SHA256). The package
// does not check that a value is in this list.
//
// The section adds the algorithm, curve, key length and hash algorithm of
// each value: "Columns Algorithm, Curve, Key Length and Hash Algorithm are
// for information only and not part of the standardized value." The
// comment of each constant lists them.
//
// Spec: OCPP 2.1 Edition 2, Part 2 - Appendices, section 7.4
// SigningMethodEnumStringType.
const (
	// SigningMethodEnumStringTypeECDSAsecp192k1SHA256 is
	// "ECDSA-secp192k1-SHA256": ECDSA, curve secp192k1, 192 bits, SHA-256.
	SigningMethodEnumStringTypeECDSAsecp192k1SHA256 = "ECDSA-secp192k1-SHA256"
	// SigningMethodEnumStringTypeECDSAsecp256k1SHA256 is
	// "ECDSA-secp256k1-SHA256": ECDSA, curve secp256k1, 256 bits, SHA-256.
	SigningMethodEnumStringTypeECDSAsecp256k1SHA256 = "ECDSA-secp256k1-SHA256"
	// SigningMethodEnumStringTypeECDSAsecp192r1SHA256 is
	// "ECDSA-secp192r1-SHA256": ECDSA, curve secp192r1, 192 bits, SHA-256.
	SigningMethodEnumStringTypeECDSAsecp192r1SHA256 = "ECDSA-secp192r1-SHA256"
	// SigningMethodEnumStringTypeECDSAsecp256r1SHA256 is
	// "ECDSA-secp256r1-SHA256": ECDSA, curve secp256r1, 256 bits, SHA-256.
	SigningMethodEnumStringTypeECDSAsecp256r1SHA256 = "ECDSA-secp256r1-SHA256"
	// SigningMethodEnumStringTypeECDSAbrainpool256r1SHA256 is
	// "ECDSA-brainpool256r1-SHA256": ECDSA, curve brainpool256r1, 256 bits,
	// SHA-256.
	//nolint:revive // The name and the value come from section 7.4.
	SigningMethodEnumStringTypeECDSAbrainpool256r1SHA256 = "ECDSA-brainpool256r1-SHA256"
	// SigningMethodEnumStringTypeECDSAsecp384r1SHA256 is
	// "ECDSA-secp384r1-SHA256": ECDSA, curve secp384r1, 384 bits, SHA-256.
	SigningMethodEnumStringTypeECDSAsecp384r1SHA256 = "ECDSA-secp384r1-SHA256"
	// SigningMethodEnumStringTypeECDSAbrainpool384r1SHA256 is
	// "ECDSA-brainpool384r1-SHA256": ECDSA, curve brainpool384r1, 384 bits,
	// SHA-256.
	//nolint:revive // The name and the value come from section 7.4.
	SigningMethodEnumStringTypeECDSAbrainpool384r1SHA256 = "ECDSA-brainpool384r1-SHA256"
)
