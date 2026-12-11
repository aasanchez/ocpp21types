package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String32768)(nil)

// string32768Max is the maximum length of a String32768, in characters.
const string32768Max = 32768

// String32768 is the OCPP 2.1 primitive datatype string[0..32768]: a string of
// at most 32768 characters. Table 1 says of string: "The characters defined in
// the UTF-8 character set are allowed to be used." The length starts at 0, so
// an empty value is valid. A string is case-sensitive: the == operator compares
// two values as the spec does.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..32768].
type String32768 struct {
	value string
}

// NewString32768 creates a [String32768] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 32768 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..32768], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString32768(value string) (String32768, error) {
	checked, err := newString(value, string32768Max, "string[0..32768]")

	return String32768{value: checked}, err
}

// Value returns the string value of the [String32768].
func (s String32768) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String32768) String() string {
	return s.value
}
