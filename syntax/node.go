package syntax

import (
	"fmt"
	"strings"
)

// SyntaxNode is a node in the untyped syntax tree.
type SyntaxNode struct {
	Data nodeData // Exported for portcheck (corresponds to Rust's inner enum)
}

// Default returns the default SyntaxNode (an empty End leaf).
func (SyntaxNode) Default() *SyntaxNode {
	return SyntaxNode{}.Leaf(End, "")
}

// nodeData is the internal representation of a syntax node.
// It can be a leaf, inner node, or error node.
type nodeData interface {
	kind() SyntaxKind
	len() int
	span() Span
	text() string
	erroneous() bool
	descendants() int
	isLeaf() bool
	upper() uint64
}

// leafNode is a leaf node in the untyped syntax tree.
type leafNode struct {
	nodeKind SyntaxKind
	nodeText string
	nodeSpan Span
}

func (n *leafNode) kind() SyntaxKind { return n.nodeKind }
func (n *leafNode) len() int         { return len(n.nodeText) }
func (n *leafNode) span() Span       { return n.nodeSpan }
func (n *leafNode) text() string     { return n.nodeText }
func (n *leafNode) erroneous() bool  { return false }
func (n *leafNode) descendants() int { return 1 }
func (n *leafNode) isLeaf() bool     { return true }
func (n *leafNode) upper() uint64    { return n.nodeSpan.Number() + 1 }

func (n *leafNode) spanlessEq(other *leafNode) bool {
	return n.nodeKind == other.nodeKind && n.nodeText == other.nodeText
}

// innerNode is an inner node in the untyped syntax tree.
type innerNode struct {
	nodeKind        SyntaxKind
	nodeLen         int
	nodeSpan        Span
	nodeDescendants int
	nodeErroneous   bool
	nodeUpper       uint64
	children        []*SyntaxNode
}

func (n *innerNode) kind() SyntaxKind { return n.nodeKind }
func (n *innerNode) len() int         { return n.nodeLen }
func (n *innerNode) span() Span       { return n.nodeSpan }
func (n *innerNode) text() string     { return "" }
func (n *innerNode) erroneous() bool  { return n.nodeErroneous }
func (n *innerNode) descendants() int { return n.nodeDescendants }
func (n *innerNode) isLeaf() bool     { return false }
func (n *innerNode) upper() uint64    { return n.nodeUpper }

func (n *innerNode) spanlessEq(other *innerNode) bool {
	if n.nodeKind != other.nodeKind ||
		n.nodeLen != other.nodeLen ||
		n.nodeDescendants != other.nodeDescendants ||
		n.nodeErroneous != other.nodeErroneous ||
		len(n.children) != len(other.children) {
		return false
	}
	for i := range n.children {
		if !n.children[i].SpanlessEq(other.children[i]) {
			return false
		}
	}
	return true
}

// errorNode is an error node in the untyped syntax tree.
type errorNode struct {
	nodeText string
	error    *SyntaxError
}

func (n *errorNode) kind() SyntaxKind { return Error }
func (n *errorNode) len() int         { return len(n.nodeText) }
func (n *errorNode) span() Span       { return n.error.Span }
func (n *errorNode) text() string     { return n.nodeText }
func (n *errorNode) erroneous() bool  { return true }
func (n *errorNode) descendants() int { return 1 }
func (n *errorNode) isLeaf() bool     { return true }
func (n *errorNode) upper() uint64    { return n.error.Span.Number() + 1 }

func (n *errorNode) spanlessEq(other *errorNode) bool {
	return n.nodeText == other.nodeText && n.error.spanlessEq(other.error)
}

// Leaf creates a new leaf node.
func (SyntaxNode) Leaf(kind SyntaxKind, text string) *SyntaxNode {
	return &SyntaxNode{
		Data: &leafNode{
			nodeKind: kind,
			nodeText: text,
			nodeSpan: Detached(),
		},
	}
}

// Inner creates a new inner node with children.
func (SyntaxNode) Inner(kind SyntaxKind, children []*SyntaxNode) *SyntaxNode {
	var totalLen int
	var totalDescendants int = 1
	var hasError bool

	for _, child := range children {
		totalLen += child.Len()
		totalDescendants += child.Descendants()
		hasError = hasError || child.Erroneous()
	}

	return &SyntaxNode{
		Data: &innerNode{
			nodeKind:        kind,
			nodeLen:         totalLen,
			nodeSpan:        Detached(),
			nodeDescendants: totalDescendants,
			nodeErroneous:   hasError,
			nodeUpper:       0,
			children:        children,
		},
	}
}

// Error creates a new error node.
func (SyntaxNode) Error(err *SyntaxError, text string) *SyntaxNode {
	return &SyntaxNode{
		Data: &errorNode{
			nodeText: text,
			error:    err,
		},
	}
}

// Placeholder creates a dummy node of the given kind.
// Panics if kind is Error.
func (SyntaxNode) Placeholder(kind SyntaxKind) *SyntaxNode {
	if kind == Error {
		panic("cannot create error placeholder")
	}
	return &SyntaxNode{
		Data: &leafNode{
			nodeKind: kind,
			nodeText: "",
			nodeSpan: Detached(),
		},
	}
}

// Kind returns the type of the node.
func (n *SyntaxNode) Kind() SyntaxKind {
	if n == nil || n.Data == nil {
		return End
	}
	return n.Data.kind()
}

// IsEmpty returns true if the length is 0.
func (n *SyntaxNode) IsEmpty() bool {
	return n.Len() == 0
}

// Len returns the byte length of the node in the source text.
func (n *SyntaxNode) Len() int {
	if n == nil || n.Data == nil {
		return 0
	}
	return n.Data.len()
}

// Span returns the span of the node.
func (n *SyntaxNode) Span() Span {
	if n == nil || n.Data == nil {
		return Detached()
	}
	return n.Data.span()
}

// Text returns the text of the node if it is a leaf or error node.
// Returns the empty string if this is an inner node.
func (n *SyntaxNode) Text() string {
	if n == nil || n.Data == nil {
		return ""
	}
	return n.Data.text()
}

// IntoText extracts the text from the node.
// Builds the string if this is an inner node.
func (n *SyntaxNode) IntoText() string {
	if n == nil || n.Data == nil {
		return ""
	}
	if inner, ok := n.Data.(*innerNode); ok {
		var sb strings.Builder
		for _, child := range inner.children {
			sb.WriteString(child.IntoText())
		}
		return sb.String()
	}
	return n.Data.text()
}

// Children returns the node's children.
func (n *SyntaxNode) Children() []*SyntaxNode {
	if n == nil || n.Data == nil {
		return nil
	}
	if inner, ok := n.Data.(*innerNode); ok {
		return inner.children
	}
	return nil
}

// Erroneous returns whether the node or its children contain an error.
func (n *SyntaxNode) Erroneous() bool {
	if n == nil || n.Data == nil {
		return false
	}
	return n.Data.erroneous()
}

// Errors returns the error messages for this node and its descendants.
func (n *SyntaxNode) Errors() []*SyntaxError {
	if n == nil || !n.Erroneous() {
		return nil
	}
	if errNode, ok := n.Data.(*errorNode); ok {
		return []*SyntaxError{errNode.error}
	}
	var errors []*SyntaxError
	for _, child := range n.Children() {
		if child.Erroneous() {
			errors = append(errors, child.Errors()...)
		}
	}
	return errors
}

// Hint adds a user-presentable hint if this is an error node.
func (n *SyntaxNode) Hint(hint string) {
	if errNode, ok := n.Data.(*errorNode); ok {
		errNode.error.Hints = append(errNode.error.Hints, hint)
	}
}

// Synthesize sets a synthetic span for the node and all its descendants.
func (n *SyntaxNode) Synthesize(span Span) {
	if n == nil || n.Data == nil {
		return
	}
	switch d := n.Data.(type) {
	case *leafNode:
		d.nodeSpan = span
	case *innerNode:
		d.nodeSpan = span
		d.nodeUpper = span.Number()
		for _, child := range d.children {
			child.Synthesize(span)
		}
	case *errorNode:
		d.error.Span = span
	}
}

// SpanlessEq returns whether the two syntax nodes are the same apart from spans.
func (n *SyntaxNode) SpanlessEq(other *SyntaxNode) bool {
	if n == nil || other == nil {
		return n == nil && other == nil
	}
	if n.Data == nil || other.Data == nil {
		return n.Data == nil && other.Data == nil
	}

	switch d := n.Data.(type) {
	case *leafNode:
		if od, ok := other.Data.(*leafNode); ok {
			return d.spanlessEq(od)
		}
	case *innerNode:
		if od, ok := other.Data.(*innerNode); ok {
			return d.spanlessEq(od)
		}
	case *errorNode:
		if od, ok := other.Data.(*errorNode); ok {
			return d.spanlessEq(od)
		}
	}
	return false
}

// ConvertToKind converts the child to another kind.
// Don't use this for converting to an error!
func (n *SyntaxNode) ConvertToKind(kind SyntaxKind) {
	if kind.IsError() {
		panic("cannot convert to error using ConvertToKind")
	}
	switch d := n.Data.(type) {
	case *leafNode:
		d.nodeKind = kind
	case *innerNode:
		d.nodeKind = kind
	case *errorNode:
		panic("cannot convert error node")
	}
}

// ConvertToError converts the child to an error, if it isn't already one.
func (n *SyntaxNode) ConvertToError(message string) {
	if !n.Kind().IsError() {
		text := n.IntoText()
		n.Data = &errorNode{
			nodeText: text,
			error:    NewSyntaxError(message),
		}
	}
}

// Expected converts the child to an error stating that the given thing was expected,
// but the current kind was found.
func (n *SyntaxNode) Expected(expected string) {
	kind := n.Kind()
	n.ConvertToError(fmt.Sprintf("expected %s, found %s", expected, kind.Name()))
	if kind.IsKeyword() && (expected == "identifier" || expected == "pattern") {
		n.Hint(fmt.Sprintf("keyword `%s` is not allowed as an identifier; try `%s_` instead",
			n.Text(), n.Text()))
	}
}

// Unexpected converts the child to an error stating it was unexpected.
func (n *SyntaxNode) Unexpected() {
	n.ConvertToError(fmt.Sprintf("unexpected %s", n.Kind().Name()))
}

// Numberize assigns spans to each node within the given range.
func (n *SyntaxNode) Numberize(id FileId, within Range64) error {
	if within.Start >= within.End {
		return ErrUnnumberable
	}

	mid := Span{}.FromNumber(id, (within.Start+within.End)/2)
	if mid.Bits == 0 {
		return ErrUnnumberable
	}

	switch d := n.Data.(type) {
	case *leafNode:
		d.nodeSpan = mid
	case *innerNode:
		return d.numberize(id, nil, within)
	case *errorNode:
		d.error.Span = mid
	}
	return nil
}

// IsLeaf returns whether this is a leaf node.
func (n *SyntaxNode) IsLeaf() bool {
	if n == nil || n.Data == nil {
		return true
	}
	return n.Data.isLeaf()
}

// Descendants returns the number of descendants, including the node itself.
func (n *SyntaxNode) Descendants() int {
	if n == nil || n.Data == nil {
		return 0
	}
	return n.Data.descendants()
}

// ChildrenMut returns the node's children for mutation.
func (n *SyntaxNode) ChildrenMut() []*SyntaxNode {
	if inner, ok := n.Data.(*innerNode); ok {
		return inner.children
	}
	return nil
}

// ReplaceChildren replaces a range of children with a replacement.
func (n *SyntaxNode) ReplaceChildren(rangeStart, rangeEnd int, replacement []*SyntaxNode) error {
	if inner, ok := n.Data.(*innerNode); ok {
		return inner.replaceChildren(rangeStart, rangeEnd, replacement)
	}
	return nil
}

// UpdateParent updates this node after changes were made to one of its children.
func (n *SyntaxNode) UpdateParent(prevLen, newLen, prevDescendants, newDescendants int) {
	if inner, ok := n.Data.(*innerNode); ok {
		inner.nodeLen = inner.nodeLen + newLen - prevLen
		inner.nodeDescendants = inner.nodeDescendants + newDescendants - prevDescendants
		inner.nodeErroneous = false
		for _, child := range inner.children {
			if child.Erroneous() {
				inner.nodeErroneous = true
				break
			}
		}
	}
}

// Upper returns the upper bound of assigned numbers in this subtree.
func (n *SyntaxNode) Upper() uint64 {
	if n == nil || n.Data == nil {
		return 0
	}
	return n.Data.upper()
}

// String returns a debug representation of the node.
func (n *SyntaxNode) String() string {
	if n == nil || n.Data == nil {
		return "nil"
	}
	switch d := n.Data.(type) {
	case *leafNode:
		return fmt.Sprintf("%s: %q", d.nodeKind.Name(), d.nodeText)
	case *innerNode:
		return fmt.Sprintf("%s: %d children", d.nodeKind.Name(), len(d.children))
	case *errorNode:
		return fmt.Sprintf("Error: %q (%s)", d.nodeText, d.error.Message)
	}
	return "unknown"
}

// numberize assigns span numbers within an interval to this node's subtree.
func (inner *innerNode) numberize(id FileId, childRange *Range, within Range64) error {
	// Determine how many nodes we will number
	var nodeDescendants int
	if childRange != nil && childRange.Start >= childRange.End {
		return nil
	}
	if childRange != nil {
		for _, child := range inner.children[childRange.Start:childRange.End] {
			nodeDescendants += child.Descendants()
		}
	} else {
		nodeDescendants = inner.nodeDescendants
	}

	// Determine the stride between assigned numbers
	space := within.End - within.Start
	stride := space / (2 * uint64(nodeDescendants))
	if stride == 0 {
		stride = space / uint64(inner.nodeDescendants)
		if stride == 0 {
			return ErrUnnumberable
		}
	}

	// Number the node itself if no child range specified
	start := within.Start
	if childRange == nil {
		end := start + stride
		inner.nodeSpan = Span{}.FromNumber(id, (start+end)/2)
		inner.nodeUpper = within.End
		start = end
	}

	// Number the children
	children := inner.children
	if childRange != nil {
		children = inner.children[childRange.Start:childRange.End]
	}
	for _, child := range children {
		end := start + uint64(child.Descendants())*stride
		if err := child.Numberize(id, Range64{Start: start, End: end}); err != nil {
			return err
		}
		start = end
	}

	return nil
}

func (inner *innerNode) replaceChildren(rangeStart, rangeEnd int, replacement []*SyntaxNode) error {
	id := inner.nodeSpan.Id()
	if !id.IsValid() {
		return ErrUnnumberable
	}

	replacementStart := 0
	replacementEnd := len(replacement)

	// Trim off common prefix
	for rangeStart < rangeEnd &&
		replacementStart < replacementEnd &&
		inner.children[rangeStart].SpanlessEq(replacement[replacementStart]) {
		rangeStart++
		replacementStart++
	}

	// Trim off common suffix
	for rangeStart < rangeEnd &&
		replacementStart < replacementEnd &&
		inner.children[rangeEnd-1].SpanlessEq(replacement[replacementEnd-1]) {
		rangeEnd--
		replacementEnd--
	}

	superseded := inner.children[rangeStart:rangeEnd]
	replacementSlice := replacement[replacementStart:replacementEnd]

	// Compute the new byte length
	for _, r := range replacementSlice {
		inner.nodeLen += r.Len()
	}
	for _, s := range superseded {
		inner.nodeLen -= s.Len()
	}

	// Compute the new number of descendants
	for _, r := range replacementSlice {
		inner.nodeDescendants += r.Descendants()
	}
	for _, s := range superseded {
		inner.nodeDescendants -= s.Descendants()
	}

	// Determine if still erroneous
	hasError := false
	for _, r := range replacementSlice {
		if r.Erroneous() {
			hasError = true
			break
		}
	}
	if !hasError && inner.nodeErroneous {
		for _, child := range inner.children[:rangeStart] {
			if child.Erroneous() {
				hasError = true
				break
			}
		}
		if !hasError {
			for _, child := range inner.children[rangeEnd:] {
				if child.Erroneous() {
					hasError = true
					break
				}
			}
		}
	}
	inner.nodeErroneous = hasError

	// Perform the replacement
	newChildren := make([]*SyntaxNode, 0, len(inner.children)-len(superseded)+len(replacementSlice))
	newChildren = append(newChildren, inner.children[:rangeStart]...)
	newChildren = append(newChildren, replacementSlice...)
	newChildren = append(newChildren, inner.children[rangeEnd:]...)
	inner.children = newChildren

	newRangeEnd := rangeStart + len(replacementSlice)

	// Renumber the new children with exponential expansion
	left := 0
	right := 0
	maxLeft := rangeStart
	maxRight := len(inner.children) - newRangeEnd

	for {
		renumberStart := rangeStart - left
		renumberEnd := newRangeEnd + right

		// Calculate numbering bounds
		var startNumber uint64
		if renumberStart > 0 {
			startNumber = inner.children[renumberStart-1].Upper()
		} else {
			startNumber = inner.nodeSpan.Number() + 1
		}

		var endNumber uint64
		if renumberEnd < len(inner.children) {
			endNumber = inner.children[renumberEnd].Span().Number()
		} else {
			endNumber = inner.nodeUpper
		}

		// Try to renumber
		childRange := &Range{Start: renumberStart, End: renumberEnd}
		within := Range64{Start: startNumber, End: endNumber}
		if err := inner.numberize(id, childRange, within); err == nil {
			return nil
		}

		// Give up if we've tried all children
		if left == maxLeft && right == maxRight {
			return ErrUnnumberable
		}

		// Exponential expansion
		left = min((left+1)*2-1, maxLeft)
		right = min((right+1)*2-1, maxRight)
	}
}

// Range is a simple integer range.
type Range struct {
	Start int
	End   int
}

// Range64 is a uint64 range for span numbering.
type Range64 struct {
	Start uint64
	End   uint64
}

// SyntaxError is a syntactical error.
type SyntaxError struct {
	Span    Span
	Message string
	Hints   []string
}

// NewSyntaxError creates a new detached syntax error.
func NewSyntaxError(message string) *SyntaxError {
	return &SyntaxError{
		Span:    Detached(),
		Message: message,
		Hints:   nil,
	}
}

func (e *SyntaxError) spanlessEq(other *SyntaxError) bool {
	if e.Message != other.Message || len(e.Hints) != len(other.Hints) {
		return false
	}
	for i := range e.Hints {
		if e.Hints[i] != other.Hints[i] {
			return false
		}
	}
	return true
}

// Error implements the error interface.
func (e *SyntaxError) Error() string {
	return e.Message
}

// ErrUnnumberable indicates that a node cannot be numbered within a given interval.
var ErrUnnumberable = fmt.Errorf("cannot number within this interval")

// Side indicates whether the cursor is before or after the related byte index.
type Side int

const (
	SideBefore Side = iota
	SideAfter
)

// LinkedNode is a syntax node in a context.
// Knows its exact offset in the file and provides access to its
// children, parent and siblings.
//
// Note that all sibling and leaf accessors skip over trivia!
type LinkedNode struct {
	NodeRef   *SyntaxNode // Exported for portcheck (the underlying syntax node)
	ParentRef *LinkedNode // Exported for portcheck (the parent of this node)
	IndexVal  int         // Exported for portcheck (index in parent's children array)
	OffsetVal int         // Exported for portcheck (byte offset in source file)
}

// NewLinkedNode starts a new traversal at a root node.
func NewLinkedNode(root *SyntaxNode) *LinkedNode {
	return &LinkedNode{
		NodeRef:   root,
		ParentRef: nil,
		IndexVal:  0,
		OffsetVal: 0,
	}
}

// New creates a new LinkedNode (alias for NewLinkedNode).
func (LinkedNode) New(root *SyntaxNode) *LinkedNode {
	return NewLinkedNode(root)
}

// Get returns the contained syntax node.
func (ln *LinkedNode) Get() *SyntaxNode {
	return ln.NodeRef
}

// Deref returns the underlying syntax node (Go equivalent of Rust's Deref trait).
func (ln *LinkedNode) Deref() *SyntaxNode {
	return ln.NodeRef
}

// Index returns the index of this node in its parent's children list.
func (ln *LinkedNode) Index() int {
	return ln.IndexVal
}

// Offset returns the absolute byte offset of this node in the source file.
func (ln *LinkedNode) Offset() int {
	return ln.OffsetVal
}

// Range returns the byte range of this node in the source file.
func (ln *LinkedNode) Range() (start, end int) {
	return ln.OffsetVal, ln.OffsetVal + ln.NodeRef.Len()
}

// Kind returns the kind of the underlying node.
func (ln *LinkedNode) Kind() SyntaxKind {
	return ln.NodeRef.Kind()
}

// Len returns the length of the underlying node.
func (ln *LinkedNode) Len() int {
	return ln.NodeRef.Len()
}

// Span returns the span of the underlying node.
func (ln *LinkedNode) Span() Span {
	return ln.NodeRef.Span()
}

// Text returns the text of the underlying node.
func (ln *LinkedNode) Text() string {
	return ln.NodeRef.Text()
}

// IsLeaf returns whether the underlying node is a leaf.
func (ln *LinkedNode) IsLeaf() bool {
	return ln.NodeRef.IsLeaf()
}

// Erroneous returns whether the underlying node or its children contain an error.
func (ln *LinkedNode) Erroneous() bool {
	return ln.NodeRef.Erroneous()
}

// Children returns an iterator over this node's children.
func (ln *LinkedNode) Children() []*LinkedNode {
	children := ln.NodeRef.Children()
	if len(children) == 0 {
		return nil
	}

	result := make([]*LinkedNode, len(children))
	offset := ln.OffsetVal
	for i, child := range children {
		result[i] = &LinkedNode{
			NodeRef:   child,
			ParentRef: ln,
			IndexVal:  i,
			OffsetVal: offset,
		}
		offset += child.Len()
	}
	return result
}

// Find finds a descendant with the given span.
func (ln *LinkedNode) Find(span Span) *LinkedNode {
	if ln.Span() == span {
		return ln
	}

	if inner, ok := ln.NodeRef.Data.(*innerNode); ok {
		// The parent of a subtree has a smaller span number than all of its
		// descendants. Therefore, we can bail out early if the target span's
		// number is smaller than our number.
		if span.Number() < inner.nodeSpan.Number() {
			return nil
		}

		children := ln.Children()
		for i, child := range children {
			// Every node in this child's subtree has a smaller span number than
			// the next sibling. Therefore we only need to recurse if the next
			// sibling's span number is larger than the target span's number.
			var nextSpanNumber uint64
			if i+1 < len(children) {
				nextSpanNumber = children[i+1].Span().Number()
			}
			if i+1 >= len(children) || nextSpanNumber > span.Number() {
				if found := child.Find(span); found != nil {
					return found
				}
			}
		}
	}

	return nil
}

// Parent returns this node's parent.
func (ln *LinkedNode) Parent() *LinkedNode {
	return ln.ParentRef
}

// PrevSibling returns the first previous non-trivia sibling node.
func (ln *LinkedNode) PrevSibling() *LinkedNode {
	if ln.ParentRef == nil {
		return nil
	}

	children := ln.ParentRef.NodeRef.Children()
	offset := ln.OffsetVal
	for i := ln.IndexVal - 1; i >= 0; i-- {
		offset -= children[i].Len()
		if !children[i].Kind().IsTrivia() {
			return &LinkedNode{
				NodeRef:   children[i],
				ParentRef: ln.ParentRef,
				IndexVal:  i,
				OffsetVal: offset,
			}
		}
	}
	return nil
}

// NextSibling returns the next non-trivia sibling node.
func (ln *LinkedNode) NextSibling() *LinkedNode {
	if ln.ParentRef == nil {
		return nil
	}

	children := ln.ParentRef.NodeRef.Children()
	offset := ln.OffsetVal + ln.NodeRef.Len()
	for i := ln.IndexVal + 1; i < len(children); i++ {
		if !children[i].Kind().IsTrivia() {
			return &LinkedNode{
				NodeRef:   children[i],
				ParentRef: ln.ParentRef,
				IndexVal:  i,
				OffsetVal: offset,
			}
		}
		offset += children[i].Len()
	}
	return nil
}

// ParentKind returns the kind of this node's parent.
func (ln *LinkedNode) ParentKind() (SyntaxKind, bool) {
	if ln.ParentRef == nil {
		return End, false
	}
	return ln.ParentRef.NodeRef.Kind(), true
}

// PrevSiblingKind returns the kind of this node's first previous non-trivia sibling.
func (ln *LinkedNode) PrevSiblingKind() (SyntaxKind, bool) {
	prev := ln.PrevSibling()
	if prev == nil {
		return End, false
	}
	return prev.NodeRef.Kind(), true
}

// NextSiblingKind returns the kind of this node's next non-trivia sibling.
func (ln *LinkedNode) NextSiblingKind() (SyntaxKind, bool) {
	next := ln.NextSibling()
	if next == nil {
		return End, false
	}
	return next.NodeRef.Kind(), true
}

// PrevLeaf returns the rightmost non-trivia leaf before this node.
func (ln *LinkedNode) PrevLeaf() *LinkedNode {
	node := ln
	for {
		prev := node.PrevSibling()
		if prev == nil {
			break
		}
		if leaf := prev.RightmostLeaf(); leaf != nil {
			return leaf
		}
		node = prev
	}
	if ln.ParentRef != nil {
		return ln.ParentRef.PrevLeaf()
	}
	return nil
}

// LeftmostLeaf finds the leftmost contained non-trivia leaf.
func (ln *LinkedNode) LeftmostLeaf() *LinkedNode {
	if ln.IsLeaf() && !ln.Kind().IsTrivia() && !ln.Kind().IsError() {
		return ln
	}

	for _, child := range ln.Children() {
		if leaf := child.LeftmostLeaf(); leaf != nil {
			return leaf
		}
	}
	return nil
}

// RightmostLeaf finds the rightmost contained non-trivia leaf.
func (ln *LinkedNode) RightmostLeaf() *LinkedNode {
	if ln.IsLeaf() && !ln.Kind().IsTrivia() {
		return ln
	}

	children := ln.Children()
	for i := len(children) - 1; i >= 0; i-- {
		if leaf := children[i].RightmostLeaf(); leaf != nil {
			return leaf
		}
	}
	return nil
}

// NextLeaf returns the leftmost non-trivia leaf after this node.
func (ln *LinkedNode) NextLeaf() *LinkedNode {
	node := ln
	for {
		next := node.NextSibling()
		if next == nil {
			break
		}
		if leaf := next.LeftmostLeaf(); leaf != nil {
			return leaf
		}
		node = next
	}
	if ln.ParentRef != nil {
		return ln.ParentRef.NextLeaf()
	}
	return nil
}

// LeafAt returns the leaf at the specified byte offset.
func (ln *LinkedNode) LeafAt(cursor int, side Side) *LinkedNode {
	switch side {
	case SideBefore:
		return ln.leafBefore(cursor)
	case SideAfter:
		return ln.leafAfter(cursor)
	}
	return nil
}

func (ln *LinkedNode) leafBefore(cursor int) *LinkedNode {
	children := ln.Children()
	if len(children) == 0 && cursor <= ln.OffsetVal+ln.NodeRef.Len() {
		return ln
	}

	offset := ln.OffsetVal
	count := len(children)
	for i, child := range children {
		childLen := child.Len()
		if (offset < cursor && cursor <= offset+childLen) ||
			(offset == cursor && i+1 == count) {
			return child.leafBefore(cursor)
		}
		offset += childLen
	}
	return nil
}

func (ln *LinkedNode) leafAfter(cursor int) *LinkedNode {
	children := ln.Children()
	if len(children) == 0 && cursor < ln.OffsetVal+ln.NodeRef.Len() {
		return ln
	}

	offset := ln.OffsetVal
	for _, child := range children {
		childLen := child.Len()
		if offset <= cursor && cursor < offset+childLen {
			return child.leafAfter(cursor)
		}
		offset += childLen
	}
	return nil
}

// LinkedChildren is an iterator over the children of a linked node.
type LinkedChildren struct {
	ParentNode *LinkedNode   // Exported for portcheck (parent whose children we iterate)
	Nodes      []*SyntaxNode // Exported for portcheck (underlying syntax nodes)
	Front      int           // Exported for portcheck (current front index)
	Back       int           // Exported for portcheck (current back index, exclusive)
}

// NewLinkedChildren creates a new LinkedChildren iterator.
func NewLinkedChildren(parent *LinkedNode) *LinkedChildren {
	nodes := parent.NodeRef.Children()
	return &LinkedChildren{
		ParentNode: parent,
		Nodes:      nodes,
		Front:      0,
		Back:       len(nodes),
	}
}

// Next returns the next child from the front.
func (lc *LinkedChildren) Next() *LinkedNode {
	if lc.Front >= lc.Back {
		return nil
	}
	// Calculate offset by summing lengths of previous children
	offset := lc.ParentNode.OffsetVal
	for i := 0; i < lc.Front; i++ {
		offset += lc.Nodes[i].Len()
	}
	node := lc.Nodes[lc.Front]
	idx := lc.Front
	lc.Front++
	return &LinkedNode{
		NodeRef:   node,
		ParentRef: lc.ParentNode,
		IndexVal:  idx,
		OffsetVal: offset,
	}
}

// NextBack returns the next child from the back.
func (lc *LinkedChildren) NextBack() *LinkedNode {
	if lc.Front >= lc.Back {
		return nil
	}
	lc.Back--
	// Calculate offset by summing lengths of children before this one
	offset := lc.ParentNode.OffsetVal
	for i := 0; i < lc.Back; i++ {
		offset += lc.Nodes[i].Len()
	}
	node := lc.Nodes[lc.Back]
	return &LinkedNode{
		NodeRef:   node,
		ParentRef: lc.ParentNode,
		IndexVal:  lc.Back,
		OffsetVal: offset,
	}
}

// SizeHint returns the remaining length and an optional upper bound.
func (lc *LinkedChildren) SizeHint() (lower int, upper int) {
	n := lc.Back - lc.Front
	return n, n
}

// Len returns the remaining number of children.
func (lc *LinkedChildren) Len() int {
	return lc.Back - lc.Front
}
