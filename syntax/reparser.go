package syntax

// Reparse refreshes the given syntax node with as little parsing as possible.
//
// Takes the new text, the range in the old text that was replaced (replacedStart..replacedEnd)
// and the length of the replacement. Returns the range in the new text that was
// ultimately reparsed.
//
// The high-level API for this function is Source.Edit.
func Reparse(root *SyntaxNode, text string, replacedStart, replacedEnd, replacementLen int) (reparsedStart, reparsedEnd int) {
	rs, re, ok := tryReparse(text, replacedStart, replacedEnd, replacementLen, nil, root, 0)
	if ok {
		return rs, re
	}
	// Full reparse fallback.
	id := root.Span().Id()
	*root = *Parse(text)
	if id != 0 {
		root.Numberize(id, SpanFULL)
	}
	return 0, len(text)
}

// tryReparse tries to reparse inside the given node.
func tryReparse(
	text string,
	replacedStart, replacedEnd int,
	replacementLen int,
	parentKind *SyntaxKind,
	node *SyntaxNode,
	offset int,
) (reparsedStart, reparsedEnd int, ok bool) {
	// The range of children which overlap with the edit.
	overlapStart := -1
	overlapEnd := 0
	cursor := offset
	nodeKind := node.Kind()

	children := node.ChildrenMut()
	for i, child := range children {
		prevRangeStart := cursor
		prevRangeEnd := cursor + child.Len()
		prevLen := child.Len()
		prevDesc := child.Descendants()

		// Does the child surround the edit?
		// If so, try to reparse within it or itself.
		if !child.IsLeaf() && includes(prevRangeStart, prevRangeEnd, replacedStart, replacedEnd) {
			newLen := prevLen + replacementLen - (replacedEnd - replacedStart)
			newRangeStart := cursor
			newRangeEnd := cursor + newLen

			// Try to reparse within the child.
			rs, re, childOk := tryReparse(
				text,
				replacedStart, replacedEnd,
				replacementLen,
				&nodeKind,
				child,
				cursor,
			)
			if childOk {
				if child.Len() != newLen {
					panic("reparse: child length mismatch")
				}
				newDesc := child.Descendants()
				node.UpdateParent(prevLen, newLen, prevDesc, newDesc)
				return rs, re, true
			}

			// If the child is a block, try to reparse the block.
			if child.Kind().IsBlock() {
				newborn := reparseBlock(text, newRangeStart, newRangeEnd)
				if newborn != nil {
					err := node.ReplaceChildren(i, i+1, []*SyntaxNode{newborn})
					if err == nil {
						return newRangeStart, newRangeEnd, true
					}
				}
			}
		}

		// Does the child overlap with the edit?
		if overlaps(prevRangeStart, prevRangeEnd, replacedStart, replacedEnd) {
			if overlapStart < 0 {
				overlapStart = i
			}
			overlapEnd = i + 1
		}

		// Is the child beyond the edit?
		if replacedEnd < cursor {
			break
		}

		cursor += child.Len()
	}

	// Try to reparse a range of markup expressions within markup. This is only
	// possible if the markup is top-level or contained in a block, not if it is
	// contained in things like headings or lists because too much can go wrong
	// with indent and line breaks.
	if overlapStart < 0 || overlapStart >= overlapEnd {
		return 0, 0, false
	}
	if node.Kind() != Markup {
		return 0, 0, false
	}
	if parentKind != nil && *parentKind != ContentBlock {
		return 0, 0, false
	}

	children = node.ChildrenMut()

	// Reparse a segment. Retries until it works, taking exponentially more
	// children into account.
	expansion := 1
	for {
		// Add slack in both directions.
		start := overlapStart - max(expansion, 2)
		if start < 0 {
			start = 0
		}
		end := overlapEnd + expansion
		if end > len(children) {
			end = len(children)
		}

		// Expand to the left.
		for start > 0 && expand(children[start]) {
			start--
		}

		// Expand to the right.
		for end < len(children) && expand(children[end]) {
			end++
		}

		// Also take hash.
		if start > 0 && children[start-1].Kind() == Hash {
			start--
		}

		// Synthesize what atStart and nesting would be at the start of the reparse.
		prefixLen := 0
		nesting := 0
		atStart := true
		for _, child := range children[:start] {
			prefixLen += child.Len()
			nextAtStart(child, &atStart)
			nextNesting(child, &nesting)
		}

		// Determine what atStart will have to be at the end of the reparse.
		prevLen := 0
		prevAtStartAfter := atStart
		prevNestingAfter := nesting
		for _, child := range children[start:end] {
			prevLen += child.Len()
			nextAtStart(child, &prevAtStartAfter)
			nextNesting(child, &prevNestingAfter)
		}

		// Determine the range in the new text that we want to reparse.
		shifted := offset + prefixLen
		newLen := prevLen + replacementLen - (replacedEnd - replacedStart)
		newRangeStart := shifted
		newRangeEnd := shifted + newLen
		atEnd := end == len(children)

		// Reparse!
		reparsed := reparseMarkup(
			text,
			newRangeStart, newRangeEnd,
			&atStart,
			&nesting,
			parentKind == nil,
		)

		if reparsed != nil {
			// If more children follow, atStart must match its previous value.
			// Similarly, if children follow or we're not top-level the nesting
			// must match its previous value.
			atStartOk := atEnd || atStart == prevAtStartAfter
			nestingOk := (atEnd && parentKind == nil) || nesting == prevNestingAfter
			if atStartOk && nestingOk {
				err := node.ReplaceChildren(start, end, reparsed)
				if err == nil {
					return newRangeStart, newRangeEnd, true
				}
			}
		}

		// If it didn't even work with all children, we give up.
		if start == 0 && atEnd {
			break
		}

		// Exponential expansion to both sides.
		expansion *= 2
	}

	return 0, 0, false
}

// includes returns whether the inner range is fully contained in the outer one (no touching).
func includes(outerStart, outerEnd, innerStart, innerEnd int) bool {
	return outerStart < innerStart && outerEnd > innerEnd
}

// overlaps returns whether the first and second range overlap or touch.
func overlaps(firstStart, firstEnd, secondStart, secondEnd int) bool {
	return (firstStart <= secondStart && secondStart <= firstEnd) ||
		(secondStart <= firstStart && firstStart <= secondEnd)
}

// expand returns whether the selection should be expanded beyond a node of this kind.
func expand(node *SyntaxNode) bool {
	kind := node.Kind()
	if kind.IsTrivia() || kind.IsError() || kind == Semicolon {
		return true
	}
	text := node.Text()
	return text == "/" || text == ":"
}

// nextAtStart updates atStart based on the node.
func nextAtStart(node *SyntaxNode, atStart *bool) {
	kind := node.Kind()
	if kind.IsTrivia() {
		if kind == Parbreak {
			*atStart = true
		} else if kind == Space {
			for _, c := range node.Text() {
				if IsNewline(c) {
					*atStart = true
					return
				}
			}
		}
	} else {
		*atStart = false
	}
}

// nextNesting updates nesting based on the node.
func nextNesting(node *SyntaxNode, nesting *int) {
	if node.Kind() == Text {
		switch node.Text() {
		case "[":
			*nesting++
		case "]":
			if *nesting > 0 {
				*nesting--
			}
		}
	}
}
