// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"flag"
	"iter"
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
	envVarMergeKeys       = "TESTIFY_YAML_MERGEKEYS"

	flagAllowDuplicates = "testify.yaml.allowduplicates"
)

var flags cliFlags

type cliFlags struct {
	yaml11          bool
	allowDuplicates bool
	mergeKeys       bool
}

func init() {
	flags.register(flag.CommandLine)

	yamlstub.EnableYAMLWithLibrary(yamlstub.Library{
		Unmarshal: func(data []byte, v any, settings yamlstub.Settings) error {
			return unmarshal(data, v, currentFlags().with(settings))
		},
		Marshal: yaml.Marshal,
		Parse: func(data []byte, settings yamlstub.Settings) iter.Seq2[yamlstub.Node, error] {
			return parse(data, currentFlags().with(settings))
		},
	})
}

// currentFlags returns the settings from the command line and the environment.
//
// Call it when an assertion runs: the flags are parsed after init.
func currentFlags() cliFlags {
	// The go command caches a test result against the variables read while tests run, not those read by init.
	// Read them again here, so that changing one runs the tests again.
	for _, name := range []string{envVarYAML11, envVarAllowDuplicates, envVarMergeKeys} {
		_ = os.Getenv(name)
	}

	f := flags
	f.allowDuplicates, _ = strconv.ParseBool(flag.Lookup(flagAllowDuplicates).Value.String())

	return f
}

// register declares the command line flags, with their defaults taken from the environment.
func (f *cliFlags) register(fs *flag.FlagSet) {
	fs.BoolVar(&f.yaml11, "testify.yaml.v11", boolFromEnv(envVarYAML11),
		"testify: read YAML documents as YAML 1.1, unless they have a %YAML directive")

	// enable/yaml declares this flag too. In a test binary that imports both packages, the first one initialized
	// declares it, and both read its value: declaring a flag twice panics.
	if fs.Lookup(flagAllowDuplicates) == nil {
		fs.BoolVar(&f.allowDuplicates, flagAllowDuplicates, boolFromEnv(envVarAllowDuplicates),
			"testify: accept YAML documents with duplicate mapping keys, the last value wins")
	}

	fs.BoolVar(&f.mergeKeys, "testify.yaml.mergekeys", boolFromEnv(envVarMergeKeys),
		"testify: merge the mapping under a << key in YAML 1.2 documents")
}

// with returns the flags overridden by the settings of an assertion.
func (f cliFlags) with(settings yamlstub.Settings) cliFlags {
	for _, override := range []struct {
		flag    *bool
		setting *bool
	}{
		{&f.yaml11, settings.YAML11},
		{&f.allowDuplicates, settings.DuplicateKeys},
		{&f.mergeKeys, settings.MergeKeys},
	} {
		if override.setting != nil {
			*override.flag = *override.setting
		}
	}

	return f
}

func (f cliFlags) parserOptions() []parser.Option {
	var opts []parser.Option

	if f.yaml11 {
		opts = append(opts, parser.WithYAMLVersion(parser.YAML11))
	}

	if f.mergeKeys {
		opts = append(opts, parser.WithMergeKeys())
	}

	return opts
}

func unmarshal(data []byte, v any, f cliFlags) error {
	opts := []codec.DecodeOption{codec.WithParserOptions(f.parserOptions()...)}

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
