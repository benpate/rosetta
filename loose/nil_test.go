package loose

import (
	"encoding/xml"
	"net/http"
	"strings"
	"testing"

	"github.com/benpate/derp"
	"github.com/stretchr/testify/require"
)

// TestUnmarshal_NilReceiver proves that every unmarshaler returns an error for a nil receiver
func TestUnmarshal_NilReceiver(t *testing.T) {

	check := func(name string, unmarshal func() error) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			var err error
			require.NotPanics(t, func() { err = unmarshal() })
			require.Error(t, err)
			require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
		})
	}

	check("Int64.UnmarshalJSON", func() error { return (*Int64)(nil).UnmarshalJSON([]byte("1")) })
	check("String.UnmarshalJSON", func() error { return (*String)(nil).UnmarshalJSON([]byte(`"a"`)) })
	check("Template.UnmarshalJSON", func() error { return (*Template)(nil).UnmarshalJSON([]byte(`"a"`)) })
	check("Int64.UnmarshalXML", func() error {
		decoder := xml.NewDecoder(strings.NewReader("<a>1</a>"))
		return (*Int64)(nil).UnmarshalXML(decoder, xml.StartElement{})
	})
	check("Int64.UnmarshalXML with a nil decoder", func() error {
		var value Int64
		return value.UnmarshalXML(nil, xml.StartElement{})
	})
}
