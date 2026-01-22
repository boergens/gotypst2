package syntax

import (
	"sort"
	"unicode/utf8"
)

// Lines is a text buffer with metadata about lines.
// This provides efficient conversion between byte indices, UTF-16 indices,
// and line/column positions.
type Lines struct {
	LineData []Line // The line metadata.
	TextData string // The text content.
}

// Line contains metadata about a line.
type Line struct {
	ByteIdx  int // The UTF-8 byte offset where the line starts.
	Utf16Idx int // The UTF-16 codepoint offset where the line starts.
}

// New creates a Lines from the text buffer and computes the line metadata.
func (Lines) New(text string) *Lines {
	l := &Lines{
		TextData: text,
		LineData: computeLines(text),
	}
	return l
}

// Text returns the text as a string.
func (l *Lines) Text() string {
	return l.TextData
}

// LenBytes returns the length of the file in UTF-8 encoded bytes.
func (l *Lines) LenBytes() int {
	return len(l.TextData)
}

// LenUtf16 returns the length of the file in UTF-16 code units.
func (l *Lines) LenUtf16() int {
	if len(l.LineData) == 0 {
		return 0
	}
	last := l.LineData[len(l.LineData)-1]
	return last.Utf16Idx + lenUtf16(l.TextData[last.ByteIdx:])
}

// LenLines returns the length of the file in lines.
func (l *Lines) LenLines() int {
	return len(l.LineData)
}

// ByteToUtf16 returns the index of the UTF-16 code unit at the byte index.
// Returns -1 if the byte index is out of bounds.
func (l *Lines) ByteToUtf16(byteIdx int) int {
	lineIdx := l.ByteToLine(byteIdx)
	if lineIdx < 0 {
		return -1
	}
	line := l.LineData[lineIdx]
	if byteIdx < line.ByteIdx || byteIdx > len(l.TextData) {
		return -1
	}
	head := l.TextData[line.ByteIdx:byteIdx]
	return line.Utf16Idx + lenUtf16(head)
}

// ByteToLine returns the index of the line that contains the given byte index.
// Returns -1 if the byte index is out of bounds.
func (l *Lines) ByteToLine(byteIdx int) int {
	if byteIdx < 0 || byteIdx > len(l.TextData) {
		return -1
	}
	// Binary search for the line
	i := sort.Search(len(l.LineData), func(i int) bool {
		return l.LineData[i].ByteIdx > byteIdx
	})
	return i - 1
}

// ByteToColumn returns the index of the column at the byte index.
// The column is defined as the number of characters in the line before the byte index.
// Returns -1 if the byte index is out of bounds.
func (l *Lines) ByteToColumn(byteIdx int) int {
	lineIdx := l.ByteToLine(byteIdx)
	if lineIdx < 0 {
		return -1
	}
	start := l.LineToByte(lineIdx)
	if start < 0 || byteIdx < start {
		return -1
	}
	head := l.TextData[start:byteIdx]
	return utf8.RuneCountInString(head)
}

// ByteToLineColumn returns the index of the line and column at the byte index.
// Returns (-1, -1) if the byte index is out of bounds.
func (l *Lines) ByteToLineColumn(byteIdx int) (line, col int) {
	lineIdx := l.ByteToLine(byteIdx)
	if lineIdx < 0 {
		return -1, -1
	}
	start := l.LineToByte(lineIdx)
	if start < 0 || byteIdx < start {
		return -1, -1
	}
	head := l.TextData[start:byteIdx]
	return lineIdx, utf8.RuneCountInString(head)
}

// Utf16ToByte returns the byte index at the UTF-16 code unit.
// Returns -1 if the UTF-16 index is out of bounds.
func (l *Lines) Utf16ToByte(utf16Idx int) int {
	if len(l.LineData) == 0 || utf16Idx < 0 {
		return -1
	}

	// Binary search for the line
	i := sort.Search(len(l.LineData), func(i int) bool {
		return l.LineData[i].Utf16Idx > utf16Idx
	})
	if i == 0 {
		i = 1
	}
	line := l.LineData[i-1]

	// Walk through the line to find the exact byte position
	k := line.Utf16Idx
	for i, r := range l.TextData[line.ByteIdx:] {
		if k >= utf16Idx {
			return line.ByteIdx + i
		}
		k += utf16RuneLen(r)
	}

	if k == utf16Idx {
		return len(l.TextData)
	}
	return -1
}

// LineToByte returns the byte position at which the given line starts.
// Returns -1 if the line index is out of bounds.
func (l *Lines) LineToByte(lineIdx int) int {
	if lineIdx < 0 || lineIdx >= len(l.LineData) {
		return -1
	}
	return l.LineData[lineIdx].ByteIdx
}

// LineToRange returns the byte range which encloses the given line.
// Returns (-1, -1) if the line index is out of bounds.
func (l *Lines) LineToRange(lineIdx int) (start, end int) {
	start = l.LineToByte(lineIdx)
	if start < 0 {
		return -1, -1
	}
	end = l.LineToByte(lineIdx + 1)
	if end < 0 {
		end = len(l.TextData)
	}
	return start, end
}

// LineColumnToByte returns the byte index of the given (line, column) pair.
// The column defines the number of characters to go beyond the start of the line.
// Returns -1 if the position is out of bounds.
func (l *Lines) LineColumnToByte(lineIdx, columnIdx int) int {
	start, end := l.LineToRange(lineIdx)
	if start < 0 {
		return -1
	}
	line := l.TextData[start:end]

	// Count characters up to columnIdx
	byteOff := 0
	for i := 0; i < columnIdx && byteOff < len(line); i++ {
		_, size := utf8.DecodeRuneInString(line[byteOff:])
		byteOff += size
	}
	return start + byteOff
}

// Replace fully replaces the source text.
// This performs a naive (suffix/prefix-based) diff of the old and new text
// to produce the smallest single edit that transforms old into new.
// Returns true if any changes were made.
func (l *Lines) Replace(new string) bool {
	prefix, suffix, ok := l.ReplacementRange(new)
	if !ok {
		return false
	}

	old := l.TextData
	replaceStart := prefix
	replaceEnd := len(old) - suffix
	with := new[prefix : len(new)-suffix]
	l.Edit(replaceStart, replaceEnd, with)
	return true
}

// ReplacementRange returns the common prefix and suffix lengths.
// Returns (0, 0, false) if the old and new strings are equal.
func (l *Lines) ReplacementRange(new string) (prefix, suffix int, changed bool) {
	old := l.TextData

	// Find common prefix
	minLen := len(old)
	if len(new) < minLen {
		minLen = len(new)
	}
	for prefix < minLen && old[prefix] == new[prefix] {
		prefix++
	}

	if prefix == len(old) && prefix == len(new) {
		return 0, 0, false
	}

	// Adjust to char boundary
	for prefix > 0 && !isCharBoundary(old, prefix) {
		prefix--
	}
	for prefix > 0 && !isCharBoundary(new, prefix) {
		prefix--
	}

	// Find common suffix
	oldRem := old[prefix:]
	newRem := new[prefix:]
	for suffix < len(oldRem) && suffix < len(newRem) &&
		oldRem[len(oldRem)-1-suffix] == newRem[len(newRem)-1-suffix] {
		suffix++
	}

	// Adjust to char boundary
	for suffix > 0 && !isCharBoundary(old, len(old)-suffix) {
		suffix++
	}
	for suffix > 0 && !isCharBoundary(new, len(new)-suffix) {
		suffix++
	}

	return prefix, suffix, true
}

// Edit edits the source file by replacing the given range.
// The method panics if the replace range is out of bounds.
func (l *Lines) Edit(replaceStart, replaceEnd int, with string) {
	startByte := replaceStart
	startUtf16 := l.ByteToUtf16(startByte)
	lineIdx := l.ByteToLine(startByte)

	// Update the text
	l.TextData = l.TextData[:replaceStart] + with + l.TextData[replaceEnd:]

	// Remove invalidated line starts
	l.LineData = l.LineData[:lineIdx+1]

	// Handle adjoining of \r and \n
	if startByte > 0 && l.TextData[startByte-1] == '\r' && len(with) > 0 && with[0] == '\n' {
		l.LineData = l.LineData[:len(l.LineData)-1]
	}

	// Recalculate the line starts after the edit
	l.LineData = append(l.LineData, computeLinesFrom(startByte, startUtf16, l.TextData[startByte:])...)
}

// computeLines creates the line vector for the given text.
func computeLines(text string) []Line {
	lines := []Line{{ByteIdx: 0, Utf16Idx: 0}}
	lines = append(lines, computeLinesFrom(0, 0, text)...)
	return lines
}

// computeLinesFrom computes lines from an offset.
func computeLinesFrom(byteOffset, utf16Offset int, text string) []Line {
	var lines []Line
	utf16Idx := utf16Offset
	i := 0

	for i < len(text) {
		r, size := utf8.DecodeRuneInString(text[i:])
		utf16Idx += utf16RuneLen(r)

		if isNewline(r) {
			// Handle \r\n as single newline
			if r == '\r' && i+size < len(text) && text[i+size] == '\n' {
				size++
				utf16Idx++
			}
			lines = append(lines, Line{
				ByteIdx:  byteOffset + i + size,
				Utf16Idx: utf16Idx,
			})
		}
		i += size
	}

	return lines
}

// lenUtf16 returns the number of UTF-16 code units for the string.
func lenUtf16(s string) int {
	count := 0
	for _, r := range s {
		count += utf16RuneLen(r)
	}
	return count
}

// utf16RuneLen returns the number of UTF-16 code units for a rune.
func utf16RuneLen(r rune) int {
	if r >= 0x10000 {
		return 2 // Surrogate pair
	}
	return 1
}

// isNewline returns whether the rune is a newline character.
func isNewline(r rune) bool {
	return r == '\n' || r == '\r' || r == '\u000B' || r == '\u000C' ||
		r == '\u0085' || r == '\u2028' || r == '\u2029'
}

// isCharBoundary returns whether the byte index is at a UTF-8 character boundary.
func isCharBoundary(s string, i int) bool {
	if i == 0 || i >= len(s) {
		return true
	}
	// A byte is a char boundary if it's not a continuation byte (10xxxxxx)
	return s[i]&0xC0 != 0x80
}
