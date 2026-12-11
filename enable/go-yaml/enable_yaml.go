// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"flag"
	"os"
	"strconv"

	"github.com/go-openapi/go-yaml"
	"github.com/go-openapi/go-yaml/codec"
	"github.com/go-openapi/go-yaml/parser"

	yamlstub "github.com/go-openapi/testify/v2/enable/stubs/yaml"
)

const (
	envVarYAML11          = "TESTIFY_YAML_V11"
	envVarAllowDuplicates = "TESTIFY_YAML_ALLOWDUPLICATES"
)

var flags cliFlags //nolint:gochecknoglobals // it's okay to store the state CLI flags in a package global

type cliFlags struct {
	yaml11          bool
	allowDuplicates bool
}

func init() { //nolint:gochecknoinits // we precisely want this init to run when importing the package
	flags.register(flag.CommandLine)

	yamlstub.EnableYAMLWithUnmarshal(unmarshal)
	yamlstub.EnableYAMLWithMarshal(yaml.Marshal)
}

// unmarshal decodes a YAML document with the options set by the flags.
//
// It runs after the flags are parsed, whereas init runs before.
func unmarshal(data []byte, v any) error {
	// The go command caches a test result against the variables read while tests run, not those read by init.
	// Read them again here, so that changing one runs the tests again.
	_ = os.Getenv(envVarYAML11)
	_ = os.Getenv(envVarAllowDuplicates)

	return flags.unmarshal(data, v)
}

// register declares the command line flags, with their defaults taken from the environment.
func (f *cliFlags) register(fs *flag.FlagSet) {
	fs.BoolVar(&f.yaml11, "testify.yaml.v11", boolFromEnv(envVarYAML11),
		"testify: read YAML documents as YAML 1.1, unless they have a %YAML directive")
	fs.BoolVar(&f.allowDuplicates, "testify.yaml.allowduplicates", boolFromEnv(envVarAllowDuplicates),
		"testify: accept YAML documents with duplicate mapping keys, the last value wins")
}

func (f *cliFlags) unmarshal(data []byte, v any) error {
	const maxOptions = 2
	opts := make([]codec.DecodeOption, 0, maxOptions)

	if f.yaml11 {
		opts = append(opts, codec.WithParserOptions(parser.WithYAMLVersion(parser.YAML11)))
	}

	if f.allowDuplicates {
		opts = append(opts, codec.AllowDuplicateMapKey())
	}

	return codec.Unmarshal(data, v, opts...)
}

// boolFromEnv returns false when the variable is unset or is not a boolean.
func boolFromEnv(name string) bool {
	enabled, _ := strconv.ParseBool(os.Getenv(name))

	return enabled
}
