package null

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/stretchr/testify/require"
)

// TestNilReceiver_Setters proves that Set and Unset on a nil receiver do nothing
func TestNilReceiver_Setters(t *testing.T) {

	require.NotPanics(t, func() {
		(*Bool)(nil).Set(true)
		(*Bool)(nil).Unset()
		(*Float)(nil).Set(1)
		(*Float)(nil).Unset()
		(*Int)(nil).Set(1)
		(*Int)(nil).Unset()
		(*Int64)(nil).Set(1)
		(*Int64)(nil).Unset()
		(*String)(nil).Set("a")
		(*String)(nil).Unset()
		(*Object[int])(nil).Set(1)
		(*Object[int])(nil).Unset()
	})
}

// TestNilReceiver_UnmarshalJSON proves that UnmarshalJSON returns an error for a nil receiver
func TestNilReceiver_UnmarshalJSON(t *testing.T) {

	check := func(name string, unmarshal func() error) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			var err error
			require.NotPanics(t, func() { err = unmarshal() })
			require.Error(t, err)
			require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
		})
	}

	check("Bool", func() error { return (*Bool)(nil).UnmarshalJSON([]byte("true")) })
	check("Float", func() error { return (*Float)(nil).UnmarshalJSON([]byte("1")) })
	check("Int", func() error { return (*Int)(nil).UnmarshalJSON([]byte("1")) })
	check("Int64", func() error { return (*Int64)(nil).UnmarshalJSON([]byte("1")) })
	check("String", func() error { return (*String)(nil).UnmarshalJSON([]byte(`"a"`)) })
	check("Object", func() error { return (*Object[int])(nil).UnmarshalJSON([]byte("1")) })
}
