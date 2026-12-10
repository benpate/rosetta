package schema_test

import (
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

// requiredOptionalSchema is a map-backed Object schema with one REQUIRED property and one OPTIONAL
// property. It is the fixture for the MapTyper required/optional behavior tests below.
func requiredOptionalSchema() schema.Schema {
	return schema.New(schema.Object{
		Properties: schema.ElementMap{
			"required": schema.String{Required: true},
			"optional": schema.String{},
		},
	})
}

// TestValidateObject_Map_OptionalAbsent_RequiredPresent: the happy path. A map (IsMap() == true)
// that contains the required key but omits the optional key must validate cleanly -- an absent
// optional property is legitimately empty.
func TestValidateObject_Map_OptionalAbsent_RequiredPresent(t *testing.T) {

	s := requiredOptionalSchema()
	value := mapof.String{"required": "present"}

	err := s.Validate(value)
	require.Nil(t, err)
}

// TestValidateObject_Map_RequiredAbsent: the rule under test. A map that omits the REQUIRED key
// must FAIL validation, even though absent optional keys are tolerated. (If allowMissingKeys causes
// the required check to be skipped, this test fails -- which is the bug it guards against.)
func TestValidateObject_Map_RequiredAbsent(t *testing.T) {

	s := requiredOptionalSchema()
	value := mapof.String{"optional": "present"} // required key is missing

	err := s.Validate(value)
	require.NotNil(t, err)
}

// TestValidateObject_Map_RequiredPresentButEmpty: a present-but-empty required value must also fail,
// matching the non-map contract (Required + "" is invalid).
func TestValidateObject_Map_RequiredPresentButEmpty(t *testing.T) {

	s := requiredOptionalSchema()
	value := mapof.String{"required": ""}

	err := s.Validate(value)
	require.NotNil(t, err)
}

// TestValidateObject_Map_BothPresent: both keys present and non-empty validates cleanly.
func TestValidateObject_Map_BothPresent(t *testing.T) {

	s := requiredOptionalSchema()
	value := mapof.String{"required": "here", "optional": "also here"}

	err := s.Validate(value)
	require.Nil(t, err)
}

// TestValidateObject_Map_RequiredAbsentNamesFirstField confirms that a map missing several
// required keys fails on the first one in sorted order, and names it in the root message
func TestValidateObject_Map_RequiredAbsentNamesFirstField(t *testing.T) {

	s := schema.New(schema.Object{
		Properties: schema.ElementMap{
			"delta":   schema.String{Required: true},
			"alpha":   schema.String{Required: true},
			"charlie": schema.String{Required: true},
			"bravo":   schema.String{},
		},
	})

	// Go ranges over a map from a random start, so repeat the call to see more than one order
	for range 50 {
		err := s.Validate(mapof.String{})
		require.True(t, derp.IsValidation(err))
		require.Equal(t, "alpha: Required property is missing", derp.RootMessage(err))
	}

	// A present key is skipped, so the next missing one is reported
	err := s.Validate(mapof.String{"alpha": "here"})
	require.Equal(t, "charlie: Required property is missing", derp.RootMessage(err))
}
