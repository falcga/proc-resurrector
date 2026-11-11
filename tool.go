//go:build tools

// Package procsurrector pins tool-only dependencies so they are recorded
// in go.mod / go.sum but never linked into production binaries.
//
// See: https://github.com/golang/go/wiki/Modules#how-can-i-track-tool-dependencies-for-a-module
package procsurrector

import (
	_ "github.com/xeipuuv/gojsonschema"
)
