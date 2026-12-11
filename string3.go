package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String3)(nil)

// string3Max is the maximum length of a String3, in characters.
const string3Max = 3

// String3 is the OCPP 2.1 primitive datatype string[0..3]: a string of at
// most 3 characters. Table 1 says of string: "The characters defined in the
// UTF-8 character set are allowed to be used." The length starts at 0, so an
// empty value is valid. A string is case-sensitive: the == operator compares
// two values as the spec does.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..3].
type String3 struct {
	value string
}

// NewString3 creates a [String3] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 3 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..3], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString3(value string) (String3, error) {
	checked, err := newString(value, string3Max, "string[0..3]")

	return String3{value: checked}, err
}

// Value returns the string value of the [String3].
func (s String3) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String3) String() string {
	return s.value
}
