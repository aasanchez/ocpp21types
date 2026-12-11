package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String60)(nil)

// string60Max is the maximum length of a String60, in characters.
const string60Max = 60

// String60 is the OCPP 2.1 primitive datatype string[0..60]: a string of at
// most 60 characters. Table 1 says of string: "The characters defined in the
// UTF-8 character set are allowed to be used." The length starts at 0, so an
// empty value is valid. A string is case-sensitive: the == operator compares
// two values as the spec does.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..60].
type String60 struct {
	value string
}

// NewString60 creates a [String60] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 60 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..60], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString60(value string) (String60, error) {
	checked, err := newString(value, string60Max, "string[0..60]")

	return String60{value: checked}, err
}

// Value returns the string value of the [String60].
func (s String60) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String60) String() string {
	return s.value
}
