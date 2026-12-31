// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package assertions

import (
	"go/ast"
	"go/parser"
	"go/token"
	"iter"
	"maps"
	"path/filepath"
	"strings"
	"testing"
)

// TestCallerMessage checks that a failure shows the message from the caller, formatted with its arguments.
func TestCallerMessage(t *testing.T) {
	t.Parallel()

	for name, assertion := range callerMessageCases() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			const label = "Messages:"

			with := new(captureT)
			assertion(with, "case %d", 42)
			if want := label + "   \tcase 42\n"; !strings.Contains(with.msg, want) {
				t.Errorf("expected the failure to contain %q, got:%s", want, with.msg)
			}

			without := new(captureT)
			assertion(without)
			if !without.failed || strings.Contains(without.msg, label) {
				t.Errorf("expected a failure without a message from the caller, got:%s", without.msg)
			}
		})
	}
}

func callerMessageCases() iter.Seq2[string, func(T, ...any) bool] {
	ints := []int{1, 2}
	keys := map[string]int{"a": 1}

	return maps.All(map[string]func(T, ...any) bool{
		"NotElementsMatch":        func(t T, msg ...any) bool { return NotElementsMatch(t, ints, ints, msg...) },
		"NotElementsMatch/empty":  func(t T, msg ...any) bool { return NotElementsMatch(t, []int{}, []int{}, msg...) },
		"NotElementsMatchT":       func(t T, msg ...any) bool { return NotElementsMatchT(t, ints, ints, msg...) },
		"NotElementsMatchT/empty": func(t T, msg ...any) bool { return NotElementsMatchT(t, []int{}, []int{}, msg...) },
		"SliceEqualT":             func(t T, msg ...any) bool { return SliceEqualT(t, ints, nil, msg...) },
		"SliceNotEqualT":          func(t T, msg ...any) bool { return SliceNotEqualT(t, ints, ints, msg...) },
		"MapEqualT":               func(t T, msg ...any) bool { return MapEqualT(t, keys, nil, msg...) },
		"MapNotEqualT":            func(t T, msg ...any) bool { return MapNotEqualT(t, keys, keys, msg...) },
	})
}

// TestMsgAndArgsExpanded parses this package to find calls that pass msgAndArgs to a variadic function without "...".
//
// Such a call compiles, and go vet does not detect it: the message becomes a slice wrapped in another slice.
func TestMsgAndArgsExpanded(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}

	fset := token.NewFileSet()
	parsed := make([]*ast.File, 0, len(files))
	variadic := make(map[string]bool)
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}

		file, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, file)

		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || len(fn.Type.Params.List) == 0 {
				continue
			}
			last := fn.Type.Params.List[len(fn.Type.Params.List)-1]
			if _, ok := last.Type.(*ast.Ellipsis); ok {
				variadic[fn.Name.Name] = true
			}
		}
	}
	if !variadic["Fail"] {
		t.Fatal("expected to find the declaration of Fail")
	}

	for _, file := range parsed {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || call.Ellipsis.IsValid() || len(call.Args) == 0 {
				return true
			}
			fn, isIdent := call.Fun.(*ast.Ident)
			arg, isArgIdent := call.Args[len(call.Args)-1].(*ast.Ident)
			if isIdent && isArgIdent && variadic[fn.Name] && arg.Name == "msgAndArgs" {
				t.Errorf(`%s: %s is called with msgAndArgs, expected "msgAndArgs..."`, fset.Position(call.Pos()), fn.Name)
			}

			return true
		})
	}
}
