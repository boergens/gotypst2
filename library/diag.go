package library

import "fmt"

type Warned struct {
	Output   interface{}
	Warnings []SourceDiagnostic
}

type SourceDiagnostic struct {
	Severity Severity
	Span     Span
	Message  string
	Trace    []Spanned
	Hints    []Spanned
}

type Severity int

const (
	SeverityError Severity = iota
	SeverityWarning
)

type DeprecationSink interface {
	Emit(message string, until *string)
}

type Tracepoint interface{ isTracepoint() }

type TracepointCall struct{ V *string }
type TracepointShow struct{ V string }
type TracepointImport struct{}

func (TracepointCall) isTracepoint()   {}
func (TracepointShow) isTracepoint()   {}
func (TracepointImport) isTracepoint() {}

// String returns a human-readable description of the tracepoint.
func tracepointString(tp Tracepoint) string {
	switch v := tp.(type) {
	case TracepointCall:
		if v.V != nil {
			return fmt.Sprintf("error occurred in this call of function `%s`", *v.V)
		}
		return "error occurred in this function call"
	case TracepointShow:
		return fmt.Sprintf("error occurred while applying show rule to this %s", v.V)
	case TracepointImport:
		return "error occurred while importing this module"
	default:
		return ""
	}
}

type Trace interface {
	Trace(world Tracked, makePoint interface{}, span Span) Self
}

type At interface {
	At(span Span) (interface{}, error)
}

type HintedString struct {
	Field0 []string
}

type Hint interface {
	Hint(hint ImplInto) (interface{}, error)
}

type FileError interface{ isFileError() }

type FileErrorNotFound struct{ V string }
type FileErrorAccessDenied struct{}
type FileErrorIsDirectory struct{}
type FileErrorNotSource struct{}
type FileErrorInvalidUtf8 struct{}
type FileErrorPackage struct{ V PackageError }
type FileErrorOther struct{ V *string }

func (FileErrorNotFound) isFileError()    {}
func (FileErrorAccessDenied) isFileError() {}
func (FileErrorIsDirectory) isFileError()  {}
func (FileErrorNotSource) isFileError()    {}
func (FileErrorInvalidUtf8) isFileError()  {}
func (FileErrorPackage) isFileError()      {}
func (FileErrorOther) isFileError()        {}

type PackageError interface{ isPackageError() }

type PackageErrorNotFound struct{ V PackageSpec }
type PackageErrorVersionNotFound struct {
	V0 PackageSpec
	V1 PackageVersion
}
type PackageErrorNetworkFailed struct{ V *string }
type PackageErrorMalformedArchive struct{ V *string }
type PackageErrorOther struct{ V *string }

func (PackageErrorNotFound) isPackageError()         {}
func (PackageErrorVersionNotFound) isPackageError()  {}
func (PackageErrorNetworkFailed) isPackageError()    {}
func (PackageErrorMalformedArchive) isPackageError() {}
func (PackageErrorOther) isPackageError()            {}

type LoadError struct {
	Pos     ReportPos
	Message string
}

type LoadedWithin interface {
	Within(loaded Loaded) Output
}

type ReportPos interface{ isReportPos() }

type ReportPosFull struct {
	V0 Range
	V1 LineCol
}
type ReportPosRange struct{ V Range }
type ReportPosLineCol struct{ V LineCol }
type ReportPosNone struct{}

func (ReportPosFull) isReportPos()    {}
func (ReportPosRange) isReportPos()   {}
func (ReportPosLineCol) isReportPos() {}
func (ReportPosNone) isReportPos()    {}

type LineCol struct {
	Line uint32
	Col  uint32
}

type ExpectInternal interface {
	ExpectInternal(msg string) (interface{}, error)
}

type E struct{}

type EngineSpan struct{}

type Option struct{}

type Result struct{}

func FormatXMLLikeError(format string, error Error) LoadError {
	message := fmt.Sprintf("failed to parse %s (%v)", format, error)
	return LoadError{
		Pos:     ReportPosNone{},
		Message: message,
	}
}

func AssertInternal(cond bool, msg string) error {
	if !cond {
		return fmt.Errorf("internal error: %s; hint: please report this as a bug", msg)
	}
	return nil
}

func PanicInternal(msg string) error {
	return fmt.Errorf("internal error: %s; hint: please report this as a bug", msg)
}

func (r E) Within(loaded Loaded) Output {
	return Output{}
}

func (r EngineSpan) Emit(message string, version *string) {}

func (r HintedString) New(message string) HintedString {
	return HintedString{Field0: []string{message}}
}

func (r HintedString) Message() string {
	if len(r.Field0) > 0 {
		return r.Field0[0]
	}
	return ""
}

func (r HintedString) Hints() []string {
	if len(r.Field0) > 1 {
		return r.Field0[1:]
	}
	return nil
}

func (r *HintedString) Hint(hint ImplInto) {
	r.Field0 = append(r.Field0, fmt.Sprint(hint))
}

func (r *HintedString) WithHint(hint ImplInto) HintedString {
	r.Hint(hint)
	return *r
}

func (r *HintedString) WithHints(hints ImplIntoIterator) HintedString {
	if strs, ok := hints.([]string); ok {
		r.Field0 = append(r.Field0, strs...)
	}
	return *r
}

func (r LineCol) ZeroBased(line uint, col uint) LineCol {
	return LineCol{Line: uint32(line), Col: uint32(col)}
}

func (r LineCol) OneBased(line uint, col uint) LineCol {
	l := line
	if l > 0 {
		l--
	}
	c := col
	if c > 0 {
		c--
	}
	return LineCol{Line: uint32(l), Col: uint32(c)}
}

func (r LineCol) TryFromBytePos(pos uint, bytes []uint8) *LineCol {
	if int(pos) > len(bytes) {
		return nil
	}
	data := bytes[:pos]
	var line uint
	lineStart := 0
	for i, b := range data {
		if b == '\n' {
			line++
			lineStart = i + 1
		}
	}
	// Count UTF-8 characters from lineStart to pos for column
	col := uint(0)
	for i := lineStart; i < int(pos); {
		if data[i] < 0x80 {
			i++
		} else if data[i] < 0xC0 {
			// Invalid continuation byte, count as one char
			i++
		} else if data[i] < 0xE0 {
			i += 2
		} else if data[i] < 0xF0 {
			i += 3
		} else {
			i += 4
		}
		col++
	}
	result := LineCol{Line: uint32(line), Col: uint32(col)}
	return &result
}

func (r LineCol) Indices() (uint, uint) {
	return uint(r.Line), uint(r.Col)
}

func (r LineCol) Numbers() (uint, uint) {
	return uint(r.Line) + 1, uint(r.Col) + 1
}

func (r LoadError) New(pos ImplInto, message Display, error Display) LoadError {
	return LoadError{
		Pos:     ReportPosNone{},
		Message: fmt.Sprintf("%v (%v)", message, error),
	}
}

func (r Option) ExpectInternal(msg string) (interface{}, error) {
	return nil, fmt.Errorf("internal error: %s; hint: please report this as a bug", msg)
}

func (r Result) At(span Span) (interface{}, error) {
	return nil, nil
}

func (r Result) Hint(hint ImplInto) (interface{}, error) {
	return nil, nil
}

func (r Result) Within(loaded Loaded) Output {
	return Output{}
}

func (r SourceDiagnostic) Error(span Span, message ImplInto) SourceDiagnostic {
	return SourceDiagnostic{
		Severity: SeverityError,
		Span:     span,
		Message:  fmt.Sprint(message),
		Trace:    nil,
		Hints:    nil,
	}
}

func (r SourceDiagnostic) Warning(span Span, message ImplInto) SourceDiagnostic {
	return SourceDiagnostic{
		Severity: SeverityWarning,
		Span:     span,
		Message:  fmt.Sprint(message),
		Trace:    nil,
		Hints:    nil,
	}
}

func (r *SourceDiagnostic) Hint(hint ImplInto) {
	r.Hints = append(r.Hints, Spanned{V: fmt.Sprint(hint)})
}

func (r *SourceDiagnostic) SpannedHint(hint ImplInto, span Span) {
	r.Hints = append(r.Hints, Spanned{V: fmt.Sprint(hint), Span: span})
}

func (r *SourceDiagnostic) WithHint(hint ImplInto) SourceDiagnostic {
	r.Hint(hint)
	return *r
}

func (r *SourceDiagnostic) WithSpannedHint(hint ImplInto, span Span) SourceDiagnostic {
	r.SpannedHint(hint, span)
	return *r
}

func (r *SourceDiagnostic) WithHints(hints ImplIntoIterator) SourceDiagnostic {
	if strs, ok := hints.([]string); ok {
		for _, s := range strs {
			r.Hints = append(r.Hints, Spanned{V: s})
		}
	}
	return *r
}

func (r *SourceDiagnostic) WithTracepoint(tracepoint Tracepoint, span Span) SourceDiagnostic {
	r.Trace = append(r.Trace, Spanned{V: tracepoint, Span: span})
	return *r
}

func (r Warned) Map(f interface{}) Warned {
	if fn, ok := f.(func(interface{}) interface{}); ok {
		return Warned{Output: fn(r.Output), Warnings: r.Warnings}
	}
	return Warned{Output: r.Output, Warnings: r.Warnings}
}
