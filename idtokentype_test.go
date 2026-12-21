//go:build !functional && !integration

package ocpp21types

import "testing"

// testIdToken is an idToken of a type ISO14443 card.
const testIdToken = "04A1B2C3"

// idTokenFields returns the fields of an IdTokenType with idToken and
// tokenType.
func idTokenFields(
	t *testing.T,
	idToken string,
	tokenType string,
) IdTokenTypeFields {
	t.Helper()

	return IdTokenTypeFields{
		IdToken: must[IdentifierString255](t)(
			NewIdentifierString255(idToken),
		),
		Type:           must[String20](t)(NewString20(tokenType)),
		AdditionalInfo: nil,
		CustomData:     nil,
	}
}

func TestNewIdTokenType(t *testing.T) {
	t.Parallel()

	info := NewAdditionalInfoType(AdditionalInfoTypeFields{
		AdditionalIdToken: IdentifierString255{},
		Type:              String50{},
		CustomData:        nil,
	})
	fields := idTokenFields(t, testIdToken, IdTokenEnumStringTypeISO14443)
	fields.AdditionalInfo = []AdditionalInfoType{info}

	idToken := must[IdTokenType](t)(NewIdTokenType(fields))

	fields.AdditionalInfo[firstIndex] = AdditionalInfoType{}
	returned := idToken.AdditionalInfo()
	returned[firstIndex] = AdditionalInfoType{}

	if idToken.IdToken().Value() != testIdToken ||
		idToken.Type().Value() != IdTokenEnumStringTypeISO14443 ||
		len(idToken.AdditionalInfo()) != oneItem ||
		idToken.AdditionalInfo()[firstIndex].String() != info.String() ||
		idToken.CustomData() != nil {
		t.Errorf(errAccessorsFmt, idToken)
	}

	wantString(t, idToken.String(),
		"IdTokenType{idToken: 04A1B2C3, type: ISO14443, "+
			"additionalInfo: [1 item]}")
}

func TestNewIdTokenType_EmptyAdditionalInfo(t *testing.T) {
	t.Parallel()

	fields := idTokenFields(t, testIdToken, IdTokenEnumStringTypeLocal)
	fields.AdditionalInfo = []AdditionalInfoType{}

	idToken := must[IdTokenType](t)(NewIdTokenType(fields))
	if idToken.AdditionalInfo() != nil {
		t.Errorf(ErrorMethodMismatch, "AdditionalInfo()", "[]", nil)
	}
}

// TestNewIdTokenType_OpenType checks that type takes any string[0..20]:
// an empty type and a type outside the IdTokenEnumStringType values are
// valid, and so is the zero value IdTokenType{}.
func TestNewIdTokenType_OpenType(t *testing.T) {
	t.Parallel()

	for _, tokenType := range []string{"", testUnknownValue} {
		idToken, err := NewIdTokenType(
			idTokenFields(t, testIdToken, tokenType),
		)
		if err != nil || idToken.Type().Value() != tokenType {
			t.Errorf(errUnexpectedFmt, err)
		}
	}

	err := IdTokenType{}.validate()
	if err != nil {
		t.Errorf(errUnexpectedFmt, err)
	}
}

func TestNewIdTokenType_NoAuthorization(t *testing.T) {
	t.Parallel()

	_, err := NewIdTokenType(
		idTokenFields(t, "", IdTokenEnumStringTypeNoAuthorization),
	)
	if err != nil {
		t.Fatalf(errUnexpectedFmt, err)
	}

	_, err = NewIdTokenType(
		idTokenFields(t, testIdToken, IdTokenEnumStringTypeNoAuthorization),
	)
	requireValidationError(t, err, ValidationError{
		Field:   "idToken",
		Type:    "identifierString[0..255]",
		Value:   testIdToken,
		Rule:    noAuthorizationRule,
		Section: idTokenEnumStringSection,
		Err:     ErrInvalidValue,
	})
}
