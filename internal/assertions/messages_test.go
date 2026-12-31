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
		"InEpsilonSlice/type":     func(t T, msg ...any) bool { return InEpsilonSlice(t, ints, []int64{1, 2}, 0.1, msg...) },
		"InEpsilonSlice/length":   func(t T, msg ...any) bool { return InEpsilonSlice(t, ints, []int{1}, 0.1, msg...) },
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

// TestValueInMessage checks that a failure prints values in go syntax, whatever their type.
//
// The verb %q prints the integer 42 as '*', and nil as %!q(<nil>).
func TestValueInMessage(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		assertion func(T) bool
		want      string
	}{
		"Subset/list is an int": {
			func(t T) bool { return Subset(t, 42, []int{1}) }, "42 has an unsupported type int",
		},
		"Subset/list is an int, subset is nil": {
			func(t T) bool { return Subset(t, 42, nil) }, "42 has an unsupported type int",
		},
		"Subset/subset is a string": {
			func(t T) bool { return Subset(t, []int{1}, "a") }, `"a" has an unsupported type string`,
		},
		"Subset/list is nil": {
			func(t T) bool { return Subset(t, nil, []int{42}) }, "[]int{42} is not a subset of the empty set",
		},
		"NotSubset/subset is an int": {
			func(t T) bool { return NotSubset(t, []int{1}, 42) }, "42 has an unsupported type int",
		},
		"ElementsMatch/list is an int": {
			func(t T) bool { return ElementsMatch(t, 42, []int{1}) }, "42 has an unsupported type int, expecting array or slice",
		},
		"ElementsMatch/list is nil": {
			func(t T) bool { return ElementsMatch(t, nil, []int{1}) }, "<nil> has an unsupported type <nil>, expecting array or slice",
		},
		"InDeltaMapValues/int key": {
			func(t T) bool { return InDeltaMapValues(t, map[int]int{42: 1}, map[int]int{1: 1}, 0) }, "missing key 42 in actual map",
		},
		"InDeltaMapValues/string key": {
			func(t T) bool { return InDeltaMapValues(t, map[string]int{"a": 1}, map[string]int{"b": 1}, 0) }, `missing key "a" in actual map`,
		},
		"InDeltaMapValues/any key": {
			func(t T) bool { return InDeltaMapValues(t, map[any]int{"a": 1}, map[string]int{"b": 1}, 0) }, `missing key "a" in actual map`,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			mock := new(captureT)
			if tc.assertion(mock) {
				t.Error("expected the assertion to fail")
			}
			if !strings.Contains(mock.msg, "\t"+tc.want+"\n") {
				t.Errorf("expected the failure to contain %q, got:%s", tc.want, mock.msg)
			}
		})
	}
}
