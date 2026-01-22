package utils

import (
	"os"
	"strconv"
	"strings"
	"sync"
)

// Default version values (can be overridden at build time)
var (
	typstVersionRaw    = "0.13.0"
	typstVersionCommit = ""
)

// TypstVersion contains the current Typst version.
type TypstVersion struct {
	// MajorNum is the major version number.
	MajorNum uint32
	// MinorNum is the minor version number.
	MinorNum uint32
	// PatchNum is the patch version number.
	PatchNum uint32
	// RawStr is the raw, unmodified version string.
	RawStr string
	// CommitStr is the raw commit hash.
	CommitStr string
}

// Version returns the version of Typst.
//
// The information is read from the following sources:
// - For the version number: The TYPST_VERSION environment variable
// - For the commit hash: The TYPST_COMMIT_SHA environment variable
//
// Build tooling can set these environment variables to configure the exposed
// information.
func Version() *TypstVersion {
	versionOnce.Do(initVersion)
	return cachedVersion
}

var (
	versionOnce   sync.Once
	cachedVersion *TypstVersion
)

func initVersion() {
	raw := os.Getenv("TYPST_VERSION")
	if raw == "" {
		raw = typstVersionRaw
	}

	commit := os.Getenv("TYPST_COMMIT_SHA")
	if commit == "" {
		commit = typstVersionCommit
	}

	major, minor, patch := parseVersion(raw)

	cachedVersion = &TypstVersion{
		MajorNum:  major,
		MinorNum:  minor,
		PatchNum:  patch,
		RawStr:    raw,
		CommitStr: commit,
	}
}

// parseVersion parses a semver-like version string.
func parseVersion(raw string) (major, minor, patch uint32) {
	// Strip any prefix (like "v")
	raw = strings.TrimPrefix(raw, "v")

	// Split on dots
	parts := strings.Split(raw, ".")

	if len(parts) >= 1 {
		if v, err := strconv.ParseUint(parts[0], 10, 32); err == nil {
			major = uint32(v)
		}
	}

	if len(parts) >= 2 {
		if v, err := strconv.ParseUint(parts[1], 10, 32); err == nil {
			minor = uint32(v)
		}
	}

	if len(parts) >= 3 {
		// Strip any pre-release suffix (e.g., "0-beta")
		patchStr := parts[2]
		if idx := strings.IndexAny(patchStr, "-+"); idx != -1 {
			patchStr = patchStr[:idx]
		}
		if v, err := strconv.ParseUint(patchStr, 10, 32); err == nil {
			patch = uint32(v)
		}
	}

	return
}

// Major returns the Typst major version.
func (v *TypstVersion) Major() uint32 {
	return v.MajorNum
}

// Minor returns the Typst minor version.
func (v *TypstVersion) Minor() uint32 {
	return v.MinorNum
}

// Patch returns the Typst patch version.
func (v *TypstVersion) Patch() uint32 {
	return v.PatchNum
}

// Raw returns the raw, unparsed version string.
// Guaranteed to conform to SemVer.
func (v *TypstVersion) Raw() string {
	return v.RawStr
}

// Commit returns the commit Typst was built from, if known.
func (v *TypstVersion) Commit() string {
	return v.CommitStr
}

// HasCommit returns true if commit information is available.
func (v *TypstVersion) HasCommit() bool {
	return v.CommitStr != ""
}

// DisplayCommit displays the commit Typst was built from human-readably.
func DisplayCommit(commit string) string {
	const length = 8
	if commit == "" {
		return "unknown commit"
	}
	if len(commit) > length {
		return commit[:length]
	}
	return commit
}
