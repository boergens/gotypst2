package syntax

import (
	"fmt"
	"strconv"
	"strings"
)

// PackageSpec identifies a package.
type PackageSpec struct {
	// Namespace is the namespace the package lives in.
	Namespace string
	// Name is the name of the package within its namespace.
	Name string
	// Version is the package's version.
	Version PackageVersion
}

// Versionless returns a VersionlessPackageSpec from this PackageSpec.
func (p *PackageSpec) Versionless() VersionlessPackageSpec {
	return VersionlessPackageSpec{
		Namespace: p.Namespace,
		Name:      p.Name,
	}
}

// Parse parses a package specification from a string.
// Format: @namespace/name:version
func (PackageSpec) Parse(s string) (*PackageSpec, error) {
	scanner := &specScanner{s: s, pos: 0}

	namespace, err := parseNamespace(scanner)
	if err != nil {
		return nil, err
	}

	name, err := parseName(scanner)
	if err != nil {
		return nil, err
	}

	version, err := parseVersion(scanner)
	if err != nil {
		return nil, err
	}

	return &PackageSpec{
		Namespace: namespace,
		Name:      name,
		Version:   version,
	}, nil
}

// FromStr parses a package specification from a string (Rust naming compatibility).
func (PackageSpec) FromStr(s string) (*PackageSpec, error) {
	return PackageSpec{}.Parse(s)
}

// String returns the string representation of the package spec.
func (p *PackageSpec) String() string {
	return fmt.Sprintf("@%s/%s:%s", p.Namespace, p.Name, p.Version.String())
}

// VersionlessPackageSpec identifies a package without a specific version.
type VersionlessPackageSpec struct {
	// Namespace is the namespace the package lives in.
	Namespace string
	// Name is the name of the package within its namespace.
	Name string
}

// At fills in the version to get a complete PackageSpec.
func (v VersionlessPackageSpec) At(version PackageVersion) *PackageSpec {
	return &PackageSpec{
		Namespace: v.Namespace,
		Name:      v.Name,
		Version:   version,
	}
}

// Parse parses a versionless package specification from a string.
// Format: @namespace/name
func (VersionlessPackageSpec) Parse(s string) (*VersionlessPackageSpec, error) {
	scanner := &specScanner{s: s, pos: 0}

	namespace, err := parseNamespace(scanner)
	if err != nil {
		return nil, err
	}

	name, err := parseName(scanner)
	if err != nil {
		return nil, err
	}

	if !scanner.done() {
		return nil, fmt.Errorf("unexpected version in versionless package specification")
	}

	return &VersionlessPackageSpec{
		Namespace: namespace,
		Name:      name,
	}, nil
}

// FromStr parses a versionless package specification (Rust naming compatibility).
func (VersionlessPackageSpec) FromStr(s string) (*VersionlessPackageSpec, error) {
	return VersionlessPackageSpec{}.Parse(s)
}

// String returns the string representation of the versionless package spec.
func (v *VersionlessPackageSpec) String() string {
	return fmt.Sprintf("@%s/%s", v.Namespace, v.Name)
}

// PackageVersion is a package's version (major.minor.patch).
type PackageVersion struct {
	// Major is the package's major version.
	Major uint32
	// Minor is the package's minor version.
	Minor uint32
	// Patch is the package's patch version.
	Patch uint32
}

// Parse parses a package version from a string.
// Format: major.minor.patch
func (PackageVersion) Parse(s string) (PackageVersion, error) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		if len(parts) < 3 {
			missing := []string{"major", "minor", "patch"}[len(parts)]
			return PackageVersion{}, fmt.Errorf("version number is missing %s version", missing)
		}
		return PackageVersion{}, fmt.Errorf("version number has unexpected fourth component: `%s`", parts[3])
	}

	major, err := parseVersionPart(parts[0], "major")
	if err != nil {
		return PackageVersion{}, err
	}

	minor, err := parseVersionPart(parts[1], "minor")
	if err != nil {
		return PackageVersion{}, err
	}

	patch, err := parseVersionPart(parts[2], "patch")
	if err != nil {
		return PackageVersion{}, err
	}

	return PackageVersion{Major: major, Minor: minor, Patch: patch}, nil
}

func parseVersionPart(s, kind string) (uint32, error) {
	if s == "" {
		return 0, fmt.Errorf("version number is missing %s version", kind)
	}
	v, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("`%s` is not a valid %s version", s, kind)
	}
	return uint32(v), nil
}

// FromStr parses a package version from a string (Rust naming compatibility).
func (PackageVersion) FromStr(s string) (PackageVersion, error) {
	return PackageVersion{}.Parse(s)
}

// String returns the string representation of the version.
func (v PackageVersion) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Major, v.Minor, v.Patch)
}

// MatchesEq performs an == match with the given version bound.
// Version elements missing in the bound are ignored.
func (v PackageVersion) MatchesEq(bound VersionBound) bool {
	if v.Major != bound.Major {
		return false
	}
	if bound.Minor != nil && v.Minor != *bound.Minor {
		return false
	}
	if bound.Patch != nil && v.Patch != *bound.Patch {
		return false
	}
	return true
}

// MatchesGt performs a > match with the given version bound.
func (v PackageVersion) MatchesGt(bound VersionBound) bool {
	if v.Major != bound.Major {
		return v.Major > bound.Major
	}
	if bound.Minor == nil {
		return false
	}
	if v.Minor != *bound.Minor {
		return v.Minor > *bound.Minor
	}
	if bound.Patch == nil {
		return false
	}
	if v.Patch != *bound.Patch {
		return v.Patch > *bound.Patch
	}
	return false
}

// MatchesLt performs a < match with the given version bound.
func (v PackageVersion) MatchesLt(bound VersionBound) bool {
	if v.Major != bound.Major {
		return v.Major < bound.Major
	}
	if bound.Minor == nil {
		return false
	}
	if v.Minor != *bound.Minor {
		return v.Minor < *bound.Minor
	}
	if bound.Patch == nil {
		return false
	}
	if v.Patch != *bound.Patch {
		return v.Patch < *bound.Patch
	}
	return false
}

// MatchesGe performs a >= match with the given version bound.
func (v PackageVersion) MatchesGe(bound VersionBound) bool {
	return v.MatchesEq(bound) || v.MatchesGt(bound)
}

// MatchesLe performs a <= match with the given version bound.
func (v PackageVersion) MatchesLe(bound VersionBound) bool {
	return v.MatchesEq(bound) || v.MatchesLt(bound)
}

// VersionBound is a version bound for compatibility specification.
type VersionBound struct {
	// Major is the bound's major version.
	Major uint32
	// Minor is the bound's minor version (optional).
	Minor *uint32
	// Patch is the bound's patch version (optional, can only be present if Minor is too).
	Patch *uint32
}

// Parse parses a version bound from a string.
// Format: major[.minor[.patch]]
func (VersionBound) Parse(s string) (VersionBound, error) {
	parts := strings.Split(s, ".")
	if len(parts) == 0 || parts[0] == "" {
		return VersionBound{}, fmt.Errorf("version bound is missing major version")
	}
	if len(parts) > 3 {
		return VersionBound{}, fmt.Errorf("version bound has unexpected fourth component: `%s`", parts[3])
	}

	major, err := parseVersionBoundPart(parts[0], "major")
	if err != nil {
		return VersionBound{}, err
	}

	var minor, patch *uint32
	if len(parts) > 1 {
		m, err := parseVersionBoundPart(parts[1], "minor")
		if err != nil {
			return VersionBound{}, err
		}
		minor = &m
	}
	if len(parts) > 2 {
		p, err := parseVersionBoundPart(parts[2], "patch")
		if err != nil {
			return VersionBound{}, err
		}
		patch = &p
	}

	return VersionBound{Major: major, Minor: minor, Patch: patch}, nil
}

func parseVersionBoundPart(s, kind string) (uint32, error) {
	v, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("`%s` is not a valid %s version bound", s, kind)
	}
	return uint32(v), nil
}

// FromStr parses a version bound from a string (Rust naming compatibility).
func (VersionBound) FromStr(s string) (VersionBound, error) {
	return VersionBound{}.Parse(s)
}

// String returns the string representation of the version bound.
func (v VersionBound) String() string {
	s := fmt.Sprintf("%d", v.Major)
	if v.Minor != nil {
		s += fmt.Sprintf(".%d", *v.Minor)
	}
	if v.Patch != nil {
		s += fmt.Sprintf(".%d", *v.Patch)
	}
	return s
}

// UnknownFields is a type alias for a map of key-value pairs used to collect
// unknown fields where values are completely discarded.
type UnknownFields map[string]any

// PackageManifest is a parsed package manifest.
type PackageManifest struct {
	// Package contains details about the package itself.
	Package PackageInfo
	// Template contains details about the template, if the package is one.
	Template *TemplateInfo
	// Tool contains the tools section for third-party configuration.
	Tool ToolInfo
	// UnknownFields contains all parsed but unknown fields.
	UnknownFields UnknownFields
}

// New creates a new package manifest with the given package info.
func (PackageManifest) New(pkg PackageInfo) *PackageManifest {
	return &PackageManifest{
		Package:       pkg,
		Template:      nil,
		Tool:          ToolInfo{Sections: make(map[string]map[string]any)},
		UnknownFields: make(UnknownFields),
	}
}

// Validate ensures that this manifest is indeed for the specified package.
func (m *PackageManifest) Validate(spec *PackageSpec) error {
	if m.Package.Name != spec.Name {
		return fmt.Errorf("package manifest contains mismatched name `%s`", m.Package.Name)
	}

	if m.Package.Version != spec.Version {
		return fmt.Errorf("package manifest contains mismatched version %s", m.Package.Version.String())
	}

	if m.Package.Compiler != nil {
		current := PackageVersion{}.Compiler()
		if !current.MatchesGe(*m.Package.Compiler) {
			return fmt.Errorf("package requires Typst %s or newer (current version is %s)",
				m.Package.Compiler.String(), current.String())
		}
	}

	return nil
}

// ToolInfo is the [tool] key in the manifest.
type ToolInfo struct {
	// Sections contains any fields parsed in the tool section.
	Sections map[string]map[string]any
}

// TemplateInfo is the [template] key in the manifest.
type TemplateInfo struct {
	// Path is the directory within the package that contains the template files.
	Path string
	// Entrypoint is a path relative to the template's path that points to the
	// file serving as the compilation target.
	Entrypoint string
	// Thumbnail is a path relative to the package's root that points to a PNG
	// or lossless WebP thumbnail for the template.
	Thumbnail *string
	// UnknownFields contains all parsed but unknown fields.
	UnknownFields UnknownFields
}

// New creates a new template info with only required fields.
func (TemplateInfo) New(path, entrypoint string) *TemplateInfo {
	return &TemplateInfo{
		Path:          path,
		Entrypoint:    entrypoint,
		Thumbnail:     nil,
		UnknownFields: make(UnknownFields),
	}
}

// PackageInfo is the [package] key in the manifest.
type PackageInfo struct {
	// Name is the name of the package within its namespace.
	Name string
	// Version is the package's version.
	Version PackageVersion
	// Entrypoint is the path of the entrypoint into the package.
	Entrypoint string
	// Authors is a list of the package's authors.
	Authors []string
	// License is the package's license.
	License *string
	// Description is a short description of the package.
	Description *string
	// Homepage is a link to the package's web presence.
	Homepage *string
	// Repository is a link to the repository where this package is developed.
	Repository *string
	// Keywords is an array of search keywords for the package.
	Keywords []string
	// Categories is an array with up to three of the predefined categories.
	Categories []string
	// Disciplines is an array of disciplines defining the target audience.
	Disciplines []string
	// Compiler is the minimum required compiler version for the package.
	Compiler *VersionBound
	// Exclude is an array of globs specifying files that should not be published.
	Exclude []string
	// UnknownFields contains all parsed but unknown fields.
	UnknownFields UnknownFields
}

// New creates a new package info with only required fields.
func (PackageInfo) New(name string, version PackageVersion, entrypoint string) *PackageInfo {
	return &PackageInfo{
		Name:          name,
		Version:       version,
		Entrypoint:    entrypoint,
		Authors:       nil,
		License:       nil,
		Description:   nil,
		Homepage:      nil,
		Repository:    nil,
		Keywords:      nil,
		Categories:    nil,
		Disciplines:   nil,
		Compiler:      nil,
		Exclude:       nil,
		UnknownFields: make(UnknownFields),
	}
}

// Compiler returns the current compiler version.
// Note: This returns a placeholder version since we don't have access to typst_utils.
func (PackageVersion) Compiler() PackageVersion {
	// TODO: Return actual compiler version when available
	return PackageVersion{Major: 0, Minor: 12, Patch: 0}
}

// specScanner is a simple scanner for parsing package specifications.
type specScanner struct {
	s   string
	pos int
}

func (sc *specScanner) done() bool {
	return sc.pos >= len(sc.s)
}

func (sc *specScanner) peek() byte {
	if sc.done() {
		return 0
	}
	return sc.s[sc.pos]
}

func (sc *specScanner) eatIf(c byte) bool {
	if sc.peek() == c {
		sc.pos++
		return true
	}
	return false
}

func (sc *specScanner) eatUntil(c byte) string {
	start := sc.pos
	for sc.pos < len(sc.s) && sc.s[sc.pos] != c {
		sc.pos++
	}
	return sc.s[start:sc.pos]
}

func (sc *specScanner) after() string {
	return sc.s[sc.pos:]
}

func parseNamespace(sc *specScanner) (string, error) {
	if !sc.eatIf('@') {
		return "", fmt.Errorf("package specification must start with '@'")
	}

	namespace := sc.eatUntil('/')
	if namespace == "" {
		return "", fmt.Errorf("package specification is missing namespace")
	}
	if !IsIdent(namespace) {
		return "", fmt.Errorf("`%s` is not a valid package namespace", namespace)
	}

	return namespace, nil
}

func parseName(sc *specScanner) (string, error) {
	sc.eatIf('/')

	name := sc.eatUntil(':')
	if name == "" {
		return "", fmt.Errorf("package specification is missing name")
	}
	if !IsIdent(name) {
		return "", fmt.Errorf("`%s` is not a valid package name", name)
	}

	return name, nil
}

func parseVersion(sc *specScanner) (PackageVersion, error) {
	sc.eatIf(':')

	version := sc.after()
	if version == "" {
		return PackageVersion{}, fmt.Errorf("package specification is missing version")
	}

	return PackageVersion{}.Parse(version)
}

// Note: IsIdent is defined in lexer.go
