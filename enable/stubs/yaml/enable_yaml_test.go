// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"fmt"
	"iter"
	"testing"

	target "github.com/go-openapi/testify/v2/assert"
)

// TestEnableYAML is merely a smoke test to validate that the chain of calls is resolved properly.
func TestEnableYAML(t *testing.T) {
	// not parallel: registers global functions

	EnableYAMLWithUnmarshal(func(_ []byte, _ any) error {
		return fmt.Errorf("called: %w", target.ErrTest)
	})
	EnableYAMLWithMarshal(func(_ any) ([]byte, error) {
		return nil, fmt.Errorf("called: %w", target.ErrTest)
	})
	type dummy struct {
		Hello string `yaml:"hello"`
		Foo   string `yaml:"foo"`
	}
	value := dummy{Hello: "world", Foo: "bar"}

	mock := new(testing.T)
	target.False(t, target.YAMLEq(mock, `{"hello": "world", "foo": "bar"}`, `{"hello": "world", "foo": "bar"}`))

	// the struct is correct, but we inject a serializer that always fails
	target.False(t, target.YAMLUnmarshalAsT(mock, value, `{"hello": "world", "foo": "bar"}`))
	target.False(t, target.YAMLMarshalAsT(mock, `{"hello": "world", "foo": "bar"}`, value))
}

func TestEnableYAMLWithLibrary(t *testing.T) {
	// not parallel: registers global functions
	one := Node{Kind: Mapping, Entries: []Entry{{
		Key:   Node{Tag: TagString, Value: "a"},
		Value: Node{Tag: "number", Value: CanonicalNumber("1.0")},
	}}}

	EnableYAMLWithLibrary(Library{
		Unmarshal: func([]byte, any, Settings) error { return target.ErrTest },
		Marshal:   func(any) ([]byte, error) { return []byte("a: 1"), nil },
		Parse: func(data []byte, settings Settings) iter.Seq2[Node, error] {
			return func(yield func(Node, error) bool) {
				switch {
				case settings.YAML11 != nil:
					yield(Node{}, target.ErrTest)
				case string(data) == "empty":
					yield(Node{Kind: Sequence}, nil)
				default:
					yield(one, nil)
				}
			}
		},
	})

	target.True(t, target.YAMLEq(t, "x", "y"))
	target.True(t, target.YAMLEqOrdered(t, "x", "y"))
	target.True(t, target.YAMLMarshalAsT(t, "x", 1))
	target.False(t, target.YAMLEq(new(testing.T), "x", "empty"))
	target.False(t, target.YAMLUnmarshalAsT(new(testing.T), 1, "x"))
	target.False(t, target.New(new(testing.T), target.WithYAML11(true)).YAMLEq("x", "y"))

	// an unmarshaler registered afterwards replaces the comparison of nodes
	EnableYAMLWithUnmarshal(func([]byte, any) error { return target.ErrTest })
	target.False(t, target.YAMLEq(new(testing.T), "x", "y"))
	target.Panics(t, func() { target.YAMLEqOrdered(new(testing.T), "x", "y") })
}
