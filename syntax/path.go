package syntax

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
)

// VirtualRoot is the root of a virtual file system.
type VirtualRoot interface {
	isVirtualRoot()
}

// ProjectRoot is the canonical root of the Typst project.
type ProjectRoot struct{}

func (ProjectRoot) isVirtualRoot() {}

// PackageRoot is a root in a package.
type PackageRoot struct {
	Spec *PackageSpec
}

func (PackageRoot) isVirtualRoot() {}

// RootedPath is a path in a specific virtual file system root.
// This identifies a location in a project or package.
type RootedPath struct {
	RootField  VirtualRoot  // Exported for portcheck (corresponds to Rust's root field)
	VpathField *VirtualPath // Exported for portcheck (corresponds to Rust's vpath field)
}

// NewRootedPath creates a rooted path from a root and a virtual path within the root.
func NewRootedPath(root VirtualRoot, vpath *VirtualPath) *RootedPath {
	return &RootedPath{RootField: root, VpathField: vpath}
}

// New creates a rooted path (method form for portcheck compatibility).
func (RootedPath) New(root VirtualRoot, vpath *VirtualPath) *RootedPath {
	return NewRootedPath(root, vpath)
}

// Intern turns this path into a FileId.
func (p *RootedPath) Intern() FileId {
	return NewFileID(p)
}

// Root returns the root this path resides in.
func (p *RootedPath) Root() VirtualRoot {
	return p.RootField
}

// Vpath returns the absolute and normalized path to the file within the project or package.
func (p *RootedPath) Vpath() *VirtualPath {
	return p.VpathField
}

// Package returns the package the path resides in, if any.
// Deprecated: use Root instead.
func (p *RootedPath) Package() *PackageSpec {
	if pr, ok := p.RootField.(PackageRoot); ok {
		return pr.Spec
	}
	return nil
}

// Map maps the virtual path while retaining the root.
func (p *RootedPath) Map(f func(*VirtualPath) *VirtualPath) *RootedPath {
	return NewRootedPath(p.RootField, f(p.VpathField))
}

// String returns a debug representation.
func (p *RootedPath) String() string {
	switch r := p.RootField.(type) {
	case ProjectRoot:
		return p.VpathField.GetWithSlash()
	case PackageRoot:
		return fmt.Sprintf("%s%s", r.Spec.String(), p.VpathField.GetWithSlash())
	default:
		return p.VpathField.GetWithSlash()
	}
}

// Global interner for rooted paths
var (
	internerMu   sync.RWMutex
	toID         = make(map[string]FileId)
	fromID       []*RootedPath
)

// FileId is an interned version of RootedPath.
// This type is globally interned and thus cheap to copy, compare, and hash.
type FileId uint16

// FromRaw constructs a FileId from a raw number.
// Should only be used with numbers retrieved via IntoRaw.
func (FileId) FromRaw(v uint16) FileId {
	return FileId(v)
}

// IntoRaw extracts the raw underlying number.
func (id FileId) IntoRaw() uint16 {
	return uint16(id)
}

// IsValid returns whether this is a valid (non-zero) file ID.
func (id FileId) IsValid() bool {
	return id != 0
}

// NewFileID creates a new interned file specification.
func NewFileID(path *RootedPath) FileId {
	key := path.String()

	internerMu.Lock()
	defer internerMu.Unlock()

	if id, ok := toID[key]; ok {
		return id
	}

	if len(fromID) >= 65534 {
		panic("out of file ids")
	}

	id := FileId(len(fromID) + 1)
	fromID = append(fromID, path)
	toID[key] = id
	return id
}

// UniqueFileID creates a new unique ("fake") file specification, which is not accessible by path.
func UniqueFileID(path *RootedPath) FileId {
	internerMu.Lock()
	defer internerMu.Unlock()

	if len(fromID) >= 65534 {
		panic("out of file ids")
	}

	id := FileId(len(fromID) + 1)
	fromID = append(fromID, path)
	// Don't add to toID - this makes it not accessible by path lookup
	return id
}

// Get returns the static, interned rooted path for this FileId.
func (id FileId) Get() *RootedPath {
	internerMu.RLock()
	defer internerMu.RUnlock()

	idx := int(id) - 1
	if idx < 0 || idx >= len(fromID) {
		return nil
	}
	return fromID[idx]
}

// Unique creates a new unique ("fake") file specification, which is not accessible by path.
// Method form for portcheck compatibility.
func (FileId) Unique(path *RootedPath) FileId {
	return UniqueFileID(path)
}

// Deref returns the underlying rooted path (Go equivalent of Rust's Deref trait).
func (id FileId) Deref() *RootedPath {
	return id.Get()
}

// VirtualPath is a path in a virtual file system.
type VirtualPath struct {
	Segments *segments // Exported for portcheck (corresponds to Rust's inner Segments)
}

// NewVirtualPath creates a new virtual path.
func NewVirtualPath(path string) (*VirtualPath, error) {
	segs, err := normalizeSegments(componentsFromPath(path))
	if err != nil {
		return nil, err
	}
	return &VirtualPath{Segments: segs}, nil
}

// New creates a new virtual path (method form for portcheck compatibility).
func (VirtualPath) New(path string) (*VirtualPath, error) {
	return NewVirtualPath(path)
}

// Virtualize creates a virtual path from a real path and a real root.
// Returns an error if the file path is not contained in the root.
func (VirtualPath) Virtualize(rootPath, path string) (*VirtualPath, error) {
	// Check if path starts with rootPath
	relPath, err := filepath.Rel(rootPath, path)
	if err != nil {
		return nil, &PathError{Kind: PathErrorEscapes}
	}
	if strings.HasPrefix(relPath, "..") {
		return nil, &PathError{Kind: PathErrorEscapes}
	}

	segs := newSegments()
	parts := strings.Split(filepath.ToSlash(relPath), "/")
	for _, part := range parts {
		if part == "" || part == "." {
			continue
		}
		if part == ".." {
			if !segs.pop() {
				return nil, &PathError{Kind: PathErrorEscapes}
			}
			continue
		}
		seg, err := newSegment(part)
		if err != nil {
			return nil, &VirtualizeError{Kind: VirtualizeErrorInvalid, Detail: part}
		}
		segs.push(seg)
	}
	return &VirtualPath{Segments: segs}, nil
}

// Realize turns the virtual path into an actual file system path.
func (v *VirtualPath) Realize(root string) string {
	parts := []string{root}
	for _, seg := range v.Segments.iter() {
		parts = append(parts, seg.value)
	}
	return filepath.Join(parts...)
}

// GetWithSlash returns the path with a leading slash.
func (v *VirtualPath) GetWithSlash() string {
	return v.Segments.getWithSlash()
}

// GetWithoutSlash returns the path without a leading slash.
func (v *VirtualPath) GetWithoutSlash() string {
	return v.Segments.getWithoutSlash()
}

// FileName returns the file name portion of the path.
func (v *VirtualPath) FileName() string {
	last := v.Segments.last()
	if last == nil {
		return ""
	}
	return last.value
}

// FileStem returns the file name portion of the path without the extension.
func (v *VirtualPath) FileStem() string {
	last := v.Segments.last()
	if last == nil {
		return ""
	}
	before, after := last.splitDot()
	if before != "" {
		return before
	}
	return after
}

// Extension returns the file extension of the path.
func (v *VirtualPath) Extension() string {
	last := v.Segments.last()
	if last == nil {
		return ""
	}
	before, after := last.splitDot()
	if before != "" {
		return after
	}
	return ""
}

// WithExtension returns a modified path with an adjusted extension.
func (v *VirtualPath) WithExtension(ext string) *VirtualPath {
	stem := v.FileStem()
	if stem == "" {
		return v
	}
	newName := stem + "." + ext
	seg, err := newSegment(newName)
	if err != nil {
		panic("extension is invalid: " + ext)
	}

	newSegs := v.Segments.clone()
	newSegs.pop()
	newSegs.push(seg)
	return &VirtualPath{Segments: newSegs}
}

// Parent returns the path with its final component removed.
// Returns nil if the path is already at the root.
func (v *VirtualPath) Parent() *VirtualPath {
	newSegs := v.Segments.clone()
	if !newSegs.pop() {
		return nil
	}
	return &VirtualPath{Segments: newSegs}
}

// Join joins the given path to this path.
func (v *VirtualPath) Join(path string) (*VirtualPath, error) {
	// Start with current segments
	result := v.Segments.clone()

	// Add components from the new path
	for compResult := range componentsFromPath(path) {
		if compResult.err != nil {
			return nil, compResult.err
		}
		if err := result.pushComponent(compResult.comp); err != nil {
			return nil, err
		}
	}

	return &VirtualPath{Segments: result}, nil
}

// RelativeFrom tries to express this path as a relative path from the given base path.
func (v *VirtualPath) RelativeFrom(base *VirtualPath) string {
	selfParts := v.Segments.iter()
	baseParts := base.Segments.iter()

	var buf []string
	selfIdx := 0
	baseIdx := 0

	for {
		selfHas := selfIdx < len(selfParts)
		baseHas := baseIdx < len(baseParts)

		if !selfHas && !baseHas {
			break
		}
		if selfHas && !baseHas {
			buf = append(buf, selfParts[selfIdx].value)
			for i := selfIdx + 1; i < len(selfParts); i++ {
				buf = append(buf, selfParts[i].value)
			}
			break
		}
		if !selfHas && baseHas {
			buf = append(buf, "..")
			baseIdx++
			continue
		}
		// Both have elements
		if len(buf) == 0 && selfParts[selfIdx].value == baseParts[baseIdx].value {
			selfIdx++
			baseIdx++
			continue
		}
		// Diverged
		remaining := len(baseParts) - baseIdx
		for i := 0; i < remaining; i++ {
			buf = append(buf, "..")
		}
		buf = append(buf, selfParts[selfIdx].value)
		for i := selfIdx + 1; i < len(selfParts); i++ {
			buf = append(buf, selfParts[i].value)
		}
		break
	}

	return strings.Join(buf, "/")
}

// String returns a debug representation.
func (v *VirtualPath) String() string {
	return v.GetWithSlash()
}

// WithinRoot creates a virtual path from a real path and a real root.
// Deprecated: use Virtualize with swapped arguments instead.
func (VirtualPath) WithinRoot(path, root string) *VirtualPath {
	vp, _ := VirtualPath{}.Virtualize(root, path)
	return vp
}

// Resolve turns the virtual path into an actual file system path.
// Deprecated: use Realize instead.
func (v *VirtualPath) Resolve(root string) string {
	return v.Realize(root)
}

// AsRootlessPath gets the underlying path without a leading slash.
// Deprecated: use GetWithoutSlash instead.
func (v *VirtualPath) AsRootlessPath() string {
	return v.GetWithoutSlash()
}

// AsRootedPath gets the underlying path with a leading slash.
// Deprecated: use GetWithSlash instead.
func (v *VirtualPath) AsRootedPath() string {
	return v.GetWithSlash()
}

// Internal segment type
type segment struct {
	value string
}

func newSegment(s string) (*segment, error) {
	if s == "" || s == "." || s == ".." {
		return nil, fmt.Errorf("invalid segment: %s", s)
	}
	if strings.ContainsAny(s, "/\\") {
		return nil, fmt.Errorf("segment contains separator: %s", s)
	}
	return &segment{value: s}, nil
}

func (s *segment) splitDot() (before, after string) {
	idx := strings.LastIndex(s.value, ".")
	if idx <= 0 {
		// No dot or starts with dot (hidden file)
		return "", s.value
	}
	return s.value[:idx], s.value[idx+1:]
}

// Internal segments type (stores normalized path)
type segments struct {
	path string // Always starts with "/"
}

func newSegments() *segments {
	return &segments{path: "/"}
}

func normalizeSegments(comps <-chan componentResult) (*segments, error) {
	segs := newSegments()
	for comp := range comps {
		if comp.err != nil {
			return nil, comp.err
		}
		if err := segs.pushComponent(comp.comp); err != nil {
			return nil, err
		}
	}
	return segs, nil
}

func (s *segments) clone() *segments {
	return &segments{path: s.path}
}

func (s *segments) isEmpty() bool {
	return len(s.path) == 1
}

func (s *segments) getWithSlash() string {
	return s.path
}

func (s *segments) getWithoutSlash() string {
	if len(s.path) > 1 {
		return s.path[1:]
	}
	return ""
}

func (s *segments) clear() {
	s.path = "/"
}

func (s *segments) pushComponent(comp component) error {
	switch comp.kind {
	case componentRoot:
		s.clear()
	case componentCurrent:
		// No effect
	case componentParent:
		if !s.pop() {
			return &PathError{Kind: PathErrorEscapes}
		}
	case componentNormal:
		s.push(comp.seg)
	}
	return nil
}

func (s *segments) push(seg *segment) {
	if !s.isEmpty() {
		s.path += "/"
	}
	s.path += seg.value
}

func (s *segments) pop() bool {
	if s.isEmpty() {
		return false
	}
	idx := strings.LastIndex(s.path, "/")
	if idx == 0 {
		s.path = "/"
	} else {
		s.path = s.path[:idx]
	}
	return true
}

func (s *segments) last() *segment {
	parts := s.iter()
	if len(parts) == 0 {
		return nil
	}
	return parts[len(parts)-1]
}

func (s *segments) iter() []*segment {
	if s.isEmpty() {
		return nil
	}
	parts := strings.Split(s.path[1:], "/")
	result := make([]*segment, len(parts))
	for i, p := range parts {
		result[i] = &segment{value: p}
	}
	return result
}

// Component types
type componentKind int

const (
	componentRoot componentKind = iota
	componentCurrent
	componentParent
	componentNormal
)

type component struct {
	kind componentKind
	seg  *segment
}

type componentResult struct {
	comp component
	err  error
}

func componentsFromPath(path string) <-chan componentResult {
	ch := make(chan componentResult)
	go func() {
		defer close(ch)
		parts := strings.Split(path, "/")
		for i, part := range parts {
			switch {
			case part == "" && i == 0 && path != "":
				// Leading separator = absolute path
				ch <- componentResult{comp: component{kind: componentRoot}}
			case part == "" || part == ".":
				ch <- componentResult{comp: component{kind: componentCurrent}}
			case part == "..":
				ch <- componentResult{comp: component{kind: componentParent}}
			default:
				if strings.Contains(part, "\\") {
					ch <- componentResult{err: &PathError{Kind: PathErrorBackslash}}
					return
				}
				seg, err := newSegment(part)
				if err != nil {
					ch <- componentResult{err: err}
					return
				}
				ch <- componentResult{comp: component{kind: componentNormal, seg: seg}}
			}
		}
	}()
	return ch
}

// PathError is an error that can occur on construction or modification of a VirtualPath.
type PathError struct {
	Kind PathErrorKind
}

type PathErrorKind int

const (
	// PathErrorEscapes indicates the path would escape the root.
	PathErrorEscapes PathErrorKind = iota
	// PathErrorBackslash indicates the path contains a backslash.
	PathErrorBackslash
)

func (e *PathError) Error() string {
	switch e.Kind {
	case PathErrorEscapes:
		return "path escapes root"
	case PathErrorBackslash:
		return "path contains backslash"
	default:
		return "path error"
	}
}

// VirtualizeError is an error that can occur in VirtualPath.Virtualize.
type VirtualizeError struct {
	Kind   VirtualizeErrorKind
	Detail string
}

type VirtualizeErrorKind int

const (
	// VirtualizeErrorPath is a normal path error.
	VirtualizeErrorPath VirtualizeErrorKind = iota
	// VirtualizeErrorInvalid means a path component contained an invalid string.
	VirtualizeErrorInvalid
	// VirtualizeErrorUTF8 means the file path contains non-UTF-8 encodable bytes.
	VirtualizeErrorUTF8
)

func (e *VirtualizeError) Error() string {
	switch e.Kind {
	case VirtualizeErrorPath:
		return "path error"
	case VirtualizeErrorInvalid:
		return fmt.Sprintf("invalid path component: %s", e.Detail)
	case VirtualizeErrorUTF8:
		return "path contains non-UTF-8 bytes"
	default:
		return "virtualize error"
	}
}

// From creates a VirtualizeError from a PathError (Go equivalent of Rust's From trait).
func (VirtualizeError) From(err *PathError) *VirtualizeError {
	return &VirtualizeError{Kind: VirtualizeErrorPath}
}

// Note: PackageSpec is defined in package.go
