package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String11000)(nil)

// string11000Max is the maximum length of a String11000, in characters.
const string11000Max = 11000

// String11000 is the OCPP 2.1 primitive datatype string[0..11000]: a string of
// at most 11000 characters. Table 1 says of string: "The characters defined in
// the UTF-8 character set are allowed to be used." The length starts at 0, so
// an empty value is valid. A string is case-sensitive: the == operator compares
// two values as the spec does.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..11000].
type String11000 struct {
	value string
}

// NewString11000 creates a [String11000] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 11000 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..11000], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString11000(value string) (String11000, error) {
	checked, err := newString(value, string11000Max, "string[0..11000]")

	return String11000{value: checked}, err
}

// Value returns the string value of the [String11000].
func (s String11000) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String11000) String() string {
	return s.value
}
