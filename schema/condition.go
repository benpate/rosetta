package schema

import (
	"errors"
	"reflect"
	"strings"

	"github.com/benpate/derp"
	"github.com/benpate/exp"
	"github.com/benpate/rosetta/compare"
	"github.com/benpate/rosetta/convert"
	"github.com/benpate/rosetta/list"
)

/******************************************
 * Conditions
 *
 * required-if and valid-if share one evaluator.  A
 * condition is one `field operator value` predicate,
 * parsed when the schema loads and compared strictly
 * against the whole value when it is checked.
 ******************************************/

// errUnparseableCondition reports a condition not written as `field operator value`
var errUnparseableCondition = errors.New(
	"condition must be written as `field operator value`, with a supported operator",
)

// Match returns TRUE if the provided value (as accessed via this schema) matches the expression.
// A predicate value that begins with "$" names another field, read from the same value.
func (schema Schema) Match(value any, expression exp.Expression) (bool, error) {

	// RULE: A nil expression has no Match method to call
	if (expression == nil) || isNil(expression) {
		return false, derp.Internal("schema.Schema.Match", "Expression must not be nil")
	}

	var resultError error

	result := expression.Match(func(predicate exp.Predicate) bool {

		// RULE: The first predicate that cannot be evaluated decides the answer
		if resultError != nil {
			return false
		}

		isMatch, err := schema.matchPredicate(value, predicate)

		if err != nil {
			resultError = err
			return false
		}

		return isMatch
	})

	if resultError != nil {
		return false, resultError
	}

	return result, nil
}

// matchPredicate returns TRUE if the predicate holds for the value.  A predicate about an
// absent field is FALSE, and two values that cannot be compared are an error.
func (schema Schema) matchPredicate(value any, predicate exp.Predicate) (bool, error) {

	const location = "schema.Schema.matchPredicate"

	// Find the value of the field being tested
	fieldValue, isPresent, err := schema.conditionValue(value, predicate.Field)

	if err != nil {
		return false, derp.Wrap(err, location, "Reading the field", predicate.Field)
	}

	if !isPresent {
		return false, nil
	}

	// Find the value that it is compared with: another field, or a literal
	operand, isPresent, err := schema.operand(value, fieldValue, predicate.Value)

	if err != nil {
		return false, derp.Wrap(err, location, "Reading the operand", predicate.Field)
	}

	if !isPresent {
		return false, nil
	}

	// RULE: Values that cannot be compared, and an unknown operator, are the schema's mistake
	isMatch, err := compare.WithOperator(fieldValue, predicate.Operator, operand)

	if err != nil {
		return false, derp.Wrap(
			err, location, "Comparing values", predicate.Field, predicate.Operator,
		)
	}

	return isMatch, nil
}

// operand returns the value that a predicate compares its field with, and FALSE if it names an
// absent field.  A "$path" names another field, and a literal compared with a number is a number.
func (schema Schema) operand(value any, fieldValue any, literal any) (any, bool, error) {

	text, isString := literal.(string)

	if !isString {
		return literal, true, nil
	}

	// A "$path" reads another field, measured from the schema root
	if path, isPath := strings.CutPrefix(text, "$"); isPath && (path != "") {
		return schema.conditionValue(value, path)
	}

	// A condition is text, so a number written in one arrives as a string
	if isNumber(fieldValue) {
		return numberOperand(text), true, nil
	}

	return text, true, nil
}

// conditionValue returns the value of a field that a condition names, and FALSE if it is absent:
// a key that its map does not hold, or nil.
func (schema Schema) conditionValue(value any, path string) (any, bool, error) {

	const location = "schema.Schema.conditionValue"

	// RULE: A condition that names an undeclared field is the schema's mistake, never the visitor's
	if _, exists := schema.GetElement(path); !exists {
		return nil, false, derp.Internal(location, "Condition names an undeclared field", path)
	}

	result, err := schema.Get(value, path)

	if err != nil {

		if isMissingKey(schema, value, list.ByDot(path)) {
			return nil, false, nil
		}

		return nil, false, derp.Wrap(err, location, "Getting value", path)
	}

	result = pointedValue(result)

	if isNil(result) {
		return nil, false, nil
	}

	return result, true, nil
}

// numberOperand returns the text as a float64 when it reads as a number, and as itself otherwise
func numberOperand(text string) any {

	if number, isNumber := convert.FloatOk(text, 0); isNumber {
		return number
	}

	return text
}

// isNumber returns TRUE if the value is any integer or floating-point type
func isNumber(value any) bool {

	switch reflect.ValueOf(value).Kind() {

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}

	return false
}

// evaluateCondition returns TRUE if the condition holds for the value.  A condition that cannot
// be evaluated is an error, never a pass or a failure.
func (schema Schema) evaluateCondition(value any, condition string) (bool, error) {

	const location = "schema.Schema.evaluateCondition"

	// RULE: A schema built in Go never passed through UnmarshalMap, so it is parsed again here
	expression, err := parseCondition(condition)

	if err != nil {
		return false, derp.Wrap(err, location, "Parsing condition")
	}

	result, err := schema.Match(value, expression)

	if err != nil {
		return false, derp.Wrap(err, location, "Matching condition")
	}

	return result, nil
}

// parseCondition parses a condition, and refuses one that names no predicate or uses an
// operator that Match cannot evaluate
func parseCondition(condition string) (exp.Expression, error) {

	const location = "schema.parseCondition"

	expression := exp.Parse(condition)

	// RULE: exp.Parse answers malformed text with an Empty expression, which matches everything
	predicate, isPredicate := expression.(exp.Predicate)

	if !isPredicate {
		return nil, derp.Wrap(errUnparseableCondition, location, "Condition names no predicate")
	}

	if !isSupportedOperator(predicate.Operator) {
		return nil, derp.Wrap(
			errUnparseableCondition, location, "Unsupported operator", predicate.Operator,
		)
	}

	return expression, nil
}

// isSupportedOperator returns TRUE if compare.WithOperator can evaluate the operator
func isSupportedOperator(operator string) bool {

	switch operator {

	case exp.OperatorEqual, exp.OperatorNotEqual,
		exp.OperatorGreaterThan, exp.OperatorGreaterOrEqual,
		exp.OperatorLessThan, exp.OperatorLessOrEqual,
		exp.OperatorBeginsWith, exp.OperatorEndsWith,
		exp.OperatorContains, exp.OperatorContainedBy:
		return true
	}

	return false
}

// unmarshalCondition reads the condition at key from an element's map, and refuses one that
// cannot be parsed, so that a typo fails when the schema loads
func unmarshalCondition(data map[string]any, key string) (string, error) {

	condition := convert.String(data[key])

	if condition == "" {
		return "", nil
	}

	if _, err := parseCondition(condition); err != nil {
		return "", derp.Wrap(err, "schema.unmarshalCondition", "Reading condition", key)
	}

	return condition, nil
}

// unmarshalOptional reads a property or wildcard that an Object can do without.  An element that
// cannot be read is answered with nil, unless one of its conditions does not parse.
func unmarshalOptional(data map[string]any) (Element, error) {

	element, err := UnmarshalMap(data)

	// RULE: A condition that cannot be parsed fails the whole document, because skipping the
	// property would also drop the field that it guards
	if errors.Is(err, errUnparseableCondition) {
		return nil, err
	}

	if err != nil {
		return nil, nil
	}

	return element, nil
}

/******************************************
 * Field Values
 ******************************************/

// hasValue returns TRUE if the value at path is present and not empty, by the element's own test
func hasValue(schema Schema, element Element, path list.List, globalValue any) (bool, error) {

	// Find this element's value, measured from the schema root
	localValue, err := schema.Get(globalValue, path.String())

	if err == nil {
		return !isAbsent(element, localValue), nil
	}

	// RULE: A key that its map does not hold, or holds as nil, is an empty field
	if isMissingKey(schema, globalValue, path) {
		return false, nil
	}

	return false, derp.Wrap(err, "schema.hasValue", "Getting value", path.String())
}

// isAbsent returns TRUE if an element's value is empty: an Object must be nil, an Array must
// have no items, and anything else must be its zero value.
func isAbsent(element Element, value any) bool {

	// RULE: A struct hands back a pointer to its field, so the pointed-to value is what is tested
	value = pointedValue(value)

	switch element.(type) {

	case Object:
		return isNil(value)

	case Array:
		if length, isList := getLength(value); isList {
			return length == 0
		}

		return isNil(value)
	}

	return compare.IsZero(value)
}

// isMissingKey returns TRUE if the path's last segment is a key that its parent map does not
// hold, or holds as nil
func isMissingKey(schema Schema, globalValue any, path list.List) bool {

	// RULE: The root has no parent, so it is never a missing key
	if path.IsEmpty() {
		return false
	}

	parentPath := path.RemoveLast()
	parent, err := schema.Get(globalValue, parentPath.String())

	// A key beneath a missing key is missing too
	if err != nil {
		return isMissingKey(schema, globalValue, parentPath)
	}

	parent = pointedValue(parent)

	// RULE: A nil parent holds no keys
	if isNil(parent) {
		return true
	}

	reflected := reflect.ValueOf(parent)

	// RULE: Only a map with string keys can be asked, because a path segment is a string
	if (reflected.Kind() != reflect.Map) || (reflected.Type().Key().Kind() != reflect.String) {
		return false
	}

	key := reflect.ValueOf(path.Last()).Convert(reflected.Type().Key())
	found := reflected.MapIndex(key)

	return !found.IsValid() || isNil(found.Interface())
}
