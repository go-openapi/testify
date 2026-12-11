// SPDX-FileCopyrightText: Copyright 2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package colors

import (
	"flag"
	"os"
	"strconv"
	"strings"

	"golang.org/x/term"

	colorstub "github.com/go-openapi/testify/v2/enable/stubs/colors"
)

const (
	envVarColorize  = "TESTIFY_COLORIZED"
	envVarTheme     = "TESTIFY_THEME"
	envVarNoTTY     = "TESTIFY_COLORIZED_NOTTY"
	envVarTestHatch = "TESTIFY_INTEGRATION_TEST" // escape hatch to enable init from CI
)

var flags cliFlags

type cliFlags struct {
	colorized bool
	theme     string
	notty     bool
}

func init() {
	flag.BoolVar(&flags.colorized, "testify.colorized", colorizeFromEnv(), "testify: colorized output")
	flag.StringVar(&flags.theme, "testify.theme", themeFromEnv(), "testify: color theme (light,dark)")
	flag.BoolVar(&flags.notty, "testify.colorized.notty", nottyFromEnv(), "testify: force colorization, even if not a tty")

	colorstub.Enable(options)
}

// options returns the colorization options set by the flags.
//
// It runs when an assertion first renders its output, after the flags are parsed.
func options() []colorstub.Option {
	// The go command caches a test result against the variables read while tests run, not those read by init.
	// Read them again here, so that changing one runs the tests again.
	_ = os.Getenv(envVarColorize)
	_ = os.Getenv(envVarTheme)
	_ = os.Getenv(envVarNoTTY)

	isTerminal := term.IsTerminal(1)

	return []colorstub.Option{
		colorstub.WithEnable(flags.colorized && (isTerminal || flags.notty)),
		colorstub.WithSanitizedTheme(flags.theme),
	}
}

func colorizeFromEnv() bool {
	envColorize := os.Getenv(envVarColorize)
	isEnvConfigured, _ := strconv.ParseBool(envColorize)

	return isEnvConfigured || integrationTestHatch()
}

func themeFromEnv() string {
	envTheme := os.Getenv(envVarTheme)

	return strings.ToLower(envTheme)
}

func nottyFromEnv() bool {
	envNoTTY := os.Getenv(envVarNoTTY)
	isEnvNoTTY, _ := strconv.ParseBool(envNoTTY)

	return isEnvNoTTY || integrationTestHatch()
}
