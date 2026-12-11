package translate

import (
	"reflect"
	"testing"

	"github.com/benpate/rosetta/mapof"
	"github.com/benpate/rosetta/schema"
	"github.com/stretchr/testify/require"
)

// depthNode is a struct that can point to itself, for the cycle cases below
type depthNode struct {
	Next *depthNode
}

// TestIsTooDeep confirms which values the path rule refuses to copy
func TestIsTooDeep(t *testing.T) {

	selfMap := map[string]any{}
	selfMap["self"] = selfMap

	selfSlice := []any{nil}
	selfSlice[0] = selfSlice

	selfNode := &depthNode{}
	selfNode.Next = selfNode

	deepList := any("leaf")
	for range maxCopyDepth + 1 {
		deepList = []any{deepList}
	}

	require.True(t, isTooDeep(reflect.ValueOf(selfMap), 0))
	require.True(t, isTooDeep(reflect.ValueOf(selfSlice), 0))
	require.True(t, isTooDeep(reflect.ValueOf(selfNode), 0))
	require.True(t, isTooDeep(reflect.ValueOf(deepList), 0))

	require.False(t, isTooDeep(reflect.ValueOf(nil), 0))
	require.False(t, isTooDeep(reflect.ValueOf(make([]byte, 1_000_000)), 0))
	require.False(t, isTooDeep(reflect.ValueOf(mapof.Any{"a": []any{1, "b", map[string]any{"c": true}}}), 0))
	require.False(t, isTooDeep(reflect.ValueOf(&depthNode{Next: &depthNode{}}), 0))
}

// TestPath_ValueThatContainsItself confirms that the path rule returns an error for a value
// that contains itself, instead of overflowing the stack
func TestPath_ValueThatContainsItself(t *testing.T) {

	inner := map[string]any{}
	inner["self"] = inner

	s := schema.New(schema.Object{Properties: schema.ElementMap{"a": schema.Any{}, "b": schema.Any{}}})
	target := mapof.Any{}

	err := Pipeline{Path("a", "b")}.Execute(s, mapof.Any{"a": inner}, s, &target)
	require.Error(t, err)
	require.Empty(t, target)
}
