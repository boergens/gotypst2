package library

type SourceResult int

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

type DeprecationSink interface{}

type Tracepoint int

type Trace interface{}

type StrResult int

type At interface{}

type HintedStrResult int

type HintedString struct {
	Field0 []string
}

type Hint interface{}

type FileResult int

type FileError int

type PackageResult int

type PackageError int

type LoadResult int

type LoadError struct {
	Pos     ReportPos
	Message string
}

type LoadedWithin interface{}

type ReportPos int

type LineCol struct {
	Line uint32
	Col  uint32
}

type ExpectInternal interface{}

type E struct{}

type EngineSpan struct{}

type Option struct{}

type Result struct{}

func FormatXMLLikeError(format string, error Error) LoadError { panic("unimplemented") }

func AssertInternal(cond bool, msg string) HintedStrResult { panic("unimplemented") }

func PanicInternal(msg string) HintedStrResult { panic("unimplemented") }

func (r E) Within(loaded Loaded) Output { panic("unimplemented") }

func (r EngineSpan) Emit(message string, version *string) {}

func (r FileError) FromIO(err Error, path string) FileError { panic("unimplemented") }

func (r HintedStrResult) At(span Span) SourceResult { panic("unimplemented") }

func (r HintedStrResult) Hint(hint ImplInto) HintedStrResult { panic("unimplemented") }

func (r HintedString) New(message string) HintedString { panic("unimplemented") }

func (r HintedString) Message() string { panic("unimplemented") }

func (r HintedString) Hints() []string { panic("unimplemented") }

func (r HintedString) Hint(hint ImplInto) {}

func (r HintedString) WithHint(hint ImplInto) HintedString { panic("unimplemented") }

func (r HintedString) WithHints(hints ImplIntoIterator) HintedString { panic("unimplemented") }

func (r LineCol) ZeroBased(line uint, col uint) LineCol { panic("unimplemented") }

func (r LineCol) OneBased(line uint, col uint) LineCol { panic("unimplemented") }

func (r LineCol) TryFromBytePos(pos uint, bytes []uint8) *LineCol { panic("unimplemented") }

func (r LineCol) Indices() (uint, uint) { panic("unimplemented") }

func (r LineCol) Numbers() (uint, uint) { panic("unimplemented") }

func (r LoadError) New(pos ImplInto, message Display, error Display) LoadError {
	panic("unimplemented")
}

func (r Option) ExpectInternal(msg string) HintedStrResult { panic("unimplemented") }

func (r ReportPos) Full(rangeVal Range, pair LineCol) ReportPos { panic("unimplemented") }

func (r Result) At(span Span) SourceResult { panic("unimplemented") }

func (r Result) Hint(hint ImplInto) HintedStrResult { panic("unimplemented") }

func (r Result) Within(loaded Loaded) Output { panic("unimplemented") }

func (r SourceDiagnostic) Error(span Span, message ImplInto) SourceDiagnostic { panic("unimplemented") }

func (r SourceDiagnostic) Warning(span Span, message ImplInto) SourceDiagnostic {
	panic("unimplemented")
}

func (r SourceDiagnostic) Hint(hint ImplInto) {}

func (r SourceDiagnostic) SpannedHint(hint ImplInto, span Span) {}

func (r SourceDiagnostic) WithHint(hint ImplInto) SourceDiagnostic { panic("unimplemented") }

func (r SourceDiagnostic) WithSpannedHint(hint ImplInto, span Span) SourceDiagnostic {
	panic("unimplemented")
}

func (r SourceDiagnostic) WithHints(hints ImplIntoIterator) SourceDiagnostic { panic("unimplemented") }

func (r SourceDiagnostic) WithTracepoint(tracepoint Tracepoint, span Span) SourceDiagnostic {
	panic("unimplemented")
}

func (r SourceResult) Trace(world Tracked, makePoint interface{}, span Span) SourceResult {
	panic("unimplemented")
}

func (r Warned) Map(f interface{}) Warned { panic("unimplemented") }
