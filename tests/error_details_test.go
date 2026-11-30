package tests

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// derpPath is the import path of the error library whose calls this gate inspects.
const derpPath = "github.com/benpate/derp"

// TestErrorDetails_AreNamesNotData type-checks every rosetta package, and requires each detail
// passed to a derp function to be a string, an integer, or an error.
func TestErrorDetails_AreNamesNotData(t *testing.T) {

	fileSet := token.NewFileSet()
	sourceImporter := importer.ForCompiler(fileSet, "source", nil)
	errorType := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

	directories := map[string][]*ast.File{}

	// Parse every non-test Go file, grouped by its directory
	walkErr := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {

		if err != nil {
			return err
		}

		if entry.IsDir() && strings.HasPrefix(entry.Name(), ".") && entry.Name() != ".." {
			return filepath.SkipDir
		}

		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		file, err := parser.ParseFile(fileSet, path, nil, 0)

		if err != nil {
			return err
		}

		directory := filepath.Dir(path)
		directories[directory] = append(directories[directory], file)
		return nil
	})

	require.NoError(t, walkErr)
	require.NotEmpty(t, directories)

	failures := make([]string, 0)
	inspected := 0

	for directory, files := range directories {

		info := &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{},
			Uses:  map[*ast.Ident]types.Object{},
		}

		config := types.Config{Importer: sourceImporter}
		_, err := config.Check(directory, fileSet, files, info)
		require.NoError(t, err, directory)

		for _, file := range files {
			ast.Inspect(file, func(node ast.Node) bool {

				call, isCall := node.(*ast.CallExpr)

				if !isCall {
					return true
				}

				signature, isDerp := derpSignature(info, call)

				if !isDerp || !signature.Variadic() {
					return true
				}

				inspected++
				position := fileSet.Position(call.Pos())
				where := position.Filename + ":" + strconv.Itoa(position.Line)

				// RULE: A spread hands over a whole collection, so it is refused outright
				if call.Ellipsis.IsValid() {
					failures = append(failures, where+" spreads a slice into the details")
					return true
				}

				for _, detail := range call.Args[min(signature.Params().Len()-1, len(call.Args)):] {

					detailType := info.TypeOf(detail)

					if isNameType(detailType, errorType) {
						continue
					}

					failures = append(failures, where+" passes a "+detailType.String()+" as a detail")
				}

				return true
			})
		}
	}

	// The gate is worthless if it silently stops finding calls to inspect
	require.Greater(t, inspected, 200)
	require.Empty(t, failures, strings.Join(failures, "\n"))
}

// derpSignature returns the signature of a call when it targets a function in the derp package.
func derpSignature(info *types.Info, call *ast.CallExpr) (*types.Signature, bool) {

	selector, isSelector := call.Fun.(*ast.SelectorExpr)

	if !isSelector {
		return nil, false
	}

	function, isFunction := info.Uses[selector.Sel].(*types.Func)

	if !isFunction || function.Pkg() == nil || function.Pkg().Path() != derpPath {
		return nil, false
	}

	signature, isSignature := function.Type().(*types.Signature)
	return signature, isSignature
}

// isNameType reports whether a detail's type can only name something: a string, an integer,
// or an error that is being passed along.
func isNameType(detailType types.Type, errorType *types.Interface) bool {

	if detailType == nil {
		return false
	}

	if types.Implements(detailType, errorType) {
		return true
	}

	basic, isBasic := detailType.Underlying().(*types.Basic)

	if !isBasic {
		return false
	}

	return basic.Info()&(types.IsString|types.IsInteger) != 0
}
