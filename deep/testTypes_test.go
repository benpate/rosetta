package deep

import "errors"

// These types have the same layout as the MongoDB driver's primitive.A, M, DateTime, and
// ObjectID. Rosetta does not import the driver, so Clone and Remove reach them by reflection.
type (
	testArray    []any
	testDocument map[string]any
	testDateTime int64
	testObjectID [12]byte
)

// These types have the same layout as the driver's Decimal128, Timestamp, Regex, and Null:
// structs that hold no map, slice, or pointer
type (
	testDecimal   struct{ h, l uint64 }
	testTimestamp struct{ T, I uint32 }
	testRegex     struct{ Pattern, Options string }
	testNull      struct{}
)

// These simple structs are written out with a property that Remove is asked to delete, under
// the field's Go name, its lowercase name, a json tag, a bson tag, and one level down
type (
	testFieldNamed struct{ To, Bcc string }
	testFieldLower struct{ To, BCC string }
	testFieldJSON  struct {
		Hidden string `json:"bcc,omitempty"`
	}
	testFieldBSON struct {
		Hidden string `bson:"bcc"`
	}
	testFieldNested  struct{ Inner testFieldJSON }
	testFieldArray   struct{ Inner [2]testFieldBSON }
	testFieldSkipped struct {
		bcc     string
		Ignored string `json:"-" bson:"-"`
		Renamed string `json:"blindCopy"`
	}
)

// testStruct is a type that Clone and Remove refuse, because it holds a map
type testStruct struct {
	Secret string
	Hidden map[string]any
}

// testCloner is a struct that clones itself, and counts how often it was asked
type testCloner struct {
	Name   string
	Copies *int
}

// DeepClone returns this value, and records the call
func (value testCloner) DeepClone(Counter) (any, error) {
	*value.Copies++
	return value, nil
}

// testWrongCloner is a Cloner that returns a different type than its own
type testWrongCloner struct{}

// DeepClone returns a string, which no container of testWrongCloner can hold
func (testWrongCloner) DeepClone(Counter) (any, error) {
	return "not a testWrongCloner", nil
}

// testFailingCloner is a Cloner and a Remover that always fails
type testFailingCloner struct{}

// DeepClone always fails
func (testFailingCloner) DeepClone(Counter) (any, error) {
	return "partial", errors.New("copy failed")
}

// DeepRemove always fails
func (testFailingCloner) DeepRemove(Counter, Matcher) error {
	return errors.New("remove failed")
}

// testRemover is a struct that records which of its names the Matcher selected
type testRemover struct {
	Names   []string
	Removed *[]string
}

// DeepRemove records the names that match
func (value testRemover) DeepRemove(_ Counter, match Matcher) error {

	for _, name := range value.Names {
		if match(name) {
			*value.Removed = append(*value.Removed, name)
		}
	}

	return nil
}

// testBox is a pointer type that copies and searches the value it holds, one level deeper
type testBox struct {
	Child any
	Depth int // The depth of the Counter that DeepClone or DeepRemove was last handed
}

// DeepClone returns a new box that holds a deep copy of the child
func (box *testBox) DeepClone(counter Counter) (any, error) {

	box.Depth = counter.depth

	child, err := CloneWith(box.Child, counter.Next())

	if err != nil {
		return nil, err
	}

	return &testBox{Child: child}, nil
}

// DeepRemove deletes the named properties from the child
func (box *testBox) DeepRemove(counter Counter, match Matcher) error {
	box.Depth = counter.depth
	return RemoveWith(box.Child, counter.Next(), match)
}
