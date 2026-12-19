package ocpp21types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = (*String17000)(nil)

// string17000Max is the maximum length of a String17000, in characters.
const string17000Max = 17000

// String17000 is the OCPP 2.1 primitive datatype string[0..17000]: a string of
// at most 17000 characters. Table 1 says of string: "The characters defined in
// the UTF-8 character set are allowed to be used." The length starts at 0, so
// an empty value is valid. A string is case-sensitive: the == operator compares
// two values as the spec does.
//
// Spec: OCPP 2.1 Edition 2, Part 2, Generic, section 2.1.4 Primitive
// Datatypes. The field tables write the length as string[0..17000].
type String17000 struct {
	value string
}

// NewString17000 creates a [String17000] from value. The value can be empty.
//
// It returns an error that joins one [*ValidationError] for each rule that
// fails (see [ValidationErrors]). Each one wraps [ErrInvalidValue]. The
// rules:
//   - At most 17000 characters, counted as Unicode code points, as the JSON
//     schemas count maxLength (string[0..17000], section 2.1.4).
//   - Valid UTF-8 (section 2.1.4).
func NewString17000(value string) (String17000, error) {
	checked, err := newString(value, string17000Max, "string[0..17000]")

	return String17000{value: checked}, err
}

// Value returns the string value of the [String17000].
func (s String17000) Value() string {
	return s.value
}

// String implements the [fmt.Stringer] interface, returning the string value.
func (s String17000) String() string {
	return s.value
}
