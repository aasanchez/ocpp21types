//go:build !functional && !integration

package ocpp21types_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	types "github.com/evcorehq/ocpp21types"
)

// The maximum lengths of the string types (Part 2, Generic, section 2.1.4,
// Table 1: string[0..n]).
const (
	string3Length     = 3
	string8Length     = 8
	string16Length    = 16
	string20Length    = 20
	string25Length    = 25
	string32Length    = 32
	string48Length    = 48
	string50Length    = 50
	string60Length    = 60
	string64Length    = 64
	string80Length    = 80
	string88Length    = 88
	string100Length   = 100
	string128Length   = 128
	string160Length   = 160
	string200Length   = 200
	string255Length   = 255
	string256Length   = 256
	string500Length   = 500
	string512Length   = 512
	string800Length   = 800
	string1000Length  = 1000
	string1024Length  = 1024
	string2000Length  = 2000
	string2500Length  = 2500
	string5500Length  = 5500
	string10000Length = 10000
	string11000Length = 11000
	string17000Length = 17000
	string18000Length = 18000
	string32768Length = 32768
)

// The seeds that every string fuzz test starts from, with a string of the
// maximum length and one that is one character longer.
const (
	seedLetter      = "x"
	seedShort       = "a"
	seedWord        = "validstring"
	seedMultiByte   = "ñandú €"
	seedControlChar = "\x00hidden"
	seedInvalidUTF8 = "\xff\xfe"
)

// text is the method set that the string and identifierString types share.
type text interface {
	comparable
	Value() string
	String() string
}

func FuzzString3(f *testing.F) {
	fuzzString(f, string3Length, types.NewString3)
}

func FuzzString8(f *testing.F) {
	fuzzString(f, string8Length, types.NewString8)
}

func FuzzString16(f *testing.F) {
	fuzzString(f, string16Length, types.NewString16)
}

func FuzzString20(f *testing.F) {
	fuzzString(f, string20Length, types.NewString20)
}

func FuzzString25(f *testing.F) {
	fuzzString(f, string25Length, types.NewString25)
}

func FuzzString32(f *testing.F) {
	fuzzString(f, string32Length, types.NewString32)
}

func FuzzString48(f *testing.F) {
	fuzzString(f, string48Length, types.NewString48)
}

func FuzzString50(f *testing.F) {
	fuzzString(f, string50Length, types.NewString50)
}

func FuzzString60(f *testing.F) {
	fuzzString(f, string60Length, types.NewString60)
}

func FuzzString64(f *testing.F) {
	fuzzString(f, string64Length, types.NewString64)
}

func FuzzString80(f *testing.F) {
	fuzzString(f, string80Length, types.NewString80)
}

func FuzzString88(f *testing.F) {
	fuzzString(f, string88Length, types.NewString88)
}

func FuzzString100(f *testing.F) {
	fuzzString(f, string100Length, types.NewString100)
}

func FuzzString128(f *testing.F) {
	fuzzString(f, string128Length, types.NewString128)
}

func FuzzString160(f *testing.F) {
	fuzzString(f, string160Length, types.NewString160)
}

func FuzzString200(f *testing.F) {
	fuzzString(f, string200Length, types.NewString200)
}

func FuzzString255(f *testing.F) {
	fuzzString(f, string255Length, types.NewString255)
}

func FuzzString256(f *testing.F) {
	fuzzString(f, string256Length, types.NewString256)
}

func FuzzString500(f *testing.F) {
	fuzzString(f, string500Length, types.NewString500)
}

func FuzzString512(f *testing.F) {
	fuzzString(f, string512Length, types.NewString512)
}

func FuzzString800(f *testing.F) {
	fuzzString(f, string800Length, types.NewString800)
}

func FuzzString1000(f *testing.F) {
	fuzzString(f, string1000Length, types.NewString1000)
}

func FuzzString1024(f *testing.F) {
	fuzzString(f, string1024Length, types.NewString1024)
}

func FuzzString2000(f *testing.F) {
	fuzzString(f, string2000Length, types.NewString2000)
}

func FuzzString2500(f *testing.F) {
	fuzzString(f, string2500Length, types.NewString2500)
}

func FuzzString5500(f *testing.F) {
	fuzzString(f, string5500Length, types.NewString5500)
}

func FuzzString10000(f *testing.F) {
	fuzzString(f, string10000Length, types.NewString10000)
}

func FuzzString11000(f *testing.F) {
	fuzzString(f, string11000Length, types.NewString11000)
}

func FuzzString17000(f *testing.F) {
	fuzzString(f, string17000Length, types.NewString17000)
}

func FuzzString18000(f *testing.F) {
	fuzzString(f, string18000Length, types.NewString18000)
}

func FuzzString32768(f *testing.F) {
	fuzzString(f, string32768Length, types.NewString32768)
}

// fuzzString fuzzes the constructor build of a string type whose maximum
// length is maxLength characters. It accepts input exactly when input is
// valid UTF-8 ("The characters defined in the UTF-8 character set are
// allowed to be used") of at most maxLength characters.
func fuzzString[T text](
	f *testing.F,
	maxLength int,
	build func(string) (T, error),
) {
	f.Helper()

	maxText := strings.Repeat(seedLetter, maxLength)

	f.Add("")
	f.Add(seedShort)
	f.Add(seedWord)
	f.Add(seedMultiByte)
	f.Add(maxText)
	f.Add(maxText + seedLetter)
	f.Add(seedControlChar)
	f.Add(seedInvalidUTF8)

	f.Fuzz(func(t *testing.T, input string) {
		skipLarge(t, input)

		value, err := build(input)
		checkText(t, input, value, err, func(input string) bool {
			return utf8.ValidString(input) &&
				utf8.RuneCountInString(input) <= maxLength
		})
	})
}

// checkText checks the result of a string or identifierString constructor
// for input: an error exactly when isValid reports false, and on success a
// value that returns input unchanged.
func checkText[T text](
	t *testing.T,
	input string,
	value T,
	err error,
	isValid func(string) bool,
) {
	t.Helper()

	if err != nil {
		checkRejected(t, value, err, isLengthOrCharsetError)
	}

	if (err == nil) != isValid(input) {
		t.Fatalf("input %q: error = %v, valid = %t", input, err,
			isValid(input))
	}

	if err != nil {
		return
	}

	if value.Value() != input || value.String() != input {
		t.Fatalf("Value() = %q, String() = %q, want %q",
			value.Value(), value.String(), input)
	}
}
