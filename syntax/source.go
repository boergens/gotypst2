package syntax

// Source is a source file.
//
// All line and column indices start at zero, just like byte indices. Only for
// user-facing display, you should add 1 to them.
type Source struct {
	ID       FileId
	RootNode *SyntaxNode
	LineData *Lines
}

// SyntaxNode is a placeholder for the untyped syntax tree node.
// This will be fully implemented when node.go is ported.
type SyntaxNode struct {
	// Placeholder fields
}

// LinkedNode is a placeholder for a linked syntax node with parent references.
// This will be fully implemented when node.go is ported.
type LinkedNode struct {
	// Placeholder fields
}

// New creates a new source file.
func (Source) New(id FileId, text string) *Source {
	lines := Lines{}.New(text)
	// TODO: Parse the text and create the syntax tree
	root := &SyntaxNode{}
	return &Source{
		ID:       id,
		RootNode: root,
		LineData: lines,
	}
}

// Detached creates a source file without a real id and path, usually for testing.
func (Source) Detached(text string) *Source {
	// Use a placeholder file ID for detached sources
	return Source{}.New(FileId(1), text)
}

// Root returns the root node of the file's untyped syntax tree.
func (s *Source) Root() *SyntaxNode {
	return s.RootNode
}

// Id returns the id of the source file.
func (s *Source) Id() FileId {
	return s.ID
}

// Text returns the whole source as a string.
func (s *Source) Text() string {
	return s.LineData.Text()
}

// Lines returns an acceleration structure for conversion of UTF-8, UTF-16 and
// line/column indices.
func (s *Source) Lines() *Lines {
	return s.LineData
}

// Replace fully replaces the source text.
//
// This performs a naive (suffix/prefix-based) diff of the old and new text
// to produce the smallest single edit that transforms old into new and
// then calls Edit with it.
//
// Returns the range in the new source that was ultimately reparsed (start, end).
func (s *Source) Replace(newText string) (start, end int) {
	prefix, suffix, changed := s.LineData.ReplacementRange(newText)
	if !changed {
		return 0, 0
	}

	old := s.Text()
	replaceStart := prefix
	replaceEnd := len(old) - suffix
	with := newText[prefix : len(newText)-suffix]
	return s.Edit(replaceStart, replaceEnd, with)
}

// Edit edits the source file by replacing the given range.
//
// Returns the range in the new source that was ultimately reparsed (start, end).
//
// The method panics if the replace range is out of bounds.
func (s *Source) Edit(replaceStart, replaceEnd int, with string) (start, end int) {
	// Update the text and lines
	s.LineData.Edit(replaceStart, replaceEnd, with)

	// TODO: Incrementally reparse the replaced range
	// For now, return the edited range
	return replaceStart, replaceStart + len(with)
}

// Find finds the node with the given span.
//
// Returns nil if the span does not point into this source file.
func (s *Source) Find(span Span) *LinkedNode {
	// TODO: Implement when LinkedNode is fully ported
	return nil
}

// Range gets the byte range for the given span in this file.
//
// Returns (-1, -1) if the span does not point into this source file.
func (s *Source) Range(span Span) (start, end int) {
	node := s.Find(span)
	if node == nil {
		return -1, -1
	}
	// TODO: Return node.Range() when implemented
	return -1, -1
}
