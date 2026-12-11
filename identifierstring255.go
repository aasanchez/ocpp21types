package ocpp21types

import (
	"fmt"
	"strings"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*IdentifierString255)(nil)

// identifierString255Max is the maximum length of an IdentifierString255, in
// characters.
const identifierString255Max = 255

// IdentifierString255 is the OCPP 2.1 primitive datatype
// identifierString[0..255]: an identifier of at most 255 characters. Table 1
// says of identifierString: "This is a case-insensitive dataType and can only
// contain characters from the following character set: a-z, A-Z, 0-9, '*',
// '-', '_', '=', ':', '+', '|', '@', '.'" The length starts at 0, so an empty
// value is valid.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as identifierString[0..255].
type IdentifierString255 struct {
	value string
}

// NewIdentifierString255 creates an [IdentifierString255] from value. The value
// can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 255 characters (identifierString[0..255], section 2.1.4).
//   - Only characters of the identifierString character set: a-z, A-Z, 0-9,
//     '*', '-', '_', '=', ':', '+', '|', '@', '.' (section 2.1.4).
func NewIdentifierString255(value string) (IdentifierString255, error) {
	checked, err := newIdentifierString(
		value,
		identifierString255Max,
		"identifierString[0..255]",
	)

	return IdentifierString255{value: checked}, err
}

// Value returns the string value of the [IdentifierString255], with its case
// as received.
func (s IdentifierString255) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value
// with its case as received.
func (s IdentifierString255) String() string {
	return s.value
}

// Equal reports whether s and other are the same [IdentifierString255],
// ignoring case. Section 2.1.4 says identifierString "is a case-insensitive
// dataType", so "abc" and "ABC" are equal. The == operator compares
// case-sensitively; use Equal to compare as the spec does. A map key compares
// the same way as ==, so for a key that ignores case use
// strings.ToLower(s.String()).
func (s IdentifierString255) Equal(other IdentifierString255) bool {
	return strings.EqualFold(s.value, other.value)
}
