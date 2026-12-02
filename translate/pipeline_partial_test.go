package translate

import (
	"net/http"
	"testing"

	"github.com/benpate/derp"
	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

// TestPipeline_FailedLoadReturnsNothing pins that a constructor that fails returns no Pipeline,
// so a caller that ignores the error cannot run a partly built one
func TestPipeline_FailedLoadReturnsNothing(t *testing.T) {

	good := map[string]any{"value": "x", "target": "name"}
	bad := map[string]any{"unknown-rule": true}

	pipeline, err := NewFromMap(good, bad)
	require.Error(t, err)
	require.Nil(t, pipeline)

	pipeline, err = NewFromJSON(`[{"value": "x", "target": "name"}, {"unknown-rule": true}]`)
	require.Error(t, err)
	require.Nil(t, pipeline)

	pipelines, err := NewSliceOfPipelines([][]map[string]any{{good}, {bad}})
	require.Error(t, err)
	require.Nil(t, pipelines)
}

// TestPipeline_EmptyRuleIsAnError pins that a rule with no Runner fails the pipeline with an
// error, never a panic
func TestPipeline_EmptyRuleIsAnError(t *testing.T) {

	anySchema := schema.New(schema.Object{Wildcard: schema.Any{}})
	target := mapof.NewAny()
	pipeline := Pipeline{Value("x", "name"), Rule{}}

	require.NotPanics(t, func() {
		err := pipeline.Execute(anySchema, mapof.Any{}, anySchema, &target)
		require.Equal(t, http.StatusInternalServerError, derp.ErrorCode(err))
	})
}
