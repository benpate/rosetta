package mapof

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// TestTemplate_ScalarGettersTrimWithoutData proves that a scalar getter reads a plain string the
// same way whether or not it is given data to render against.
func TestTemplate_ScalarGettersTrimWithoutData(t *testing.T) {

	template := Template{
		"int":   " 6 ",
		"bool":  " true ",
		"float": " 1.5 ",
		"time":  " 2024-01-10 ",
		"text":  " keep ",
	}

	for name, data := range map[string]any{"without data": nil, "with data": Any{}} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, 6, template.GetInt("int", data))
			require.Equal(t, int64(6), template.GetInt64("int", data))
			require.True(t, template.GetBool("bool", data))
			require.Equal(t, 1.5, template.GetFloat("float", data))
			require.Equal(t, time.Date(2024, 1, 10, 0, 0, 0, 0, time.UTC), template.GetTime("time", data))

			// A string getter is not a scalar read, and keeps its whitespace
			require.Equal(t, " keep ", template.GetString("text", data))
		})
	}
}
