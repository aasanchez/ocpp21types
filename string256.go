package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String256)(nil)

// string256Max is the maximum length of a String256, in characters.
const string256Max = 256

// String256 is the OCPP 2.1 primitive datatype string[0..256]: a string of at
// most 256 characters. Table 1 says of string: "The characters defined in the
// UTF-8 character set are allowed to be used." The length starts at 0, so an
// empty value is valid. A string is case-sensitive: the == operator compares
// two values as the spec does.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..256].
type String256 struct {
	value string
}

// NewString256 creates a [String256] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 256 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..256], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString256(value string) (String256, error) {
	checked, err := newString(value, string256Max, "string[0..256]")

	return String256{value: checked}, err
}

// Value returns the string value of the [String256].
func (s String256) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String256) String() string {
	return s.value
}
