package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String88)(nil)

// string88Max is the maximum length of a String88, in characters.
const string88Max = 88

// String88 is the OCPP 2.1 primitive datatype string[0..88]: a string of at
// most 88 characters. Table 1 says of string: "The characters defined in the
// UTF-8 character set are allowed to be used." The length starts at 0, so an
// empty value is valid. A string is case-sensitive: the == operator compares
// two values as the spec does.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..88].
type String88 struct {
	value string
}

// NewString88 creates a [String88] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 88 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..88], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString88(value string) (String88, error) {
	checked, err := newString(value, string88Max, "string[0..88]")

	return String88{value: checked}, err
}

// Value returns the string value of the [String88].
func (s String88) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String88) String() string {
	return s.value
}
