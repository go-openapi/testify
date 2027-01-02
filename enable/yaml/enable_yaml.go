// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package yaml

import (
	"bytes"
	"errors"
	"flag"
	"io"
	"os"
	"strconv"

	yamlstub "github.com/go-openapi/testify/v2/enable/stubs/yaml"

	yaml "go.yaml.in/yaml/v4"
)

const (
	envVarAllowDuplicates = "TESTIFY_YAML_ALLOWDUPLICATES"
	flagAllowDuplicates   = "testify.yaml.allowduplicates"
)

var errSettings = errors.New("WithYAML11 and WithYAMLMergeKeys are not supported by the enabled YAML library")

func init() {
	register(flag.CommandLine)

	yamlstub.EnableYAMLWithLibrary(yamlstub.Library{
		CheckSettings: checkSettings,
		Unmarshal: func(data []byte, v any, settings yamlstub.Settings) error {
			allowed := allowDuplicates(flag.CommandLine)
			if settings.DuplicateKeys != nil {
				allowed = *settings.DuplicateKeys
			}

			return unmarshal(data, v, allowed)
		},
		Marshal: yaml.Marshal,
	})
}

// register declares the command line flag, with its default taken from the environment.
//
// enable/go-yaml declares the same flag. In a test binary that imports both packages, the first one initialized
// declares it, and both read its value: declaring a flag twice panics.
func register(fs *flag.FlagSet) {
	if fs.Lookup(flagAllowDuplicates) != nil {
		return
	}

	enabled, _ := strconv.ParseBool(os.Getenv(envVarAllowDuplicates)) // false when unset or not a boolean
	fs.Bool(flagAllowDuplicates, enabled,
		"testify: accept YAML documents with duplicate mapping keys, the last value wins")
}

// allowDuplicates returns the value of the flag.
//
// Call it when an assertion runs: the flags are parsed after init.
func allowDuplicates(fs *flag.FlagSet) bool {
	// The go command caches a test result against the variables read while tests run, not those read by init.
	// Read it again here, so that changing it runs the tests again.
	_ = os.Getenv(envVarAllowDuplicates)

	enabled, _ := strconv.ParseBool(fs.Lookup(flagAllowDuplicates).Value.String())

	return enabled
}

func checkSettings(settings yamlstub.Settings) error {
	if settings.YAML11 != nil || settings.MergeKeys != nil {
		return errSettings
	}

	return nil
}

// unmarshal decodes the first document. An empty input leaves v unchanged.
func unmarshal(data []byte, v any, allowDuplicates bool) error {
	if !allowDuplicates {
		return yaml.Unmarshal(data, v)
	}

	// yaml.Load rejects a stream of several documents, so use a Loader to read the first one only.
	loader, err := yaml.NewLoader(bytes.NewReader(data), yaml.WithV3Defaults(), yaml.WithUniqueKeys(false))
	if err != nil {
		return err
	}

	if err := loader.Load(v); !errors.Is(err, io.EOF) {
		return err
	}

	return nil
}
