// Package motes holds what belongs to the repository as a whole.
package motes

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var versionFile string

// Version is the release number in the VERSION file, built into the binary.
var Version = strings.TrimSpace(versionFile)
