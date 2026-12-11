package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String1024)(nil)

// string1024Max is the maximum length of a String1024, in characters.
const string1024Max = 1024

// String1024 is the OCPP 2.1 primitive datatype string[0..1024]: a string of at
// most 1024 characters. Table 1 says of string: "The characters defined in the
// UTF-8 character set are allowed to be used." The length starts at 0, so an
// empty value is valid. A string is case-sensitive: the == operator compares
// two values as the spec does.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..1024].
type String1024 struct {
	value string
}

// NewString1024 creates a [String1024] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 1024 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..1024], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString1024(value string) (String1024, error) {
	checked, err := newString(value, string1024Max, "string[0..1024]")

	return String1024{value: checked}, err
}

// Value returns the string value of the [String1024].
func (s String1024) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String1024) String() string {
	return s.value
}
