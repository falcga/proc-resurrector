// Package version exposes build-time version information for all binaries.
package version

import (
	"fmt"
	"runtime"
)

// Populated via -ldflags at build time (see Makefile LDFLAGS).
var (
	Version   = "dev"
	GitSHA    = "unknown"
	BuildDate = "unknown"
)

// Info is the full build-info snapshot.
type Info struct {
	Version   string `json:"version"`
	GitSHA    string `json:"git_sha"`
	BuildDate string `json:"build_date"`
	GoVersion string `json:"go_version"`
	Platform  string `json:"platform"`
}

// Get returns the build information for the current binary.
func Get() Info {
	return Info{
		Version:   Version,
		GitSHA:    GitSHA,
		BuildDate: BuildDate,
		GoVersion: runtime.Version(),
		Platform:  runtime.GOOS + "/" + runtime.GOARCH,
	}
}

// String returns a human-readable one-line summary.
func (i Info) String() string {
	return fmt.Sprintf("proc-resurrector %s (sha=%s, built=%s, %s, %s)",
		i.Version, i.GitSHA, i.BuildDate, i.GoVersion, i.Platform)
}
